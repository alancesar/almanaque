# Domain Features, Admin Jobs & Business Rules

Reference specification for implemented features, admin background jobs,
statistics derivations, media pipelines, and visibility rules across `backend/`,
`frontend/`, and `admin/`. Open only the section relevant to your task.

---

## Admin Pages Overview

`admin/` covers eight operational tabs behind `/api/admin/*` (`auth.Service.RequireAdmin`):

- **Estatísticas**: queues the recompute of `season_stats` and `season_top_scorer` from stored matches, per edition or for all (`RequestSeasonStatsRecompute` / `RunSeasonStatsRecompute` over `RecomputeSeasonStats`, SQL in `fact_season_aggregate.go`; runs recorded in `admin_job_run`, `fact_job_run.go`).
- **Ingestão**: ingestion runs per competition with progress per edition and step.
- **Estádios**: stadiums of an edition with the state of each photo; queues downloading missing ones or retrying a single stadium, and takes the CSV of the curated stadiums (`ImportStadiums` / `ListSeasonStadiumPhotos` / `RequestStadiumPhotosDownload` / `RunStadiumPhotosDownload`).
- **Jogadores**: how many players have a photo from FIFA, from Wikimedia Commons, pending, failed or none; takes the CSV of the names (`ImportPlayerNames`) and the CSV with the sources and credits of the photos, which queues the download (`GetPlayerPhotosStatus` / `ImportPlayerPhotos` / `RequestPlayerPhotosDownload` / `RunPlayerPhotosDownload`).
- **Transmissões**: countries whose broadcasts are fetched and a per-edition refresh (`RequestBroadcastsRefresh` / `RunBroadcastsRefresh`).
- **Rankings**: last stored FIFA ranking per gender and queues its refresh (`RequestTeamRankingsRefresh` / `RunTeamRankingsRefresh`).
- **Revisão**: substitutions FIFA sent without a player (`ListSubstitutionReviews` / `ResolveSubstitutionReview`).
- **Failed events** (API only, no tab yet): events parked in `failed_event`, republished to the handler they failed in or discarded (`ListFailedEvents` / `RepublishFailedEvent` / `DiscardFailedEvent`; flow in `ingestion-pipeline.md` §1).
- **Flags**: toggles seeded feature flags (`GET /api/admin/flags`, `PUT /api/admin/flags/{name}`).

---

## Season Statistics Recompute

`season_stats` and `season_top_scorer` carry `source` (`fifa` | `derived`).
The admin's statistics recompute writes `derived` rows from `match`,
`match_goal`, `match_assist`, `match_booking`, `match_player` and
`match_substitution` (FIFA sends zeros for a running edition); by default it
only fills what FIFA left empty, "Forçar" (`force=true`) recomputes everything
derivable. The ingestion upserts never let a zero from FIFA overwrite a derived
row (real data with `matches_played > 0` takes it back) nor a `penalty_goals` of
0 replace a stored count.

Conventions, validated against Qatar 2022 (`force=true` reproduces FIFA's
numbers):

- `Played` is the `match_status` of a finished match.
- `regular_score_*` already includes extra time and own goals, shootout kicks
  excluded.
- Yellow cards per match count `Yellow` + `DoubleYellow`, red only `Red`.
- Average attendance ignores matches without attendance.
- Top scorer goals exclude own goals and `PenaltyShootout`.
- Appearances are starters plus substitutes who came on (from
  `match_substitution`, since 2026 lineups have no `field_status`).
- Rank orders by goals, assists, fewer minutes.
- The same recompute fills `season.champion_team_id` when FIFA names none
  (Brazil 1950: no `Final` stage, the title came from a final league round): if
  the last stage is `League` and fully played, the first of its `standing` table
  is the champion; a FIFA champion is never replaced. The frontend's `finalOf`
  (`lib/format.ts`) then shows the champion's last match of that round as the
  "final" (chip "Decisão").
