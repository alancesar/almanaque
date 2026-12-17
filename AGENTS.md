# Almanaque

Go client for FIFA's public APIs (`https://api.fifa.com/api/v3` and the
undocumented `https://fdh-api.fifa.com/v1`), mapping raw responses into clean
domain entities.

## Layout

The repo has two apps: `backend/` (everything Go: module `almanaque`, the
paths in the table below, and `docs/`, `migrations/`, `.golangci.yml`) and
`frontend/` (React + Vite + Tailwind v4 + shadcn/ui, UI in PT-BR). Run Go
commands from `backend/`; the API is served under `/api` (`/healthz` stays at
the root) and the Vite dev server proxies `/api` to `:8080`. `compose.yml`, `observability/`, and `Makefile` stay at the root. `observability/` holds only the Grafana provisioning (datasources and dashboards) of the server-side stack (OTel Collector, Prometheus, Loki, Tempo, Grafana, deployed behind Traefik, not run locally); its compose file and configs live only on the server; the apps export OTLP logs, metrics and traces to it only when `OTEL_EXPORTER_OTLP_ENDPOINT` and credentials are set (`.env.example`, `backend/internal/telemetry`). Use
`Makefile` (`make help`) to orchestrate the full local stack (`make up` starts
Docker, waits for Postgres/Redis, and runs `api`, `worker`, `frontend`, and
`admin`; `make down` / `make reset` manage containers/volumes; `make test`,
`make test-all`, `make lint`, and `make build` cover checks across all apps).
Paths in the table are relative to `backend/`.

| Path                     | Holds                                                                                       |
|--------------------------|---------------------------------------------------------------------------------------------|
| `internal/fifa`          | Integration/transport. `Client` (`api.fifa.com/api/v3`, `docs/fifa-api.md`), `FDHClient` (`fdh-api.fifa.com/v1`, `docs/fdh-api.md`), `*Response` types, JSON mapping. Anything FIFA-API-shaped. |
| `internal/database`      | Persistence. `Postgres` repository (sqlx); db entities in `internal/database/entity`.       |
| `internal/event`         | Watermill/Redis Streams pub/sub adapter. Publishes and subscribes to `pkg/event` envelopes. |
| `internal/handler`       | HTTP (chi + chi/render). `handler` holds ID parsing and JSON/error rendering; subpackages (`competition`, `season`, `match`, `team`) are thin handlers over the read usecases, no logic. |
| `internal/photostore`    | The shared part of the photo stores: `<id>.<ext>` path, existence, download through a temp file (size limit, `image/*` check, 429 as `football.ErrRateLimited`), the HTTP client. Parametrized by a `Config` (extension, User-Agent). |
| `internal/stadiumphoto`  | Stadium photos stored on disk (`STADIUM_IMAGES_DIR`, default `data/stadiums`, files `<id>.img`) on top of `photostore`: path, download, existence, and the `Store` the use cases get. Filled by the admin's photo download run (the worker), served by the stadium handler. |
| `internal/playerphoto`   | Player photos on disk (`PLAYER_IMAGES_DIR`, default `data/players`, files `<id>.img`) on top of `photostore`. The `FetchPlayerPhoto` consumer in the worker writes it and `internal/handler/player` serves the photo. |
| `internal/featureflag`   | `feature_flag` table behind `Flags.Enabled(name)`, cached and refreshed every 15 s. Fails closed: a flag it never loaded is off. |
| `internal/auth`          | Admin authentication: OIDC login against Pocket ID (`zitadel/oidc`), the session cookie and the `RequireAdmin` middleware. |
| `internal/adminevents`   | The admin's event stream: listens to the `admin_changes` Postgres notifications and fans them out (coalesced) to the SSE subscribers. |
| `internal/router`        | The `cmd/api` router: middleware stack and where each handler package is mounted.            |
| `pkg/football`           | Domain entities. No transport, no JSON quirks, no knowledge of FIFA's wire format.          |
| `pkg/event`              | Domain event envelopes (`Type` + payload) published/consumed across process boundaries. Not FIFA-shaped, no broker awareness. |
| `migrations/`            | Hand-written SQL init scripts for a new database, mounted into Postgres's `/docker-entrypoint-initdb.d/` via `compose.yml`. |
| `patches/`               | One-off data patches for existing databases (not mounted).                                  |
| `docs/`                  | Design docs and plans, written in English (new docs too). `fifa-api.md` (with `swagger_v1.json`) documents `api.fifa.com/api/v3`; `fdh-api.md` documents the undocumented `fdh-api.fifa.com/v1`. |
| `admin/` (statistics, ingestion, photos, broadcasts, rankings, review) | Admin pages: the Revisão page (substitutions FIFA sent without a player, use cases `ListSubstitutionReviews` / `ResolveSubstitutionReview`, below), the Transmissões page (the countries whose broadcasts are fetched and a per-edition refresh, use cases `RequestBroadcastsRefresh` / `RunBroadcastsRefresh`), the Rankings page (last stored FIFA ranking per gender, queues its refresh, use cases `RequestTeamRankingsRefresh` / `RunTeamRankingsRefresh`), ingestion runs per competition (progress per edition/step), the Fotos page (stadiums of an edition with the state of each photo; queues the download of the missing ones or the retry of one, use cases `ListSeasonStadiumPhotos` / `RequestStadiumPhotosDownload` / `RunStadiumPhotosDownload`) and the page that queues the recompute of `season_stats` and `season_top_scorer` from stored matches, per edition or for all (use cases `RequestSeasonStatsRecompute` / `RunSeasonStatsRecompute` over `RecomputeSeasonStats`, SQL in `fact_season_aggregate.go`; runs recorded in `admin_job_run`, `fact_job_run.go`). |
| `internal/layout`        | The `layout` analyzer (`go run ./cmd/layout ./...`): file placement and declaration order.  |

