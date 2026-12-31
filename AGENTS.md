# Almanaque

Go backend (`almanaque`) + React/Vite/Tailwind v4/shadcn/ui web apps (`frontend/`,
`admin/`, UI in PT-BR) ingesting and serving FIFA's public APIs
(`https://api.fifa.com/api/v3` and the undocumented `https://fdh-api.fifa.com/v1`).

## Working Contract & Verification Loop

- **Contract first.** Before non-trivial edits, state `goal`, `constraints`,
  `non_goals` (what must not be touched), and `done_when`.
- **Forbidden actions.** Never delete or weaken existing tests to make checks
  pass, never run `rm -rf`, and never add dependencies (`go.mod`,
  `package.json`) without explicit approval (dual-encoded in `.claude/settings.json`).
- **Map, not manual.** Open only the docs in the **Documentation Map** below
  needed for the current task.
- **Memory outside chat.** For long or multi-session tasks, record decisions,
  dead ends, and next steps in local `PROGRESS.md` (gitignored).
- **Failing test first.** For bug fixes and behavior changes, write/run a test
  that fails on current code ("show the red") before fixing it.
- **Evidence, not self-report.** Never claim "done" or "should pass" without
  command output. Run `make check` (`lint` + `test` + `test-frontend` + `build`),
  or `make check-all` when touching SQL/migrations/integration paths.
- **Three honest exits.** Report `EXPECTED` vs `SAW` on failures:
  1. **Success** — every `done_when` item has passing command evidence.
  2. **Stall** — same failure twice: stop editing, summarize contract, tried
     dead ends, and observed output, and escalate.
  3. **Budget** — hard cap of 3 repair attempts before escalating.

## Undo-Price Gates

| Undo cost | Examples | Gate |
|---|---|---|
| **One-click undo** | Docs, unit tests, isolated bug fixes | Ship on green `make check` |
| **Cleanup undo** | Shared helpers, auth, API contracts, `frontend/` or `admin/` visuals | Green checks + independent review (`designer` before & after visual UI edits; `reviewer` in a separate context for shared/auth/API changes) |
| **No undo** | `backend/migrations/*`, `backend/patches/*`, destructive deletes (`make reset`, `docker compose down -v`), production VPS/CD, force push | Explicit human approval before executing (enforced via `.claude/settings.json`) |

## Repository Map

Run Go commands from `backend/`; the API serves `/api/*` (`/healthz` at root)
and Vite proxies `/api` to `:8080`. Root holds `compose.yml`, `Makefile`
(`make help` for `up`, `down`, `reset`, `check`, `check-all`), `web/` (nginx
Dockerfile + template for production), and `observability/` (Grafana
provisioning only; OTLP export is opt-in via `OTEL_EXPORTER_OTLP_ENDPOINT`).

| Path | Holds |
|---|---|
| `backend/internal/fifa` | `Client` (`api.fifa.com/api/v3`), `FDHClient` (`fdh-api.fifa.com/v1`), `*Response` types, `ToDomain()` mapping |
| `backend/internal/database` | `Postgres` repository (`sqlx`, hand-written SQL: `dimension_*.go`, `bridge.go`, `fact_*.go`); entities in `entity/` |
| `backend/internal/event` | Watermill / Redis Streams pub/sub adapter for `pkg/event` envelopes |
| `backend/internal/handler` | Thin `chi` HTTP handlers (`competition`, `season`, `match`, `team`, `player`, `stadium`, `admin`) over usecases |
| `backend/internal/router` | `cmd/api` middleware stack and handler mounting |
| `backend/internal/auth` | Admin OIDC login (`zitadel/oidc` + Pocket ID), session cookie, `RequireAdmin` |
| `backend/internal/adminevents` | Postgres `LISTEN admin_changes` → coalesced SSE stream for admin |
| `backend/internal/featureflag` | `feature_flag` table cached every 15 s (fails closed) |
| `backend/internal/{photostore,stadiumphoto,playerphoto}` | Shared image downloader + on-disk stadium/player photo stores (`STADIUM_IMAGES_DIR`, `PLAYER_IMAGES_DIR`) |
| `backend/internal/layout` | Custom AST analyzer (`go run ./cmd/layout ./...`): entity placement, declaration/function order, constructor naming |
| `backend/internal/testdb` | Shared Postgres integration-test DB lifecycle, advisory locking, and fixture seeding helpers |
| `backend/pkg/apperr` | Shared application sentinel errors (`ErrRecordNotFound`, `ErrInvalidInput`, `ErrConflict`, `ErrRateLimited`) |
| `backend/pkg/featureflag` | Pure feature-flag model toggled by the admin UI (`FeatureFlag`) |
| `backend/pkg/football` | Pure domain entities (stdlib only — no transport, JSON quirks, or `database/sql`) |
| `backend/pkg/job` | Operational admin job runs, ingestion step tracking, substitution review, and admin status views |
| `backend/pkg/event` | Pure domain event envelopes (`Type` + payload — no broker or FIFA awareness) |
| `backend/pkg/usecase` | Domain subpackages (`competition`, `season`, `match`, `player`, `team`, `stadium`, `stats`, `admin`) over interfaces |
| `backend/migrations/` | Hand-written init SQL (`01_schema.sql`, `02_stadium_metadata.sql`, `03_player_metadata.sql`; schema only, the curated data is in `tools/`) mounted in Postgres `initdb.d` |
| `tools/player-metadata/` | `players.csv` (names) and `photos.csv` (Wikimedia Commons photos), both uploaded to the admin's Jogadores tab, with the standalone Python scripts that write them; not part of the application |
| `tools/stadium-metadata/` | `stadiums.csv` (capacity, opening year, coordinates, photo and its credit), edited by hand and uploaded to the admin's Estádios tab |
| `backend/patches/` | One-off data patches for existing databases (not mounted) |
| `frontend/` · `admin/` | Public explorer (`:5173`) and operational admin (`:5174`), React + Vite + Tailwind v4 + shadcn/ui (PT-BR) |