- The team history reads the same table for the runner-up: `ListSeasonRunnersUp`
  returns the second of that last league stage for an edition with no `Final`
  stage and every match played, so Brazil 1950 shows as vice-champion
  (`TeamEdition.RunnerUp`).

---

## Teams That No Longer Exist (`team_heir`)

FIFA keeps an extinct national team under its own ID, and says which one inherits
its matches. `team_heir` holds those pairs, always with the last heir (Yugoslavia →
Serbia, not Serbia and Montenegro), and `football.TeamHeirs` reads them:

- The heir's team history, titles and head-to-head include the inherited team's
  matches: Germany has West Germany's. Each edition carries the `team` that played it.
- The inherited team keeps its own page, with its own matches only, and leaves the
  team list (`/api/teams/summaries`) unless its heir never played the competition
  (Dutch East Indies in 1938).
- Match pages, squads and an edition's tables show the team that played.

The rows are a seed in `01_schema.sql` and `patches/team_heir.sql`, from
`BeneficiaryTeamIds` in `GET /teams/{id}?includeInheritance=true`. East Germany and
the extinct youth teams have no heir there. There are no foreign keys, since a team
is stored only when an edition it played is ingested.

---

## Admin Background Jobs (`admin_job_run`)

### 1. Season Statistics Recompute (`job_type = 'season_stats_recompute'`)

Each admin recompute is a row of `admin_job_run` (`job_type`, `season_id`,
`force`, `status` queued → running → succeeded | failed, `result` JSON, `error`,
timestamps): the API creates it `queued` and publishes
`SEASON_STATS_RECOMPUTE_REQUESTED`; the worker marks it `running`, runs
`RecomputeSeasonStats` and closes it (a retry reuses the same row). A partial
unique index allows one queued/running run per job type and season, and the API
answers `409` for a second one; "recompute all" queues one run per season and
skips the ones with an active run.

### 2. Ingestion (`job_type = 'ingestion'`)

The admin ingestion is also a run (`job_type = 'ingestion'`, `competition_id`,
one active run per competition, `409` for a second): `RequestIngestion` creates
it and publishes `INGESTION_REQUESTED` with the `run_id`, the worker's
`RunIngestion` starts it and `Backfill` seeds `admin_job_step` (season × the
steps of `job.IngestionSteps()`, keyed by handler name) before publishing
the seasons. The `run_id` and `season_id` travel in the message metadata (not in
the envelopes); the `StepTracker` middleware records each attempt and
`FailedEventMiddleware` marks a parked event's step `failed`; the run closes
when no step is pending or running (`SettleIngestionRun`). Details in
[`ingestion-pipeline.md`](ingestion-pipeline.md) §6.

### 3. Stadium Photos (`job_type = 'stadium_photos'`)

The admin's Estádios tab lists the stadiums of an edition's matches
(`match.stadium_id`) with the state of each photo, and queues
`STADIUM_PHOTOS_DOWNLOAD_REQUESTED` for one `season_id`: the whole edition, or
one stadium, which is downloaded again even when stored. The photo source's rate
limit is global, so a partial unique index allows one active `stadium_photos` run
in the whole system (`409` for another, whatever the season).

The same tab sends a CSV (`PUT /api/admin/stadiums`, the file
`tools/stadium-metadata/stadiums.csv`), which is stored in `stadium_metadata` and
queues one run of every stadium, recorded with no `season_id`. A row replaces
everything about its stadium (an empty field clears it) and a stadium that is not
in the file keeps what it has. One bad row refuses the whole file and names its
line. A new `photo_url` deletes the stadium's `stadium_photo` row, so the photo is
pending again.

The worker's `RunStadiumPhotosDownload` skips stored photos and pauses 1 s between
downloads, and treats a 429 like the player photos (§6): it waits what
`Retry-After` asks and, after five in a row, stops with `rate_limited: true`,
leaving the others pending. A download that fails does not fail the run: it is
recorded on the stadium (`stadium_photo`: last attempt, error, attempts) and
counted in the run's result (`downloaded`/`skipped`/`failed`); only a database or
context error fails the run.