The split is the point: FIFA's oddities stay in `internal/fifa`, the
database's oddities stay in `internal/database`, and `pkg/football` stays
clean. Dependencies point one way — `internal/fifa` and `internal/database`
import `pkg/football`, never the reverse.

`sqlx` is the one exception to zero-dependency for database access;
otherwise keep it that way unless there's a strong reason. There is no ORM: `internal/database/entity` structs are plain,
schema-shaped structs scanned via `db:"..."` tags, and every query is
hand-written SQL in `internal/database/` (split by dimensional role across
`dimension_*.go`, `bridge.go`, `fact_*.go`, and `repository.go`). This was a deliberate
move away from GORM — its `AutoMigrate` had a real, reproduced bug where its
relation-direction guesser gets the FK's `ALTER TABLE` backwards whenever a
child's FK column shares its literal name with the parent's own PK column,
which is this schema's own naming convention (`Season.CompetitionID` ==
`Competition.CompetitionID`). Hand-written migrations sidestep it entirely,
and for a schema this size (simple CRUD over ~19 tables), sqlx is enough.

## Lint Is the Source of Truth

`golangci-lint run ./...` (`backend/.golangci.yml`) and `go run ./cmd/layout ./...` (both from `backend/`, or `make lint-backend` / `make lint` from the root)
enforce formatting, import grouping, declaration grouping (`type ( )`,
`const ( )`) and order, function order, constructor naming, and where
db entities live. Those rules are not repeated here: deterministic checks win
over this file. If a rule below contradicts the linters, the linters are right
and this file is stale.

## Structure

One file per entity in `pkg/football` and `internal/fifa`, named after the
entity: `stadium.go`, `referee.go`, `city.go`. Its enum, its `String()`, and
its response types all live in that file.

## Admin Authentication

`/api/admin/*` sits behind `auth.Service.RequireAdmin` (mounted in `internal/router`; only
`/api/admin/auth/*`, the login routes, is outside it). Without a session it answers `401`, outside
`OIDC_ADMIN_GROUP` `403`, and a write without the `X-Admin-Request` header `403`. The API fails to
start without `OIDC_*` and `SESSION_SECRET` unless `ADMIN_AUTH_DISABLED=true`, a dev-only bypass
that `make api` turns on and that must never be set in a deployment. The identity provider is
contacted at the first login, not at startup, so the public routes do not depend on it. A new admin
endpoint needs nothing extra: mount it in the admin handler and it is protected. Setup and variables:
`README.md`.

## Code Standards

### Identifiers: `ID` For Numbers, `Code` for Strings

Numeric IDs are **always `uint`**, never `string`, and end in `ID`:
`StadiumID`, `TeamID`, `PlayerID`, `SeasonID`.

String identifiers end in `Code`: `CountryCode` (`"MEX"`),
`ConfederationCode` (`"CAF"`), `AssociationCode`, `ISO2Code`.

FIFA sends numeric IDs as strings (`"400098290"`). Convert with `stringToUint`
in the mapping layer — the domain never sees a stringly-typed ID.

### `ToDomain()` Does All Mapping

Every `*Response` type has a `ToDomain()` returning its `football` entity. This
is the only place FIFA's shape is allowed to leak. Plain lists map through the
generic `mapSlice` / `mapIndexed` / `mapPlayerStats` helpers in `client.go`;
only list types with custom mapping rules (e.g. `CompetitionsResponse` filtering
non-numeric IDs, `BookingsResponse` promoting second yellows) define their own
slice type and `ToDomain()`.

```go
func (sr StadiumResponse) ToDomain() football.Stadium { ... }
```