## Documentation Map

All docs under `backend/docs/` are written in English (new docs too):

- **Go conventions, `sqlx` entities, migrations, adding an endpoint, known gaps** → `backend/docs/conventions.md`
- **Accepted architectural decisions (ADRs — read before structural changes)** → `backend/docs/decisions.md`
- **Features, admin jobs, SSE, `fdh-api` stats/profiles, photos, coaches, upcoming seasons** → `backend/docs/domain-features.md`
- **Ingestion pipeline, events, Redis cache, `admin_job_step` tracking** → `backend/docs/ingestion-pipeline.md`
- **FIFA Public API (`api.fifa.com/api/v3`) live quirks & routes** → `backend/docs/fifa-api.md` (+ `backend/docs/swagger_v1.json`)
- **FIFA FDH API (`fdh-api.fifa.com/v1`) undocumented routes & metrics** → `backend/docs/fdh-api.md`
- **Historical missing substitutions (8 known cases)** → `backend/docs/historical-missing-substitutions.md`
- **Agent harness guardrails & model-upgrade decay check** → `backend/docs/agent-harness.md`

## Always-On Invariants

- **Linters win over prose.** `golangci-lint run ./...` (`backend/.golangci.yml`,
  including `depguard` for dependency direction) and `go run ./cmd/layout ./...`
  are the source of truth. If a doc contradicts them, the linters are right.
- **Admin auth boundary.** `/api/admin/*` sits behind `auth.Service.RequireAdmin`
  (only `/api/admin/auth/*` is public); writes require `X-Admin-Request`.
  `ADMIN_AUTH_DISABLED=true` is dev-only (`make api`) and never set in deploys.
- **Agents & hooks layout.** Skills, subagents, and hooks live canonically under
  `.agents/{skills,agents,hooks}` and are symlinked into `.claude/`.
- **Design gate.** Visual changes in `frontend/` or `admin/` must pass the
  `designer` agent (`.agents/agents/designer.md`) against Paper before and after
  implementation (enforced by `.agents/hooks/design-gate.sh`).
- **Independent reviewer.** `@reviewer` (`.agents/agents/reviewer.md`, read-only)
  reviews diffs against contracts, edge cases, test integrity, and
  `backend/docs/decisions.md` for Cleanup-undo changes or when requested.
- **Doc editor.** `@editor` (`.agents/agents/editor.md`) audits comments and
  `.md` prose **only when explicitly requested** — never invoke proactively.
- **Commits & PRs.** Conventional commits (`feat:`, `refactor:`, `docs:`, `fix:`)
  explaining *why* in the body; keep commits narrow. `origin` is GitHub
  (`alancesar/almanaque`, use `gh`; runs `ci.yml` and `cd.yml` with VPS-local
  compose). `gitea` (`gitea.alancesar.org`) is a secondary remote (use `gt`, not
  `tea`).