A photo is stored when `stadium_photo.photo_updated_at` is set and its file exists
in `STADIUM_IMAGES_DIR`, so a file deleted by hand reads as pending again. The API
sends `photo_url` and `photo_credit`, and serves the file, only for the ones
recorded as downloaded: an old file is never shown with the credit of the new
source. The API and the worker must see the same `STADIUM_IMAGES_DIR`.

### 4. FIFA Team Rankings (`job_type = 'team_rankings'`)

Global: one active run in the whole system, `409` for another. The worker's
`RunTeamRankingsRefresh` reads the approved ranking of each gender
(`fifarankings/rankings/approved?sportType=0`) and the publication date from
`rankingschedules/all` (`approved` carries none; see [`fifa-api.md`](fifa-api.md))
and upserts `team_ranking`, keyed `(team_id, published_at)` so history
accumulates with each refresh. It has no foreign key to `team` (205 teams per
gender, the project stores fewer). The public
`GET /api/seasons/{id}/probabilities` turns the latest points of both sides of
an upcoming match into home/draw/away chances with `football.WinProbability`
(Davidson model on top of the Elo-like points, no home advantage; fixtures with
an undecided or unranked side are left out). The ranking is a separate refresh,
so run it after the ingestion.

### 5. Where to Watch (`job_type = 'broadcasts'`)

One `season_id`, one active run per season, `409` for a second. FIFA's
`GET /watch/season/{id}/{country}` (about 97 KB; the route without a country is
8.6 MB and ignores filters; see [`fifa-api.md`](fifa-api.md)) is read for each
country of `broadcast_country`, a list edited in the admin's Transmissões tab
(`GET/PUT/DELETE /api/admin/broadcast-countries[/{code}]`, three letters, `BRA`
seeded; the `feature_flag` table is boolean-only, so it cannot hold a list) and
stored in `match_broadcast`, one row per match, country and channel, replaced
per season and country on each fetch (a country with an empty answer is cleared,
the others are untouched; removing a country from the list keeps what it
stored). Two ways in: the chain step `fetch_broadcasts_on_matches_fetched`,
which skips editions that have ended (their schedule no longer changes), and the
admin's "Atualizar transmissões" run (`BROADCASTS_REFRESH_REQUESTED`,
`RunBroadcastsRefresh`), which fetches any edition. A later
refresh is the button, the next ingestion, or the scheduled refresh of a running
edition ([`ingestion-pipeline.md`](ingestion-pipeline.md), §1.5). A country FIFA fails on is
counted in the run's result (`failed`) and does not stop the others.
`GET /api/matches/{id}/broadcasts?country=` serves a match's channels (Brazil by
default, `400` for a country that is not on the list, `404` for a hidden season)
and the match page shows "Onde assistir" only when it is not empty.

### Admin Live Updates (SSE)

The admin follows its jobs through Server-Sent Events: `GET /api/admin/events`
(behind `RequireAdmin`, exempt from the 30 s request timeout in
`internal/router`) sends `event: changed` with `{"topic":"job"|"photos"}` and a
`: ping` every 25 s, and carries no data: the pages read their usual endpoints
again (`admin/src/lib/events.ts`, one shared `EventSource`; a 30 s poll stays as
a fallback). The signal comes from Postgres: statement-level triggers on
`admin_job_run`, `admin_job_step` and `stadium_photo` run
`pg_notify('admin_changes', table)`, so the worker needs no code to announce a
change, and `internal/adminevents` listens on one dedicated connection and
coalesces a burst into one event per topic per 300 ms. A reverse proxy must not
buffer the stream (`web/default.conf.template` has the location, in the admin's
server block).

### 6. Player Photos of Wikimedia Commons (`job_type = 'player_photos'`)