`Client` methods stay thin: build URL → `doGet` → `ToDomain()`. No logic.

### Pointers Only Where the Zero Value Lies

Default to zero values for absent data. Use a pointer **only** when `0` is a
real, wrong meaning:

- `Stadium.Turf *Turf` — `0` means `Artificial`, so a null would claim an
  artificial pitch.
- `Stadium.Location` / `City.Location *Location` — `{0,0}` is a real place.
- But `Capacity uint` (null → `0` reads as unset) and `Built time.Time`
  (null → zero time) need no pointer.

### Enums

`uint`-based named type with a `String()` returning `"Unknown"` in `default`.
Match FIFA's numbering where possible; when their `0` is a meaningful value,
use a pointer rather than shifting the constants.

### JSON Tags

- `pkg/football`: `snake_case` (`json:"country_code"`).
- `internal/fifa`: mirror FIFA's _PascalCase_ exactly (`json:"IdStadium"`).

### Reuse the Client Helpers

In `internal/fifa/client.go` — don't reinvent these:

- `LocalizedString` + `.Value()` — for FIFA's `[{Locale, Description}]` arrays.
  Note: not every text field is localized. `Country.Name` and `City.Name` are
  plain strings while their `Alias` is localized. Check the payload.
- `stringToUint` — string ID → `uint`.
- `stringPtrToUintPtr` — `*string` ID → `*uint`, nil-safe. For FIFA fields
  that are optional string IDs (e.g. `Winner`, `IDPlayer` on a booking).
- `SearchResponse[T]` — the `{ContinuationToken, Results: []T}` paged envelope
  (and `StatsResponse[T]` for `{IdSeason, PlayerStatsList: []T}`).

### Database Entities

Mirrors the `internal/fifa` pattern, but the mapping runs both ways, and the
struct is schema-shaped rather than association-shaped: flat FK columns
(`CompetitionID uint`), never an embedded parent struct (no `Competition
Competition` field) — sqlx doesn't do relation loading, so there's nothing
for one to do. Where an entity's file lives is enforced by `layout`:

```go
type (
	Player struct {
		PlayerID  uint         `db:"player_id"`
		Name      string       `db:"name"`
		ShortName string       `db:"short_name"`
		BirthDate sql.NullTime `db:"birth_date"`
		Weight    float64      `db:"weight"`
		Height    float64      `db:"height"`
		CreatedAt time.Time    `db:"created_at"`
		UpdatedAt time.Time    `db:"updated_at"`
	}
)

func NewPlayer(p football.Player) Player { ... }  // domain -> entity

func (p Player) ToDomain() football.Player { ... } // entity -> domain
```

- Every field gets an explicit `db:"snake_case"` tag — sqlx's default mapper
  only lowercases field names, it doesn't snake_case them.
- Nullable columns and `LEFT JOIN` columns use `sql.NullInt64`,
  `sql.NullString`, `sql.NullFloat64` and `sql.NullTime` (via the conversion
  helpers in `internal/database/entity/null.go`), never Go pointers, so reads
  avoid per-field heap allocations and `COALESCE(...)` wrappers while keeping
  `database/sql` out of `pkg/football`.
- Shared column groups are embedded (e.g. `MatchDetailsKey` for composite-key
  detail tables, `StadiumMetadata` for `LEFT JOIN stadium_metadata`).
- `CreatedAt`/`UpdatedAt` default to `now()` in Postgres (`NOT NULL DEFAULT
  now()`) and are stamped explicitly with `now()` in INSERT SQL.
- Enforce `NOT NULL` + sensible `DEFAULT`s, `DOUBLE PRECISION` for floats,
  domain-invariant `CHECK` constraints, and B-tree indexes strictly for real
  FK/query paths in `internal/database` (no speculative indexes).
