# Backend Conventions & Code Standards

Engineering standards for the Go module (`almanaque`, under `backend/`).
Deterministic checks (`golangci-lint run ./...` with `backend/.golangci.yml`,
including `depguard`, and `go run ./cmd/layout ./...`) are the source of truth:
if anything below contradicts the linters, the linters win and this document is
stale.

---

## Architecture & Persistence Rationale

The split is the point: FIFA's oddities stay in `internal/fifa`, the database's
oddities stay in `internal/database`, and `pkg/football` stays clean (pure
football domain entities, with application errors in `pkg/apperr`, feature-flag
models in `pkg/featureflag`, and operational admin job/ingestion views in
`pkg/job`). Dependencies point one way — `internal/fifa`, `internal/database`,
and `pkg/job` import `pkg/football`, never the reverse (enforced by `depguard`
in `backend/.golangci.yml`).

`sqlx` is the one exception to zero-dependency for database access; otherwise
keep it that way unless there's a strong reason. There is no ORM:
`internal/database/entity` structs are plain, schema-shaped structs scanned via
`db:"..."` tags, and every query is hand-written SQL in `internal/database/`
(split by dimensional role across `dimension_*.go`, `bridge.go`, `fact_*.go`,
and `repository.go`). This was a deliberate move away from GORM — its
`AutoMigrate` had a real, reproduced bug where its relation-direction guesser
gets the FK's `ALTER TABLE` backwards whenever a child's FK column shares its
literal name with the parent's own PK column, which is this schema's own naming
convention (`Season.CompetitionID` == `Competition.CompetitionID`).
Hand-written migrations sidestep it entirely, and for a schema this size (simple
CRUD over ~19 tables), `sqlx` is enough.

## File Structure

One file per entity in `pkg/football` and `internal/fifa`, named after the
entity: `stadium.go`, `referee.go`, `city.go`. Its enum, its `String()`, and its
response types all live in that file.

---

## Code Standards

### Identifiers: `ID` for Numbers, `Code` for Strings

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
Match FIFA's numbering where possible; when their `0` is a meaningful value, use
a pointer rather than shifting the constants.

### JSON Tags

- `pkg/football`: `snake_case` (`json:"country_code"`).
- `internal/fifa`: mirror FIFA's _PascalCase_ exactly (`json:"IdStadium"`).

### Reuse the Client Helpers

In `internal/fifa/client.go` — don't reinvent these:

- `LocalizedString` + `.Value()` — for FIFA's `[{Locale, Description}]` arrays.
  Note: not every text field is localized. `Country.Name` and `City.Name` are
  plain strings while their `Alias` is localized. Check the payload.
- `stringToUint` — string ID → `uint`.
- `stringPtrToUintPtr` — `*string` ID → `*uint`, nil-safe. For FIFA fields that
  are optional string IDs (e.g. `Winner`, `IDPlayer` on a booking).
- `SearchResponse[T]` — the `{ContinuationToken, Results: []T}` paged envelope
  (and `StatsResponse[T]` for `{IdSeason, PlayerStatsList: []T}`).

---

## Database Entities

Mirrors the `internal/fifa` pattern, but the mapping runs both ways, and the
struct is schema-shaped rather than association-shaped: flat FK columns
(`CompetitionID uint`), never an embedded parent struct (no `Competition
Competition` field) — `sqlx` doesn't do relation loading, so there's nothing for
one to do. Where an entity's file lives is enforced by `cmd/layout`:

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

- Every field gets an explicit `db:"snake_case"` tag — `sqlx`'s default mapper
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
- `Postgres` in `internal/database/repository.go` is the repository — one struct
  wrapping `*sqlx.DB`, with its methods organized across `dimension_*.go`,
  `bridge.go`, and `fact_*.go` (plus shared transaction/batch helpers and
  `SaveFailedEvent` in `repository.go`). Thin methods per query
  (`GetPlayerByID`) convert to/from `entity` and return `football` types. Reads
  use `GetContext`/`SelectContext` against `entity` structs; writes use
  `NamedExecContext` with `:field` placeholders bound to an `entity` struct's
  `db` tags. `sql.ErrNoRows` (not GORM's `ErrRecordNotFound`) is what maps to
  `apperr.ErrRecordNotFound`. Same "no logic beyond the mapping" rule as
  `Client` in `internal/fifa`.

---

## Migrations

`backend/migrations/01_schema.sql` is the single source of truth for the schema
(every table, primary key, and foreign key, hand-written — no `AutoMigrate`),
followed by `backend/migrations/02_stadium_metadata.sql` for curated secondary
stadium attributes and `03_player_metadata.sql` for curated player names and
the photos from Wikimedia Commons with their credit. The last two hold only the
schema: their rows come from the CSV files of `tools/`, sent in the admin. They read as the first load of a new database: no `IF NOT EXISTS`, no upgrade
blocks. All are mounted read-only into Postgres's
`/docker-entrypoint-initdb.d/` in `compose.yml` so a fresh database volume is
initialized automatically on first boot (integration tests apply them from disk
when creating `fifa_test`). Because Postgres only runs init scripts against an
empty data volume, a change to the schema needs the volume recreated
(`docker compose down -v`) or, on a database that must keep its data, an
`ALTER TABLE` / `CREATE TABLE` written by hand and applied with `psql`; the
scripts are then updated to the final shape, as if the database had been created
with it. `backend/patches/` holds one-off data patches for existing databases
(not mounted in `initdb.d`).

---

## Adding an Endpoint

For `api.fifa.com/api/v3` (`Client`):

1. Check [`swagger_v1.json`](swagger_v1.json) and [`fifa-api.md`](fifa-api.md)
   (known quirks and live-verified routes), then **verify against the live API**
   — swagger and reality diverge (nullable fields especially). The swagger file
   is FIFA's spec as served at `https://api.fifa.com/ApiFdcpSwagger/docs/v1`
   (UI: `https://api.fifa.com/ApiFdcpSwagger/ui/index`), captured 2026-12-13. If
   an endpoint is missing, refresh it with
   `curl -s https://api.fifa.com/ApiFdcpSwagger/docs/v1 -o backend/docs/swagger_v1.json`.
2. Domain entity in `pkg/football/<entity>.go`.
3. `<Entity>Response` with `ToDomain()` in `internal/fifa/<entity>.go`.
4. Thin `Get<Entity>` on `Client`.

For `fdh-api.fifa.com/v1` (`FDHClient`, `internal/fifa/fdh.go`): there is no
swagger; check [`fdh-api.md`](fdh-api.md) for routes, `IdIFES` keying, metric
differences by edition, and 404-as-empty semantics, and verify payloads live.

Reference IDs for manual checks: competition `17` (FIFA World Cup), season
`285023` (2026), season `255711` (Qatar 2022 — use this for referees; 2026 has
no officials assigned yet), team `1903518` (América), match `400128145` (Qatar
2022 Final — goes to extra time and penalties, so it exercises `MatchPeriod`
values a regular-time match never does).

---

## Known Gaps

- Stale JSON tags in `pkg/football`: `Squad.TeamID` is tagged `squad_id`,
  `Player.Weight` is tagged `width`.