Global: one active run in the whole system, `409` for another. The admin's
Jogadores tab sends a CSV (`PUT /api/admin/player-photos`, the file
`tools/player-metadata/photos.csv`: `player_id`, `image_url`, `source_url`,
`author`, `license`, `license_url`), which is stored in the `photo_*` columns of
`player_metadata` and queues the download. One bad row refuses the whole file
and names its line. A player who is not in the file keeps the photo, an empty
`image_url` removes it, and a player without a row in `player_metadata` is
counted in `unknown`. A new `photo_url` clears `photo_downloaded_at` and
`photo_error`, so that player is pending again.

The worker's `RunPlayerPhotosDownload` skips who has a photo from FIFA and the
files already stored, and pauses 1 s between downloads. On a 429 it waits what
`Retry-After` asks (30 s without one, 15 min at most); after five in a row it
stops and the run succeeds with `rate_limited: true`, leaving the others pending
for "Baixar pendentes". A photo that fails is recorded in `photo_error` and does
not fail the run. A run takes hours, so its message is redelivered: one that
already succeeded is left alone, and one interrupted by a restart of the worker
continues from the files that are missing.

The names of `player_metadata` come from another CSV of the same tab
(`PUT /api/admin/players`, the file `tools/player-metadata/players.csv`), stored at
once with no run. A row replaces the names of its player and keeps the photo, and a
player who is not in the file does not change. Send it first: the photos are only
stored for who has names.

---

## `fdh-api` Statistics, Power Rankings & Tactical Profiles

The `fdh-api` statistics (FIFA's undocumented `fdh-api.fifa.com/v1`,
[`fdh-api.md`](fdh-api.md)) live in `match_team_stat`, `match_player_stat`,
`season_team_stat`, `season_player_stat` (rows of `(name, value)`, never a
column per metric: the set of names differs by edition and a new one is data)
and `match_power_ranking` / `season_power_ranking` (one row per player and
category). `match.ifes_id` is the match's key in that API. Team 0 is FIFA's `-1`
entry (not a team); team and player ids are not foreign keys.

The steps `fetch_season_statistics_on_matches_fetched` and, for the matches, one
per resource (`fetch_match_team_statistics_on_matches_fetched`,
`fetch_match_player_statistics_on_matches_fetched`,
`fetch_match_power_ranking_on_matches_fetched`) read it through
`fifa.FDHClient`, which treats a 404 as "no data", never as a failure. The three
match steps are separate consumer groups so they run at the same time; each
only asks for played matches with an `ifes_id` and no row in its own table
(`match_team_stat`, `match_player_stat`, `match_power_ranking`), one request per
match, waiting `FDH_REQUEST_DELAY` (default 2s) between its requests (about
three requests every two seconds in all). A match FIFA publishes no power
ranking for (the 2022 final) stays pending for that step and is asked again on
the next ingestion. Runs recorded before the split carry the old step
`fetch_match_statistics_on_matches_fetched`.

### Match Statistics

A match's stored statistics are served by `GET /api/matches/{id}/statistics`
(`football.MatchStatistics`: team and player metrics plus the power ranking;
empty lists for a match FIFA has no data for, `404` for an unknown match or a
hidden season). The match page's "Destaques" shows the top of the power ranking
(each player's best rank among their categories) and a per-team table of the
players' metrics; match `TotalDistance` is in meters, shown in km.

The "Estatísticas" tab of the same page compares the two teams from the `teams`
of that response (`frontend/src/lib/teamStats.ts`, no route of its own): home
and away follow the match, FIFA's team 0 (the contested possession) is not a
side, a metric neither team has (`XG` in 2022) is left out, and the tab
disappears when no row is left. Possession has one source per match, never both,
because the `fdh-api` disagrees with `api.fifa.com` on the 2022 final (46.5 vs
51.9): `api.fifa.com`'s (`match.home_possession` / `away_possession`, a
percentage, `NULL` when FIFA sent none, as for every 2026 match) comes first and
the `fdh-api`'s is the fallback. The `fdh-api`'s two sides leave the contested
ball out (5% to 17% of every 2026 match), so the row shows the difference to 100%
as a third bar, "em disputa"; `api.fifa.com`'s already make 100% and have none.