- `Postgres` in `internal/database/repository.go` is the repository — one
  struct wrapping `*sqlx.DB`, with its methods organized across `dimension_*.go`,
  `bridge.go`, and `fact_*.go` (plus shared transaction/batch helpers and
  `SaveFailedEvent` in `repository.go`). Thin methods per query (`GetPlayerByID`)
  convert to/from `entity` and return `football` types. Reads use
  `GetContext`/`SelectContext` against `entity` structs; writes use
  `NamedExecContext` with `:field` placeholders bound to an `entity` struct's
  `db` tags. `sql.ErrNoRows` (not GORM's `ErrRecordNotFound`) is what maps to
  `football.ErrRecordNotFound`. Same "no logic beyond the mapping" rule as
  `Client` in `internal/fifa`.

### Migrations

`migrations/01_schema.sql` is the single source of truth for the schema
(every table, primary key, and foreign key, hand-written — no `AutoMigrate`),
followed by `migrations/02_stadium_metadata.sql` for curated secondary stadium
attributes. They read as the first load of a new database: no `IF NOT EXISTS`, no upgrade
blocks. Both are mounted read-only into Postgres's
`/docker-entrypoint-initdb.d/` in `compose.yml` so a fresh database volume is
initialized automatically on first boot (integration tests apply them from disk
when creating `fifa_test`). Because Postgres only runs init scripts against an
empty data volume, a change to the schema needs the volume recreated
(`docker compose down -v`) or, on a database that must keep its data, an
`ALTER TABLE` / `CREATE TABLE` written by hand and applied with `psql`; the scripts
are then updated to the final shape, as if the database had been created with it.
`backend/patches/` holds one-off data patches for existing databases (not mounted in
`initdb.d`).

`season_stats` and `season_top_scorer` carry `source` (`fifa` | `derived`).
The admin's statistics recompute writes `derived` rows from `match`, `match_goal`,
`match_assist`, `match_booking`, `match_player` and `match_substitution` (FIFA
sends zeros for a running edition); by default it only fills what FIFA left
empty, "Forçar" (`force=true`) recomputes everything derivable. The ingestion upserts never
let a zero from FIFA overwrite a derived row (real data with `matches_played > 0`
takes it back) nor a `penalty_goals` of 0 replace a stored count. Conventions,
validated against Qatar 2022 (`force=true` reproduces FIFA's numbers): `Played`
is the `match_status` of a finished match; `regular_score_*` already includes
extra time and own goals, shootout kicks excluded; yellow cards per match
count `Yellow` + `DoubleYellow`, red only `Red`; average attendance ignores
matches without attendance; top scorer goals exclude own goals and
`PenaltyShootout`; appearances are starters plus substitutes who came on (from
`match_substitution`, since 2026 lineups have no `field_status`); rank orders
by goals, assists, fewer minutes. The same recompute fills `season.champion_team_id`
when FIFA names none (Brazil 1950: no `Final` stage, the title came from a final
league round): if the last stage is `League` and fully played, the first of its
`standing` table is the champion; a FIFA champion is never replaced. The
frontend's `finalOf` (`lib/format.ts`) then shows the champion's last match of
that round as the "final" (chip "Decisão").
The team history reads the same table for the runner-up: `ListSeasonRunnersUp` returns the second of
that last league stage for an edition with no `Final` stage and every match played, so Brazil 1950
shows as vice-champion (`TeamEdition.RunnerUp`).

Each admin recompute is a row of `admin_job_run` (`job_type`, `season_id`,
`force`, `status` queued → running → succeeded | failed, `result` JSON, `error`,
timestamps): the API creates it `queued` and publishes
`SEASON_STATS_RECOMPUTE_REQUESTED`; the worker marks it `running`, runs
`RecomputeSeasonStats` and closes it (a retry reuses the same row). A partial
unique index allows one queued/running run per job type and season, and the API
answers `409` for a second one; "recompute all" queues one run per season and
skips the ones with an active run.

The admin ingestion is also a run (`job_type = 'ingestion'`, `competition_id`,
one active run per competition, `409` for a second): `RequestIngestion` creates
it and publishes `INGESTION_REQUESTED` with the `run_id`, the worker's
`RunIngestion` starts it and `Backfill` seeds `admin_job_step` (season × the
steps of `football.IngestionSteps()`, keyed by handler name) before publishing the
seasons. The `run_id` and `season_id` travel in the message metadata (not in the
envelopes); the `StepTracker` middleware records each attempt and `FailedEventMiddleware`
marks a parked event's step `failed`; the run closes when no step is pending or
running (`SettleIngestionRun`). Details in `backend/docs/ingestion-pipeline.md` §6.

The stadium photos are a third job type (`job_type = 'stadium_photos'`, one `season_id`): the
admin's Fotos tab lists the stadiums of an edition's matches (`match.stadium_id`) with the
state of each photo, and queues `STADIUM_PHOTOS_DOWNLOAD_REQUESTED` (the whole edition, or one
stadium, which is downloaded again even when stored). The photo source's rate limit is global, so
a partial unique index allows one active `stadium_photos` run in the whole system (`409` for
another, whatever the season). The worker's `RunStadiumPhotosDownload` skips stored photos,
pauses 1 s between downloads and retries once after 10 s on a 429. A download that fails does not
fail the run: it is recorded on the stadium (`stadium_photo`: last attempt, error, attempts) and
counted in the run's result (`downloaded`/`skipped`/`failed`); only a database or context error
fails the run. The disk is the source of truth for "stored": a photo is stored when its file
exists in `STADIUM_IMAGES_DIR`, and `stadium_photo` only records attempts, so a file deleted by
hand reads as pending again. The API and the worker must see the same `STADIUM_IMAGES_DIR`.

The FIFA team ranking is a fourth job type (`job_type = 'team_rankings'`, global: one active run in the whole
system, `409` for another). The worker's `RunTeamRankingsRefresh` reads the approved ranking of each gender
(`fifarankings/rankings/approved?sportType=0`) and the publication date from `rankingschedules/all`
(`approved` carries none; see `backend/docs/fifa-api.md`) and upserts `team_ranking`, keyed `(team_id, published_at)` so history accumulates
with each refresh. It has no foreign key to `team` (205 teams per gender, the project stores fewer). The
public `GET /api/seasons/{id}/probabilities` turns the latest points of both sides of an upcoming match into
home/draw/away chances with `football.WinProbability` (Davidson model on top of the Elo-like points, no home
advantage; fixtures with an undecided or unranked side are left out). The ranking is a separate refresh, so
run it after the ingestion.

Where to watch is a fifth job type (`job_type = 'broadcasts'`, one `season_id`, one active run per season,
`409` for a second). FIFA's `GET /watch/season/{id}/{country}` (about 97 KB; the route without a country is
8.6 MB and ignores filters; see `backend/docs/fifa-api.md`) is read for each country of `broadcast_country`, a list edited in the admin's
Transmissões tab (`GET/PUT/DELETE /api/admin/broadcast-countries[/{code}]`, three letters, `BRA` seeded; the
`feature_flag` table is boolean-only, so it cannot hold a list) and stored in `match_broadcast`, one row per
match, country and channel, replaced per season and country on each fetch (a country with an empty answer is
cleared, the others are untouched; removing a country from the list keeps what it stored). Two ways in: the
chain step `fetch_broadcasts_on_matches_fetched`, which skips editions that have ended (their schedule no longer
changes), and the admin's "Atualizar transmissões" run (`BROADCASTS_REFRESH_REQUESTED`, `RunBroadcastsRefresh`),
which fetches any edition. There is no scheduler: a later refresh is the button, or the next ingestion. A country
FIFA fails on is counted in the run's result (`failed`) and does not stop the others. `GET
/api/matches/{id}/broadcasts?country=` serves a match's channels (Brazil by default, `400` for a country that is
not on the list, `404` for a hidden season) and the match page shows "Onde assistir" only when it is not empty.

The admin follows its jobs through Server-Sent Events: `GET /api/admin/events` (behind `RequireAdmin`, exempt
from the 30 s request timeout in `internal/router`) sends `event: changed` with `{"topic":"job"|"photos"}`
and a `: ping` every 25 s, and carries no data: the pages read their usual endpoints again (`admin/src/lib/events.ts`,
one shared `EventSource`; a 30 s poll stays as a fallback). The signal comes from Postgres: statement-level
triggers on `admin_job_run`, `admin_job_step` and `stadium_photo` run `pg_notify('admin_changes', table)`, so the
worker needs no code to announce a change, and `internal/adminevents` listens on one dedicated connection and
coalesces a burst into one event per topic per 300 ms. A reverse proxy must not buffer the stream
(`web/default.conf.template` has the location, in the admin's server block).

The fdh-api statistics (FIFA's undocumented `fdh-api.fifa.com/v1`, `backend/docs/fdh-api.md`) live in
`match_team_stat`, `match_player_stat`, `season_team_stat`, `season_player_stat` (rows of `(name, value)`,
never a column per metric: the set of names differs by edition and a new one is data) and
`match_power_ranking` / `season_power_ranking` (one row per player and category). `match.ifes_id` is the
match's key in that API. Team 0 is FIFA's `-1` entry (not a team); team and player ids are not foreign keys.
The steps `fetch_season_statistics_on_matches_fetched` and, for the matches, one per resource
(`fetch_match_team_statistics_on_matches_fetched`, `fetch_match_player_statistics_on_matches_fetched`,
`fetch_match_power_ranking_on_matches_fetched`) read it through `fifa.FDHClient`, which treats a 404 as "no
data", never as a failure. The three match steps are separate consumer groups so they run at the same time; each
only asks for played matches with an `ifes_id` and no row in its own table (`match_team_stat`,
`match_player_stat`, `match_power_ranking`), one request per match, waiting `FDH_REQUEST_DELAY` (default 2s)
between its requests (about three requests every two seconds in all). A match FIFA publishes no power ranking
for (the 2022 final) stays pending for that step and is asked again on the next ingestion. Runs recorded before
the split carry the old step `fetch_match_statistics_on_matches_fetched`.

A match's stored statistics are served by `GET /api/matches/{id}/statistics` (`football.MatchStatistics`: team and
player metrics plus the power ranking; empty lists for a match FIFA has no data for, `404` for an unknown match or a
hidden season). The match page's "Destaques" shows the top of the power ranking (each player's best rank among their
categories) and a per-team table of the players' metrics; match `TotalDistance` is in meters, shown in km.
The "Estatísticas" tab of the same page compares the two teams from the `teams` of that response
(`frontend/src/lib/teamStats.ts`, no route of its own): home and away follow the match, FIFA's team 0 (the contested
possession) is not a side, a metric neither team has (`XG` in 2022) is left out, and the tab disappears when no row
is left. Possession has one source per match, never both, because the fdh-api disagrees with `api.fifa.com` on the 2022
final (46.5 vs 51.9): `api.fifa.com`'s (`match.home_possession` / `away_possession`, a percentage, `NULL` when FIFA sent
none, as for every 2026 match) comes first and the fdh-api's is the fallback.

`GET /api/players/{id}/photo` serves the stored photo (`PLAYER_IMAGES_DIR`, read by the API; the worker writes the
same directory, so both must see it) with a week of public cache, and answers `404` when there is none, which is the
normal case: only the 2022 and 2026 World Cups have pictures, so the frontend shows a placeholder on a `404`. The player
reads carry no photo field (`football.Player` stays free of it); age comes from `birth_date`. Like the player search and
profile, the route does not check season visibility (the known leak above).

The player pictures (`GET /players/seasons/{id}?count=1000`, `PlayerPicture`; see `backend/docs/fifa-api.md`) are read by the step
`fetch_player_photos_on_matches_fetched` into `player.photo_url` and `player.photo_guid`; only the 2022 and 2026 World
Cups have them. The step publishes `PLAYER_PHOTO_SAVED` for every picture it lists, new or not (at-least-once: the
download consumer is the idempotent side and skips what it has). The cached `football.Player` does not carry the picture.

The download is `FetchPlayerPhoto` (`download_player_photo_on_player_photo_saved`, group `fifa-dataset-player-photo-download`, not an
ingestion step): it skips a photo whose file is in `PLAYER_IMAGES_DIR` and whose GUID equals the one in Redis
(`player_photo:{id}`, no expiry, fail-open: a lost marker only costs a repeated download), otherwise it downloads and
then records the GUID. Only `https://digitalhub.fifa.com` URLs are fetched (the URL comes in an event); anything else
fails with `ErrInvalidInput` and is parked. The router hands the consumer one message at a time and the use case caps the
downloads in flight; a 429 returns `ErrRateLimited` and the router's retry (1 s to 30 s, 5 attempts) backs off. The
counter `fifa_dataset_player_photo_downloads_total{result=downloaded|skipped|failed}` follows it. The API and the worker must
see the same `PLAYER_IMAGES_DIR`.

The coaches (`GET /coaches/season/{id}?count=500`; see `backend/docs/fifa-api.md`) are read by the step `fetch_coaches_on_matches_fetched` into
`coach`, keyed `(season_id, team_id, coach_id)` and carrying every coach FIFA lists, the manager (`Role` 0) and the
assistants (`Role` 1), with the role stored as the `football.CoachRole` name. `GET
/api/teams/{id}/seasons/{seasonID}/coaches` serves a team's coaches, manager first (`404` for a hidden season, an empty
list when there are none). FIFA sends no coach picture, `JoinDate` or `PictureUrl`.

The season player statistics are read by two public routes: `GET /api/players/{id}/statistics` (one entry
per edition, newest first, each with the player's team, minutes and per-90 values; empty list when there is
none; editions `SeasonVisibility` hides are dropped) and `GET /api/seasons/{id}/player-rankings/{metric}`
(`xg`, `pressures`, `saves`, `clean-sheets`, `top-speed`, `distance`, defined in `football.StatMetrics()`;
an unknown metric is `400`, an edition without the metric an empty ranking). Conventions, checked against the
live API: `TimePlayed` is in minutes, `TotalDistance` in meters (the API serves kilometers), `TopSpeed` in km/h;
the names differ by edition (`XG` does not exist in 2022, `GoalkeeperSaves` is also sent as `GKSaves` in 2026,
`CleanSheets` is not sent per player in 2026), so a ranking lists every name that carries it and takes the
larger value; per-90 values exist only for counting metrics, and a ranking line gets one only from 90 minutes
(`football.MinMinutesForPer90Ranking`). `Goals` and `Assists` on the player's statistics come from
`season_top_scorer`, never from FIFA's counters, so the player page and the top scorers agree.

The season team statistics and the power ranking feed the overview's highlights through two more public
routes: `GET /api/seasons/{id}/team-rankings/{metric}` (`xg`, `distance`, `possession`, `goals-conceded`, defined
in `football.TeamStatMetrics()`; an unknown metric is `400`, an edition without the metric an empty ranking) and
`GET /api/seasons/{id}/power-ranking?category=` (`attacking` by default, then `defensive`, `creativity`,
`in_possession`, `defending_the_goal`; the top 10 by FIFA's rank, an empty list for an edition FIFA publishes none
for, which today is the 2026 World Cup only). Conventions: the season `Possession` is already a percentage (57.9;
the match one is a fraction) and is served as is; `xg`, `distance` and `goals-conceded` are served per match played (`value`) with the
season total beside it (`total`), so a running edition does not favour the teams that played more; `goals-conceded`
orders the fewest first and keeps a clean sheet (`0`); team 0 (FIFA's `-1` entry) never ranks. The frontend's
overview (`SeasonHighlights`, `SeasonPowerRanking`) hides each card or block that comes back empty.

The team tactical profile (issue #86) reads the same `season_team_stat` rows. `football.TeamStatMetrics()` carries a
`Group` per metric (`threat`, `physical`, `linebreaks`, `phases`, in display order); a metric with no group
(`goals-conceded`) is a ranking only. Every grouped metric is also served by `team-rankings/{key}` (`threat`,
`pitch-control`, `forced-turnovers`, `high-speed-running`, `high-speed-sprinting`, `sprints`, `linebreaks-*`, `phase-*`),
and `GET /api/seasons/{id}/team-profiles` serves every team's profile in one read (`ListSeasonTeamStats`, one
query): per team, each metric with its `value` (per match, `total` beside it, except the averages `pitch-control` and
`possession`), `rank` and `of` (the teams that have the metric: a zero from FIFA is "no data" and is left out, never
ranked last). A metric an edition lacks is absent from the profile, never a zero: the 2022 World Cup only has
`DistanceHighSpeedRunning`, `DistanceHighSpeedSprinting` and `ForcedTurnovers`, the 2026 one has all of them. The
`PhaseAggregate*` and `Threat` units are not documented by FIFA, so they are served as `score`: only the order between
teams means something. The frontend's `Perfil tático` (team page) and sort/compare (edition's teams) hide what comes
back empty.