### Season Player Statistics

Served by two public routes: `GET /api/players/{id}/statistics` (one entry per
edition, newest first, each with the player's team, minutes and per-90 values;
empty list when there is none; editions `SeasonVisibility` hides are dropped)
and `GET /api/seasons/{id}/player-rankings/{metric}` (`xg`, `pressures`,
`saves`, `clean-sheets`, `top-speed`, `distance`, defined in
`football.StatMetrics()`; an unknown metric is `400`, an edition without the
metric an empty ranking).

Conventions, checked against the live API: `TimePlayed` is in minutes,
`TotalDistance` in meters (the API serves kilometers), `TopSpeed` in km/h; the
names differ by edition (`XG` does not exist in 2022, `GoalkeeperSaves` is also
sent as `GKSaves` in 2026, `CleanSheets` is not sent per player in 2026), so a
ranking lists every name that carries it and takes the larger value; per-90
values exist only for counting metrics, and a ranking line gets one only from 90
minutes (`football.MinMinutesForPer90Ranking`). `Goals` and `Assists` on the
player's statistics come from `season_top_scorer`, never from FIFA's counters,
so the player page and the top scorers agree.

### Season Team Statistics, Power Ranking & Tactical Profiles

The season team statistics and the power ranking feed the overview's highlights
through two more public routes: `GET /api/seasons/{id}/team-rankings/{metric}`
(`xg`, `distance`, `possession`, `goals-conceded`, defined in
`football.TeamStatMetrics()`; an unknown metric is `400`, an edition without the
metric an empty ranking) and `GET /api/seasons/{id}/power-ranking?category=`
(`attacking` by default, then `defensive`, `creativity`, `in_possession`,
`defending_the_goal`; the top 10 by FIFA's rank, an empty list for an edition
FIFA publishes none for, which today is the 2026 World Cup only). Conventions:
the season `Possession` is already a percentage (57.9; the match one is a
fraction) and is served as is; `xg`, `distance` and `goals-conceded` are served
per match played (`value`) with the season total beside it (`total`), so a
running edition does not favour the teams that played more; `goals-conceded`
orders the fewest first and keeps a clean sheet (`0`); team 0 (FIFA's `-1`
entry) never ranks. The frontend's overview (`SeasonHighlights`,
`SeasonPowerRanking`) hides each card or block that comes back empty.

The team tactical profile (issue #86) reads the same `season_team_stat` rows.
`football.TeamStatMetrics()` carries a `Group` per metric (`threat`, `physical`,
`linebreaks`, `phases`, in display order); a metric with no group
(`goals-conceded`) is a ranking only. Every grouped metric is also served by
`team-rankings/{key}` (`threat`, `pitch-control`, `forced-turnovers`,
`high-speed-running`, `high-speed-sprinting`, `sprints`, `linebreaks-*`,
`phase-*`), and `GET /api/seasons/{id}/team-profiles` serves every team's
profile in one read (`ListSeasonTeamStats`, one query): per team, each metric
with its `value` (per match, `total` beside it, except the averages
`pitch-control` and `possession`), `rank` and `of` (the teams that have the
metric: a zero from FIFA is "no data" and is left out, never ranked last). A
metric an edition lacks is absent from the profile, never a zero: the 2022 World
Cup only has `DistanceHighSpeedRunning`, `DistanceHighSpeedSprinting` and
`ForcedTurnovers`, the 2026 one has all of them. The `PhaseAggregate*` and
`Threat` units are not documented by FIFA, so they are served as `score`: only
the order between teams means something. The frontend's `Perfil tático` (team
page) and sort/compare (edition's teams) hide what comes back empty.

---

## Player Photos & Coaches

`GET /api/players/{id}/photo` serves the stored photo (`PLAYER_IMAGES_DIR`, read
by the API; the worker writes the same directory, so both must see it) with a
week of public cache, and answers `404` when there is none, where the frontend
shows a placeholder. FIFA has pictures only for the men's 2022 and 2026 and the
women's 2023 World Cups. For everyone else the route falls back to the
photo of Wikimedia Commons, when there is one:

- FIFA's file is `<id>.img`, written by the worker, and the one from Commons is
  `<id>.commons`, written by the admin's download (Player Photos of
  Wikimedia Commons, above). The route looks for them in that order on every request, so a picture FIFA
  publishes later takes over by itself; for the same reason the one from Commons
  is sent with `no-cache` and not a week of cache.