Fixtures not yet played are stored in `match` itself (no fixtures table):
`home_team_id`, `away_team_id`, `attendance` and `regular_score_*` are nullable
(an undecided side or an unplayed score is NULL, never `0`).

A substitution needs both players, so one FIFA sends without `IdPlayerOn` or `IdPlayerOff` (a handful of old
World Cup matches) is not stored in `match_substitution`, whose two player columns are `NOT NULL`: `SaveMatchDetails`
parks it in `match_substitution_review` (the side FIFA sent filled, the other `NULL`, a `CHECK` that at most one is).
The admin's Revisão tab (`GET /api/admin/substitution-reviews`, `PUT .../{matchID}/{teamID}/{sequence}` with
`{"player_id"}`) lists them with the squad players of that team and match that can fill the gap (the incoming one
from the bench, `match_player.status = 'Sub'`, minus those other substitutions already used; the outgoing one from
anyone no other substitution took off), and a pick outside that list is `400`. Resolving moves the row to
`match_substitution` in one transaction. A substitution already stored is never sent back to review by a later
ingestion, and a complete one that arrives later clears the review on its key. Until named, the substitution is
absent from the public match. The 8 known cases and who came on in each are in
`backend/docs/historical-missing-substitutions.md`; `backend/patches/match_substitution_review.sql` moves them into
the review table on a database ingested before it existed.

Players the squads endpoint omits (one who played a match can be missing, as `58666`, Poland 1938) are not
seeded: the handlers that save rows pointing at `player` call `usecase.EnsurePlayers` first, which fetches the
missing ones from `GET /players/{id}` (`Client.GetPlayer`; FIFA answers an unknown id with `200` and `null`,
which fails the event with `ErrRecordNotFound` instead of creating a placeholder). `squad_player` stays FIFA's
list; `GetSquadByTeamAndSeasonID` adds, on read, the players in `match_player` for that team and season with no
`squad_player` row. Details in `backend/docs/ingestion-pipeline.md`, "Missing players".

## Upcoming Seasons

FIFA publishes calendars before a season starts (Women's World Cup 2027,
season `289120`): `MatchStatus 1`, null scores, null `Home`/`Away` for slots not
decided yet, and non-numeric `IdTeam` in standings. They are stored as plain
`match` rows, with these rules:

- `football.MatchTeam.TeamID == 0` means the side is undecided (`PlaceHolderHome/Away`
  say which slot); the database stores NULL. Scores are NULL only for `ToBePlayed`.
- `Backfill` loads every season, upcoming ones included; what the public API shows is
  decided by `SeasonVisibility` (below).
- `FetchMatches` publishes `MATCH_SAVED` only for matches that are neither
  `ToBePlayed` nor `Live`; `FetchStandings` drops lines whose `IdTeam` is not numeric.