- `player_metadata` holds the URL, the author, the licence and the file's page of
  the photos from Commons, loaded by the admin's CSV. The licences require the credit next
  to the photo, so the profile (`GET /api/players/{id}`) carries `photo_credit`
  when the photo served is the one from Commons, and only then. The file is
  served only while `photo_url` and `photo_downloaded_at` are filled.
  `player.photo_url` is unrelated: it is FIFA's.

The player reads carry no photo field (`football.Player`
stays free of it). The page shows `birth_date` and not today's age, since FIFA
does not say who died. Like the player search and
profile, the route does not check season visibility (the known leak below).

The player pictures (`GET /players/seasons/{id}?count=1000`, `PlayerPicture`;
see [`fifa-api.md`](fifa-api.md)) are read by the step
`fetch_player_photos_on_matches_fetched` into `player.photo_url` and
`player.photo_guid`. The step publishes `PLAYER_PHOTO_SAVED` for every picture it lists, new or not
(at-least-once: the download consumer is the idempotent side and skips what it
has). The cached `football.Player` does not carry the picture.

The download is `FetchPlayerPhoto`
(`download_player_photo_on_player_photo_saved`, group
`fifa-dataset-player-photo-download`, not an ingestion step): it skips a photo
whose file is in `PLAYER_IMAGES_DIR` and whose GUID equals the one in Redis
(`player_photo:{id}`, no expiry, fail-open: a lost marker only costs a repeated
download), otherwise it downloads and then records the GUID. Only
`https://digitalhub.fifa.com` URLs are fetched (the URL comes in an event);
anything else fails with `ErrInvalidInput` and is parked. A redirect that leaves
that host or https is refused too (`ErrRedirectRefused`). The router hands the
consumer one message at a time and the use case caps the downloads in flight; a
429 returns `ErrRateLimited` and the router's retry (1 s to 30 s, 5 attempts)
backs off. The counter
`fifa_dataset_player_photo_downloads_total{result=downloaded|skipped|failed}`
follows it. The API and the worker must see the same `PLAYER_IMAGES_DIR`.

The coaches (`GET /coaches/season/{id}?count=500`; see
[`fifa-api.md`](fifa-api.md)) are read by the step
`fetch_coaches_on_matches_fetched` into `coach`, keyed
`(season_id, team_id, coach_id)` and carrying every coach FIFA lists, the
manager (`Role` 0) and the assistants (`Role` 1), with the role stored as the
`football.CoachRole` name. `GET /api/teams/{id}/seasons/{seasonID}/coaches`
serves a team's coaches, manager first (`404` for a hidden season, an empty list
when there are none). FIFA sends no coach picture, `JoinDate` or `PictureUrl`.

---

## Substitution Reviews & Missing Players

Fixtures not yet played are stored in `match` itself (no fixtures table):
`home_team_id`, `away_team_id`, `attendance` and `regular_score_*` are nullable
(an undecided side or an unplayed score is NULL, never `0`).