- Visibility: `usecase.SeasonVisibility` (`pkg/usecase/season_visibility.go`) decides
  what the public API shows. A started season is always shown. Of the upcoming ones
  only the next of each competition is, and only while the `show-upcoming-seasons`
  flag is on. Flags live in the `feature_flag` table (seeded off in `01_schema.sql`)
  and are switched in the
  admin's "Flags" tab (`GET /api/admin/flags`, `PUT /api/admin/flags/{name}`); the API
  caches them and picks a change up within 15 s. The admin toggles the seeded flags, it
  does not create new ones. A hidden season is missing from the edition list and answers
  `404` on `/api/seasons/{id}/*`, on a match of it and on its squads; the admin is
  not affected. Known leak: player search and profile can still list squad members
  of a hidden edition.
- Teams: `FetchQualifiedTeams` (`GET /teamsqualified/season/{id}`) stores the teams FIFA
  lists as qualified in `season_qualified_team`, so an edition's team list
  (`ListSeasonTeams`) shows them before any fixture names them.
- Third places: `FetchThirdPlaceStandings` (`GET /groupstanding/third/{id}`) stores FIFA's ranking
  of the third-placed teams in `third_place_standing` (same columns as `standing`, where `position`
  is the rank among the thirds), replacing the season's rows on each run; an edition without the
  ranking (the list comes back empty) keeps nothing. `GET /api/seasons/{id}/third-place` serves it
  (`ThirdPlaceEntry`: the standing line, the team and the group) and the frontend's Grupos page shows
  the block only when it is not empty.
- Reads: `?status=ToBePlayed` on `/api/seasons/{id}/matches`; match counts (competition
  list, stadiums) count `Played` only; `SeasonSummary.upcoming` marks a season whose
  `start_date` is in the future.

## Adding an Endpoint

For `api.fifa.com/api/v3` (`Client`):
1. Check `backend/docs/swagger_v1.json` and `backend/docs/fifa-api.md` (known quirks
   and live-verified routes), then **verify against the live API** — swagger and
   reality diverge (nullable fields especially). The swagger file is FIFA's spec as
   served at `https://api.fifa.com/ApiFdcpSwagger/docs/v1` (UI:
   `https://api.fifa.com/ApiFdcpSwagger/ui/index`), captured 2026-12-13. If an
   endpoint is missing, refresh it with
   `curl -s https://api.fifa.com/ApiFdcpSwagger/docs/v1 -o backend/docs/swagger_v1.json`.
2. Domain entity in `pkg/football/<entity>.go`.
3. `<Entity>Response` with `ToDomain()` in `internal/fifa/<entity>.go`.
4. Thin `Get<Entity>` on `Client`.

For `fdh-api.fifa.com/v1` (`FDHClient`, `internal/fifa/fdh.go`): there is no swagger;
check `backend/docs/fdh-api.md` for routes, `IdIFES` keying, metric differences by
edition, and 404-as-empty semantics, and verify payloads live.

Reference IDs for manual checks: competition `17` (FIFA World Cup), season
`285023` (2026), season `255711` (Qatar 2022 — use this for referees; 2026 has
no officials assigned yet), team `1903518` (América), match `400128145`
(Qatar 2022 Final — goes to extra time and penalties, so it exercises
`MatchPeriod` values a regular-time match never does).

## Known Gaps

- Stale JSON tags in `pkg/football`: `Squad.TeamID` is tagged `squad_id`,
  `Player.Weight` is tagged `width`.

## Commits

Conventional commits (`feat:`, `refactor:`, `docs:`, `fix:`). Explain *why* in
the body. Keep commits narrow — one endpoint or one concern each.

## Documentation

The `editor` agent (`.claude/agents/editor.md`) audits and fixes code comments and `.md` prose,
checking each claim against the code, with the `golang-documentation`, `golang-code-style`,
`golang-naming`, `golang-lint` and `golang-error-handling` skills. It runs only when explicitly asked
(`@editor`), never on its own or as a step of another task. By default it works on the branch diff against
`main`; it reports findings as `bloqueante`, `importante` or `sugestão`.

## Pull Requests

`origin` is GitHub (`alancesar/almanaque`) — use `gh` (`gh pr create`, `gh pr view`, ...);
it runs CI/CD: `.github/workflows/ci.yml` (lint, tests, builds) and `cd.yml` (images on
`ghcr.io`, SSH deploy from `main`); the production compose lives only on the VPS (outside
this repo); `web/` holds the frontend nginx Dockerfile and template. Details in `README.md`
("CI/CD"). The `gitea` remote (`gitea.alancesar.org`) is a secondary remote; when interacting
with it, use the `gt` CLI (`gt pr create`, `gt pr view`, ...), not `tea`.