A substitution needs both players, so one FIFA sends without `IdPlayerOn` or
`IdPlayerOff` (a handful of old World Cup matches) is not stored in
`match_substitution`, whose two player columns are `NOT NULL`:
`SaveMatchDetails` parks it in `match_substitution_review` (the side FIFA sent
filled, the other `NULL`, a `CHECK` that at most one is). The admin's Revisão
tab (`GET /api/admin/substitution-reviews`,
`PUT .../{matchID}/{teamID}/{sequence}` with `{"player_id"}`) lists them with
the squad players of that team and match that can fill the gap (the incoming one
from the bench, `match_player.status = 'Sub'`, minus those other substitutions
already used; the outgoing one from anyone no other substitution took off), and
a pick outside that list is `400`. Resolving moves the row to
`match_substitution` in one transaction. A substitution already stored is never
sent back to review by a later ingestion, and a complete one that arrives later
clears the review on its key. Until named, the substitution is absent from the
public match. The 8 known cases and who came on in each are in
[`historical-missing-substitutions.md`](historical-missing-substitutions.md);
`backend/patches/match_substitution_review.sql` moves them into the review table
on a database ingested before it existed.

Players the squads endpoint omits (one who played a match can be missing, as
`58666`, Poland 1938) are not seeded: the handlers that save rows pointing at
`player` call `player.EnsurePlayers` first, which fetches the missing ones from
`GET /players/{id}` (`Client.GetPlayer`; FIFA answers an unknown id with `200`
and `null`, which fails the event with `ErrRecordNotFound` instead of creating a
placeholder). `squad_player` stays FIFA's list; `GetSquadByTeamAndSeasonID`
adds, on read, the players in `match_player` for that team and season with no
`squad_player` row. Details in [`ingestion-pipeline.md`](ingestion-pipeline.md),
"Missing players".

---

## Upcoming Seasons & Feature Flags

FIFA publishes calendars before a season starts (Women's World Cup 2027, season
`289120`): `MatchStatus 1`, null scores, null `Home`/`Away` for slots not
decided yet, and non-numeric `IdTeam` in standings. They are stored as plain
`match` rows, with these rules:

- `football.MatchTeam.TeamID == 0` means the side is undecided
  (`PlaceHolderHome/Away` say which slot); the database stores NULL. Scores are
  NULL only for `ToBePlayed`.
- `Backfill` loads every season, upcoming ones included; what the public API
  shows is decided by `season.Visibility` (below).
- `FetchMatches` publishes `MATCH_SAVED` only for matches that are neither
  `ToBePlayed` nor `Live`; `FetchStandings` drops lines whose `IdTeam` is not
  numeric.
- **Visibility**: `season.Visibility`
  (`pkg/usecase/season/visibility.go`) decides what the public API shows. A
  started season is always shown. Of the upcoming ones only the next of each
  competition is, and only while the `show-upcoming-seasons` flag is on. Flags
  live in the `feature_flag` table (seeded off in `01_schema.sql`) and are
  switched in the admin's "Flags" tab (`GET /api/admin/flags`,
  `PUT /api/admin/flags/{name}`); the API caches them and picks a change up
  within 15 s. The admin toggles the seeded flags, it does not create new ones.
  A hidden season is missing from the edition list and answers `404` on
  `/api/seasons/{id}/*`, on a match of it and on its squads; the admin is not
  affected. Known leak: player search and profile can still list squad members
  of a hidden edition.
- **Teams**: `FetchQualifiedTeams` (`GET /teamsqualified/season/{id}`) stores
  the teams FIFA lists as qualified in `season_qualified_team`, so an edition's
  team list (`ListSeasonTeams`) shows them before any fixture names them.
- **Third places**: `FetchThirdPlaceStandings` (`GET /groupstanding/third/{id}`)
  stores FIFA's ranking of the third-placed teams in `third_place_standing` (same
  columns as `standing`, where `position` is the rank among the thirds),
  replacing the season's rows on each run; an edition without the ranking (the
  list comes back empty) keeps nothing. `GET /api/seasons/{id}/third-place`
  serves it (`ThirdPlaceEntry`: the standing line, the team and the group) and
  the frontend's Grupos page shows the block only when it is not empty.
- **Reads**: `?status=ToBePlayed` on `/api/seasons/{id}/matches`; match counts
  (competition list, stadiums) count `Played` only; `SeasonSummary.upcoming`
  marks a season whose `start_date` is in the future.
