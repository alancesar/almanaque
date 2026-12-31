# Almanaque

End-to-end ingestion pipeline, relational dataset, HTTP API, web explorer, and observability stack for **FIFA World Cup** history (all 23 editions, **1930–2026**).

Built in **Go 1.26** (`sqlx`, Watermill + Redis Streams, `chi`) and **React 19** (Vite, Tailwind CSS v4, shadcn/ui, TanStack Query — UI in PT-BR), backed by **PostgreSQL 17**, **Redis 7.4**, and an OpenTelemetry-based observability stack (**Collector**, **Prometheus**, **Loki**, **Grafana**).

---

## Architecture

The project is split into an asynchronous ingestion pipeline, a read-only HTTP API, a web frontend, and an opt-in, remote observability stack:

```mermaid
flowchart LR
    FIFA["FIFA Public API\n(api.fifa.com/api/v3)"] --> CONS["Worker\n(backend/cmd/worker)"]
    FIFA --> API
    SEC["Secondary Sources\n(openfootball/worldcup,\nWikidata, Wikimedia)"] -. "curated SQL seed" .-> DB

    ADMIN["Admin UI\n(admin/ Vite :5174)"] -- "/api/admin/* proxy" --> API
    API -- "INGESTION_REQUESTED" --> REDIS[("Redis Streams\n(Watermill)")]
    REDIS -- "30 consumer groups\n(FK-ordered pipeline + admin)" --> CONS
    CONS -- "retry + dead-letter\n(failed_event)" --> DB[("PostgreSQL 17\n(fifa)")]

    DB --> API["HTTP API\n(backend/cmd/api :8080)"]
    API -- "/api/* proxy" --> FE["Web Explorer\n(frontend/ Vite :5173)"]

    CONS -- "OTLP metrics + logs + traces\n(opt-in)" --> OTEL["OTel Collector"]
    API -- "OTLP logs + traces\n(opt-in)" --> OTEL
    OTEL --> PROM["Prometheus"]
    OTEL --> LOKI["Loki"]
    OTEL --> TEMPO["Tempo"]
    PROM --> GRAF["Grafana"]
    LOKI --> GRAF
    TEMPO --> GRAF
```

### Layer Boundaries (`backend/`)

- **`pkg/football`** — Pure domain entities (`snake_case` JSON tags), no transport or database dependencies.
- **`pkg/event`** — Domain event envelopes exchanged across process boundaries via Redis Streams.
- **`pkg/usecase`** — Ingestion and read use cases wired against narrow repository/client interfaces.
- **`internal/fifa`** — Thin HTTP client for `https://api.fifa.com/api/v3`, owning PascalCase wire types and `ToDomain()` mappings.
- **`internal/database`** — Hand-written SQL repository (`sqlx`) with schema-shaped entities in `internal/database/entity`.
- **`internal/handler` & `internal/router`** — Thin `chi` HTTP handlers serving JSON under `/api` (plus `/healthz` at the root).
- **`internal/layout`** — Custom `go/analysis` linter (`cmd/layout`) enforcing file placement, entity isolation, declaration order, and constructor naming.

### Event-Driven Ingestion Pipeline

`admin/` triggers ingestion via `POST /api/admin/competitions/{competitionID}/ingest` on `cmd/api`, which publishes an `INGESTION_REQUESTED` command to Redis Streams. `cmd/worker` runs **30 consumer groups** (25 in the ingestion pipeline plus the admin's statistics recompute, stadium photo download, broadcasts refresh, team rankings refresh and player photo download) whose stream order mirrors the schema's foreign-key hierarchy so orphan FKs cannot occur:

0. `INGESTION_REQUESTED` → `Backfill` (countries, confederations, competition, seasons → `SEASON_SAVED`)
1. `SEASON_SAVED` → `FetchStages` (`STAGES_FETCHED`)
2. `STAGES_FETCHED` → `FetchGroups` (`GROUPS_FETCHED`)
3. `GROUPS_FETCHED` → `FetchStadiums` (`STADIUMS_FETCHED`)
4. `STADIUMS_FETCHED` → `FetchSquads` (`SQUADS_FETCHED`)
5. `SQUADS_FETCHED` → `FetchMatches` (`MATCHES_FETCHED` + `MATCH_SAVED`)
6. `MATCHES_FETCHED` → `FetchSeasonSummary`, `FetchStandings`, `FetchTopScorers`, `FetchTopAttempts`, `FetchTopCards`, `FetchTopSavers`, `FetchSeasonAwards`, `FetchPlayerPhotos`, `FetchCoaches` (in parallel; `FetchPlayerPhotos` publishes `PLAYER_PHOTO_SAVED` for each player picture)
6b. `PLAYER_PHOTO_SAVED` → `FetchPlayerPhoto` (downloads the photo to `PLAYER_IMAGES_DIR`, skipping the ones already stored with the same GUID)
7. `MATCH_SAVED` → `FetchMatchDetails`, `FetchMatchTimeline` (in parallel)
8. `SEASON_STATS_RECOMPUTE_REQUESTED` (published by the admin API, outside the chain) → `RunSeasonStatsRecompute`
9. `STADIUM_PHOTOS_DOWNLOAD_REQUESTED` (published by the admin API, outside the chain) → `RunStadiumPhotosDownload`
10. `PLAYER_PHOTOS_DOWNLOAD_REQUESTED` (published by the admin API, outside the chain) → `RunPlayerPhotosDownload`

Set `SEASON_REFRESH_INTERVAL` (e.g. `10m`, at least `5m`; off by default) on `cmd/worker` to fetch the matches of the running editions again on that interval, entering the chain at step 5.

Handlers are wrapped in exponential-backoff retries (up to 5 attempts, 1s–30s); exhausted messages are parked in `failed_event` and acknowledged so poison messages never stall a queue.

---

## Repository Layout

| Path | Description |
|------|-------------|
| [backend/cmd/worker](backend/cmd/worker) | Runs the Watermill/Redis Streams ingestion pipeline (the ingestion consumer groups, starting from `INGESTION_REQUESTED`, plus the admin's statistics recompute, stadium photo download, team rankings refresh and player photo download) and exposes Prometheus metrics on `:2112/metrics`. |
| [backend/cmd/api](backend/cmd/api) | HTTP/JSON API serving `/api/*`, `/api/admin/*`, and `/healthz` on `:8080`. |
| [backend/cmd/layout](backend/cmd/layout) | Custom static analyzer verifying code structure and entity layout conventions. |
| [backend/internal](backend/internal) | Transport (`fifa`), persistence (`database`), pub/sub (`event`), HTTP (`handler`, `router`), `bootstrap`, `log`, `metrics`, `layout`. |
| [backend/pkg](backend/pkg) | Domain types (`football`), event contracts (`event`), and application use cases (`usecase`). |
| [backend/migrations](backend/migrations) | Hand-written SQL init scripts mounted into Postgres's `/docker-entrypoint-initdb.d/` via `compose.yml`, One-off data patches live in [backend/patches](backend/patches). |
| [backend/docs](backend/docs) | FIFA API references ([fifa-api.md](backend/docs/fifa-api.md), `swagger_v1.json`, and [fdh-api.md](backend/docs/fdh-api.md)) and the ingestion pipeline architecture (`ingestion-pipeline.md`: flows, Redis cache, per-handler diagrams). |
| [frontend](frontend) | React 19 + Vite + Tailwind v4 + shadcn/ui web explorer (UI in PT-BR). |
| [admin](admin) | Standalone React 19 + Vite + Tailwind v4 + shadcn/ui admin UI (`:5174`) to browse FIFA competitions, trigger ingestion, recompute each edition's statistics (with the history of the runs), load the curated stadiums, player names and photos from CSV files, download the stadium photos of an edition, and refresh the FIFA team ranking. |
| [observability](observability) | Pre-provisioned Grafana datasources and dashboards for the server-side stack (OTel Collector, Prometheus, Loki, Grafana behind Traefik, whose compose file and configs live only on the server). |
| [compose.yml](compose.yml) | Local Docker Compose stack (Postgres, Redis). |
| [Makefile](Makefile) | Task runner to start the full stack (`make up`), manage Docker/DB, and run tests, linters, and builds across `backend/`, `frontend/`, and `admin/`. |
| [AGENTS.md](AGENTS.md) | Architecture conventions, lint standards, and contributor guidelines. |
| [TODO.md](TODO.md) | Open backend/data engineering follow-ups and historical data findings. |

---

## Getting Started

### Prerequisites

- **Go** `1.26+`
- **Node.js** & **npm**
- **Docker** & **Docker Compose**

### Quick Start (`Makefile`)

Start the entire local stack (Docker services, PostgreSQL/Redis readiness check, `cmd/api`, `cmd/worker`, `frontend/`, and `admin/`) with a single command from the repository root:

```bash
make up        # aliases: make dev, make start
```

Other common targets (run `make help` for the full list):

```bash
make backend   # Docker + API (:8080) + worker (:2112)
make down      # Stop Docker containers
make reset     # Stop containers and wipe volumes (re-runs DB migrations on next boot)
make db-psql   # Open a psql shell in the Postgres container
```

Or run each component manually as shown below.

### 1. Start Infrastructure

```bash
docker compose up -d
```

Services started by [compose.yml](compose.yml):

| Service | Port | Notes |
|---------|------|-------|
| PostgreSQL 17 | `5432` | User `fifa`, password `fifa`, database `fifa` |
| Redis 7.4 | `6379` | Redis Streams broker for Watermill |

### 2. Ingest Data

Postgres initializes the schema and the seed rows automatically on first boot from [backend/migrations](backend/migrations) via `/docker-entrypoint-initdb.d/`. The curated data of stadiums and players is loaded apart, by sending three CSV files in the admin (step 4), before or after the ingestion.

Start the worker daemon (listens on `INGESTION_REQUESTED` and all downstream pipeline streams):

```bash
cd backend
go run ./cmd/worker
```

### 3. Run the HTTP API

```bash
cd backend
go run ./cmd/api
```

The API listens on `http://localhost:8080` (`/healthz`, `/api/*`, and `/api/admin/*`).

`/api/admin/*` requires a login (see [Admin authentication](#admin-authentication)). The API refuses to start without the `OIDC_*` and `SESSION_SECRET` variables, unless `ADMIN_AUTH_DISABLED=true`, the bypass for local development. `make api` and `make up` turn it on by default; a plain `go run ./cmd/api` needs it exported.

### 4. Run the Admin UI (Trigger Ingestion)

```bash
cd admin
npm install
npm run dev
```

Vite serves the admin interface on `http://localhost:5174` (proxying `/api` to `http://localhost:8080`). Select any FIFA competition to enqueue an `INGESTION_REQUESTED` command for `cmd/worker`; the Estatísticas tab lists every edition with where its statistics came from and queues the recompute of one or all of them (see below); the Estádios tab lists the stadiums of an edition with the state of each photo and queues the download of the missing ones, or the retry of one stadium. Its "Enviar CSV" takes [tools/stadium-metadata/stadiums.csv](tools/stadium-metadata/stadiums.csv), with the capacity, opening year, coordinates and photo of every stadium. The worker writes the photos and the API serves them from the same `STADIUM_IMAGES_DIR` (default `data/stadiums`), so both must see the same directory (a shared volume if they run as separate containers). Player photos follow the same rule with `PLAYER_IMAGES_DIR` (default `data/players`): the worker's `FetchPlayerPhoto` consumer writes them and the API serves them at `GET /api/players/{id}/photo` (`404` when there is none). In the Jogadores tab, "Enviar nomes" takes the curated names ([tools/player-metadata/players.csv](tools/player-metadata/players.csv)) and, for the players FIFA has no picture of, "Enviar fotos" takes the Wikimedia Commons photos with their credits ([tools/player-metadata/photos.csv](tools/player-metadata/photos.csv)) and queues their download to the same directory. Send the names first: a photo is only stored for a player who has them.

### 5. Run the Frontend

```bash
cd frontend
npm install
npm run dev
```

Vite serves the app locally (default `http://localhost:5173`) and proxies `/api` requests to `http://localhost:8080`.

---

## Admin authentication

`/api/admin/*` is open only to members of one Pocket ID group. The API itself runs the OIDC login (authorization code + PKCE, confidential client) and keeps the session in a signed, encrypted, `HttpOnly` cookie, so the rule holds on every path that reaches the API; the public site's nginx (`web/default.conf.template`) also answers `404` for `/api/admin/`, and the API should not be published directly (only `web` should be exposed through your reverse proxy). The public routes and `/healthz` stay open.

| Variable | Purpose |
|----------|---------|
| `OIDC_ISSUER` | Pocket ID's URL. |
| `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` | The client registered in Pocket ID. |
| `OIDC_REDIRECT_URL` | `https://<admin host>/api/admin/auth/callback`; an `https` URL makes the cookies `Secure`. |
| `OIDC_ADMIN_GROUP` | The group allowed in (the `groups` claim of the ID token). |
| `SESSION_SECRET` | At least 32 characters; derives the cookie signing and encryption keys. |
| `ADMIN_AUTH_DISABLED` | `true` skips the whole check. Local development only; off unless set. |

In Pocket ID, create an OIDC client with the callback above and, on its **Access** tab, choose "Selected user groups" with only the admin group. The sessions last 8 hours (no refresh token); writes (`POST`, `PUT`, ...) need the `X-Admin-Request` header, which `admin/` sends. The API does not contact Pocket ID at startup, only at the first login.

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/admin/auth/login` | Redirects to Pocket ID. |
| `GET` | `/api/admin/auth/callback` | Finishes the login, opens the session and redirects to `/` (`403` outside the group). |
| `POST` | `/api/admin/auth/logout` | Ends the session (`204`). |
| `GET` | `/api/admin/auth/me` | `{email, name}` of the session; `401` without one. |

Without a session, every other `/api/admin/*` route answers `401` (`403` outside the group, or on a write without the header).

---

## HTTP API Reference

All resource routes are mounted under `/api` and return JSON:

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/healthz` | Health check (`200 OK`). |
| `GET` | `/api/admin/competitions` | Lists available FIFA field-football competitions from the FIFA API annotated with local ingestion status. |
| `POST` | `/api/admin/competitions/{competitionID}/ingest` | Enqueues an `INGESTION_REQUESTED` command for `cmd/worker` (`202 Accepted`). |
| `GET` | `/api/admin/seasons/stats` | Lists every season with the source of its statistics (`fifa`, `derived` or empty) and its last recompute run. |
| `POST` | `/api/admin/seasons/{seasonID}/stats/recompute?force=` | Enqueues a `SEASON_STATS_RECOMPUTE_REQUESTED` command and records the run in `admin_job_run` (`202 Accepted`; `409` when the season already has a run queued or running). |
| `POST` | `/api/admin/seasons/stats/recompute?force=` | Does the same for every season, skipping the ones with an active run; answers `{queued, skipped}`. |
| `GET` | `/api/admin/seasons/{seasonID}/stadium-photos` | Lists the stadiums of the edition's matches with the state of their photo (`stored`, `missing`, `failed`, no source), the last attempt of each and the last download run. |
| `POST` | `/api/admin/seasons/{seasonID}/stadium-photos/download` | Enqueues a `STADIUM_PHOTOS_DOWNLOAD_REQUESTED` command for the photos the edition is missing and records the run in `admin_job_run` (`202 Accepted`; `409` while any stadium photos run is queued or running, since the photo source's rate limit is global). |
| `POST` | `/api/admin/seasons/{seasonID}/stadium-photos/{stadiumID}/download` | Does the same for one stadium, downloading its photo again even when stored (`404` if the stadium played no match in the edition, `400` without a source URL). |
| `PUT` | `/api/admin/stadiums` | Takes the CSV of `tools/stadium-metadata/stadiums.csv` (up to 10 MB), stores it in `stadium_metadata` and queues the download of the photos not stored yet, of every edition (`202 Accepted`; `400` with the line of a bad row; `409` while a stadium photos run is queued or running). |
| `PUT` | `/api/admin/players` | Takes the CSV of `tools/player-metadata/players.csv` (up to 10 MB) and stores the names in `player_metadata`, keeping the photos (`200 OK`; `400` with the line of a bad row). |
| `GET` | `/api/admin/player-photos` | How many players have a photo from FIFA, from Wikimedia Commons, pending, failed or none, and the last download run. |
| `PUT` | `/api/admin/player-photos` | Takes the CSV of `tools/player-metadata/photos.csv` (up to 10 MB), stores the sources and credits in `player_metadata` and queues the download (`202 Accepted`; `400` with the line of a bad row; `409` while a download is queued or running). |
| `POST` | `/api/admin/player-photos/download` | Enqueues a `PLAYER_PHOTOS_DOWNLOAD_REQUESTED` command for the photos still pending (`202 Accepted`; `409` while one is queued or running). |
| `GET` | `/api/admin/events` | Server-Sent Events stream: `event: changed` with `{"topic":"job"\|"photos"}` when a job run, a step or a stadium photo changes (no payload, re-read the endpoints), plus a ping every 25 s. |
| `GET` | `/api/admin/rankings` | Latest stored FIFA ranking publication and team count per gender, and the last refresh run. |
| `POST` | `/api/admin/rankings/refresh` | Enqueues a `TEAM_RANKINGS_REFRESH_REQUESTED` command that stores the approved FIFA ranking of both genders in `team_ranking` (`202 Accepted`; `409` while a refresh is queued or running). |
| `GET` | `/api/admin/failed-events` | Newest 200 events parked in `failed_event` (stream, handler, error, payload, date) and the `total`. |
| `POST` | `/api/admin/failed-events/{eventID}/republish?handler=` | Sends the event back to its stream for the handler it failed in and takes it off the list (`202 Accepted`; `404` when it is not parked). |
| `DELETE` | `/api/admin/failed-events/{eventID}?handler=` | Drops the event without running it again (`204`; `404` when it is not parked). |
| `GET` | `/api/competitions` | Lists competitions with edition, match, and goal counts (excluding shootout kicks). |
| `GET` | `/api/competitions/{competitionID}/seasons` | Lists editions of a competition (newest first) with champion and host countries. |
| `GET` | `/api/seasons/{seasonID}/overview` | Edition metadata, stored FIFA competition statistics, total attendance, and ordered stages. |
| `GET` | `/api/seasons/{seasonID}/top-scorers` | Season scoring table ordered by FIFA's official `rank`, with player and team details. |
| `GET` | `/api/seasons/{seasonID}/standings` | Group tables per stage and group. |
| `GET` | `/api/seasons/{seasonID}/bracket` | Knockout stages in playing order with their matches and shootout scores. |
| `GET` | `/api/seasons/{seasonID}/probabilities` | Win/draw/loss probability of each upcoming match with both sides decided and ranked, from the latest stored FIFA ranking (empty when none). |
| `GET` | `/api/seasons/{seasonID}/matches` | Match list in kickoff order; optional query filters: `stage_id`, `group_id`, `team_id`. |
| `GET` | `/api/seasons/{seasonID}/teams` | Participating teams in an edition with group standing summary and champion flag. |
| `GET` | `/api/seasons/{seasonID}/stadiums` | Venues used in an edition with match count, total/average attendance, and enriched metadata. |
| `GET` | `/api/matches/{matchID}` | Single match record. |
| `GET` | `/api/matches/{matchID}/details` | Both team sheets: lineups (with starter `lineup_x`/`lineup_y` when available), goals, bookings, and substitutions. |
| `GET` | `/api/matches/{matchID}/timeline` | In-game and shootout penalties (in kick order, including misses) and real assists. |
| `GET` | `/api/teams/{teamID}` | Single team record. |
| `GET` | `/api/teams/{teamID}/seasons/{seasonID}/squad` | Registered squad for a team in a given edition. |
| `GET` | `/api/teams/{teamID}/head-to-head/{opponentID}` | Historical head-to-head record between two teams (wins, draws, shootout wins, goals, clean sheets, form, biggest wins, recent matches, competition breakdown, top scorers); optional query filters: `limit` (1–50, default 10), `competition_id`. |
| `GET` | `/api/teams/{teamID}/head-to-head/{opponentID}/international` | Record and matches between two national teams in every competition, friendlies included, read from FIFA on demand and cached in Redis for 24 h; optional query filter: `limit` (latest matches only, the record always covers all). `502` when FIFA does not answer. |

---

## Frontend

The web explorer ([frontend/](frontend/)) is built with React 19, React Router, TanStack Query, Tailwind CSS v4, and shadcn/ui, with UI copy in Brazilian Portuguese (PT-BR).

### Implemented Desktop Screens

| Route | Screen |
|-------|--------|
| `/` | **01 Início** — Competition overview and aggregate totals |
| `/competitions/:competitionId` | **02 Competição › Edições** — All editions with champions and hosts |
| `/seasons/:seasonId` | **03 Edição › Visão geral** — Edition stats, champion path, stages, and top scorers preview |
| `/seasons/:seasonId/matches` | **04 Edição › Jogos** — Full schedule and results grouped by local match day |
| `/seasons/:seasonId/groups` | **05 Edição › Grupos** — Group stage standings |
| `/seasons/:seasonId/knockout` | **06 Edição › Mata-mata** — Knockout bracket with extra-time and shootout scores |
| `/matches/:matchId` | **07 Jogo (súmula)** — Pitch lineup (with line fallback), goals, assists, cards, subs, and shootout sequence |
| `/seasons/:seasonId/teams/:teamId` | **08 Time na edição** — Squad list and tournament campaign |
| `/seasons/:seasonId/teams` | **09 Edição › Times** — Participating national teams grid |
| `/seasons/:seasonId/stadiums` | **10 Edição › Estádios** — Venues with match counts, attendance, occupancy, capacity, opening year, coordinates, and photos |
| `/seasons/:seasonId/top-scorers` | **11 Edição › Artilharia** — Podium and full scoring table |

UI design specs are maintained in Paper.

---

## Database & Migrations

Schema management uses hand-written SQL init scripts in [backend/migrations/](backend/migrations/) mounted read-only into Postgres's `/docker-entrypoint-initdb.d/` via [compose.yml](compose.yml) (deliberately avoiding ORM `AutoMigrate`; see [AGENTS.md](AGENTS.md)):

- **`01_schema.sql`** — Core relational schema (explicit FIFA numeric primary keys, foreign keys, indexes, admin change triggers), plus the seed rows the application expects (the `show-upcoming-seasons` flag and `BRA` as the first broadcast country).
- **`02_stadium_metadata.sql`** — Schema of the capacity, opening year, latitude/longitude and photo of the stadiums, with the photo's credit, joined via `LEFT JOIN` on reads. It starts empty: the admin fills it from [tools/stadium-metadata](tools/stadium-metadata), which has all 214 World Cup stadiums (1930–2026).
- **`03_player_metadata.sql`** — Schema of the curated player names and of the photos from Wikimedia Commons, joined via `LEFT JOIN` on reads, so `player` keeps FIFA's names. It starts empty: the admin fills it from [tools/player-metadata](tools/player-metadata), whose names come from the [Fjelstul World Cup Database](https://www.github.com/jfjelstul/worldcup) (© 2023 Joshua C. Fjelstul, Ph.D., [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/legalcode)) and Wikipedia (same license), and until then the API answers FIFA's names.
- **`backend/patches/team_heir.sql`** — Patch for a database created before `team_heir` existed: the table and its rows. Run it before deploying the API that reads it.
- **`backend/patches/match_substitution_review.sql`** — Patch (in [backend/patches](backend/patches), not mounted in `initdb.d`) for a database created before `match_substitution_review` existed. Substitutions FIFA sends without a player (the 8 old-World-Cup ones, where `IdPlayerOn` is blank) wait in that table for the admin's "Revisão" tab; the 8 known cases are listed in [backend/docs/historical-missing-substitutions.md](backend/docs/historical-missing-substitutions.md).
- **`backend/patches/failed_event_handler.sql`** — Patch for a database created before `failed_event` had the `handler` and `metadata` columns. Run it before deploying the worker that writes them: without the columns it cannot park an event, which is then redelivered until it can.

### Stats Provenance (`source`)

`season_stats` and `season_top_scorer` carry a `source` column (`fifa` | `derived`). FIFA's endpoints send zeros (`/competitionstatistics`) and nulls (`GoalsScoredOnPenalty`) for a running edition such as 2026, so the admin's Estatísticas tab (Recalcular / Forçar) recomputes them from `match`, `match_goal`, `match_assist`, `match_booking`, `match_player` and `match_substitution` and stores them as `derived`. By default it only fills what FIFA left empty; Forçar (`force=true`) recomputes everything derivable (it reproduces FIFA's Qatar 2022 numbers exactly). The ingestion upserts never let a zero from FIFA overwrite a `derived` row; real FIFA data (`matches_played > 0`) takes it back. Attempts, minutes and goalkeeper saves cannot be derived. Rules and flow: [AGENTS.md](AGENTS.md) and [ingestion-pipeline.md](backend/docs/ingestion-pipeline.md#5-statistics-recompute-admin).

---

## CI/CD

GitHub Actions (`.github/workflows/`) test, build and deploy the project; images live on `ghcr.io`.

| Workflow | Runs on | What it does |
|----------|---------|--------------|
| `ci.yml` | pull requests, pushes to any branch but `main` | `golangci-lint`, `cmd/layout`, `go test ./...` against a Postgres service, and `lint` + `build` of `frontend/` and `admin/`. |
| `cd.yml` | pushes to `main`, tags `v*` | Runs CI, then builds and pushes `ghcr.io/<owner>/almanaque-{backend,frontend}` (`backend` holds the `api` and `worker` binaries, the compose picks one with `command`; `frontend` is one nginx serving the public site and the admin by host, see `web/`) (tags `latest` on `main`, `sha-<short>`, and `X.Y.Z` / `X.Y` on a `v*` tag). On `main` it then deploys to the VPS over SSH. |

**Deploy.** `VPS_PATH` is a server-local directory holding the production `compose.yml` and `.env` (kept only on the VPS, outside this repository — no git clone is required).
The `deploy` job logs in to ghcr.io when `GHCR_TOKEN` is set, and runs
`docker compose --env-file .env pull && docker compose --env-file .env up -d --remove-orphans` with `IMAGE_TAG=sha-<short>`, so each deploy is pinned to the commit.
Roll back by running the same compose by hand with an older `IMAGE_TAG`.

Repository secrets (Settings → Secrets and variables → Actions, scoped to the `production` environment):
`VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY` (private key of a user that can run Docker), `VPS_PATH` (directory containing `compose.yml` and `.env`), and optionally `VPS_PORT`.
If the packages stay private, also `GHCR_USER` and `GHCR_TOKEN` (a PAT with `read:packages`); public packages need neither.

**Production stack.** The production `compose.yml` and `.env` live only on the server and run `redis`, `api`, `worker`, and `web` (nginx serving both the public site and admin SPAs), connecting to Postgres and the reverse proxy configured on the host. The schema is not created by the stack: apply `backend/migrations/*.sql` to the database by hand (and later changes with `psql`, see AGENTS.md). The production stack never sets `ADMIN_AUTH_DISABLED`.

## Observability

Telemetry is **opt-in** and runs on a server, not locally. The apps export logs (`slog`), traces and metrics (the worker's Prometheus registry, bridged) over **OTLP/HTTP** with basic auth to an OpenTelemetry Collector, which routes metrics to **Prometheus**, logs to **Loki** and traces to **Tempo**; **Grafana** reads from all three. Without credentials nothing is exported and the apps only log to stdout.

- Enable it by setting `OTEL_EXPORTER_OTLP_ENDPOINT` plus `OTEL_USER`/`OTEL_PASSWORD` (or `OTEL_EXPORTER_OTLP_HEADERS`); see [.env.example](.env.example). Code: `backend/internal/telemetry`.
- The server stack (OTel Collector, Prometheus, Loki, Grafana) and its configs live only on the server, not in this repo. Only `observability/grafana` (provisioning) is versioned here.
- Traces: one trace per API request or admin ingestion, from `otelhttp` in `internal/router` through the Redis Streams hop (the `Publisher` injects the W3C `traceparent` into `message.Metadata`, `event.TraceMiddleware` continues it in the worker) down to SQL (`otelsql`), Redis (`redisotel`) and the FIFA/fdh-api/photo calls (`otelhttp` transport). Logs written with a context (`InfoContext`, ...) carry `trace_id`/`span_id`, and Grafana jumps from a log line to its trace. `OTEL_TRACES_SAMPLER_ARG` sets the fraction kept. The Collector needs a `traces` pipeline to Tempo (server side, not in this repo).
- Metrics come from `cmd/worker`: Watermill router metrics, Redis stream/consumer-group lag (`internal/metrics/stream_collector.go`) and parked-event counts (`internal/metrics/parked_events.go`). `:2112/metrics` is still exposed for local debugging.
- Grafana auto-provisions the Prometheus and Loki datasources alongside 10 dashboards in [observability/grafana/provisioning/dashboards/json/](observability/grafana/provisioning/dashboards/json/):
  - `almanaque.json` (pipeline overview)
  - 9 per-stream queue dashboards, one for each stream (`INGESTION_REQUESTED`, `SEASON_SAVED`, `STAGES_FETCHED`, `GROUPS_FETCHED`, `STADIUMS_FETCHED`, `SQUADS_FETCHED`, `MATCHES_FETCHED`, `MATCH_SAVED`, `SEASON_STATS_RECOMPUTE_REQUESTED`)

---

## Development, Testing & Linting

From the repository root, the [Makefile](Makefile) wraps the common workflows across `backend/`, `frontend/`, and `admin/`:

```bash
make test      # Backend unit tests (no Postgres required)
make test-all  # Starts Postgres and runs full backend suite (including integration tests)
make lint      # golangci-lint + cmd/layout + oxlint (frontend & admin)
make build     # Build backend, frontend, and admin
```

### Backend (`backend/`)

```bash
cd backend

# Unit tests only (no Postgres required)
go test -short ./...

# Full test suite including Postgres integration tests (requires `docker compose up -d postgres`;
# automatically creates, migrates, and truncates a dedicated `fifa_test` database)
go test ./...

# Linters (source of truth for formatting, declaration grouping, and style)
golangci-lint run ./...
go run ./cmd/layout ./...
```

### Frontend (`frontend/`)

```bash
cd frontend
npm run lint    # oxlint
npm run build   # tsc -b && vite build
```

---

## Data Sources & Attribution

This dataset combines official public match data with curated open datasets to fill historical gaps and fields omitted by FIFA's API:

| Source | URL | What It Provides |
|--------|-----|------------------|
| **FIFA Public API (v3)** | `https://api.fifa.com/api/v3` | Primary source for competitions, all 23 World Cup seasons (1930–2026), stages, groups, stadiums, cities, countries, confederations, teams, squads, referees, match calendars, match details (`/live/football/{id}`), match timelines (`/timelines/{id}` for missed/converted penalties and real assists), season brackets, competition statistics, standings, and top scorers. Live-verified route notes and payload quirks are documented in [backend/docs/fifa-api.md](backend/docs/fifa-api.md); reference spec saved at [backend/docs/swagger_v1.json](backend/docs/swagger_v1.json), downloaded as served from `https://api.fifa.com/ApiFdcpSwagger/docs/v1` (Swagger UI: `https://api.fifa.com/ApiFdcpSwagger/ui/index`) on 2026-12-13; 274 paths, 433 definitions. |
| **FIFA FDH API (v1)** | `https://fdh-api.fifa.com/v1` | Undocumented advanced-statistics and power-ranking API used for per-match and per-season team/player metrics (xG, distances, linebreaks, phases of play, pitch control, power rankings), keyed by `IdIFES` on match routes. Documented in [backend/docs/fdh-api.md](backend/docs/fdh-api.md). |
| **openfootball/worldcup** | https://github.com/openfootball/worldcup | Tournament capacities, geographic coordinates, and Wikipedia/Wikidata cross-references for 2014–2026 World Cup stadiums (`stadiums.csv`), plus venue lists for 1930–2010. |
| **Wikidata, Wikipedia & Wikimedia Commons** | https://www.wikidata.org · https://en.wikipedia.org · https://commons.wikimedia.org | Historical 1930–2010 stadium capacities (`P1083`) and coordinates (`P625`), Arena Pantanal coordinates (2014), stadium opening years (`P1619` / `P571`), and venue photos (`P18` / Wikipedia thumbnails). Player photos too (`P18`). Every photo is under its own free licence and credited next to it, on the player's or the stadium's page. |
| **Fjelstul World Cup Database** | https://github.com/jfjelstul/worldcup | Cross-reference used to recover the 8 missing incoming substitute players in 1970–1990 matches ([historical-missing-substitutions.md](backend/docs/historical-missing-substitutions.md)). |
| **FlagCDN** | https://flagcdn.com | Country and national-team flag imagery rendered in the frontend. |
| **FIFA flags** | https://api.fifa.com/api/v3/picture | Fallback for the codes FlagCDN has no flag for, the extinct countries (URS, YUG, TCH, GDR) among them ([backend/docs/fifa-api.md](backend/docs/fifa-api.md)). |
| **OpenStreetMap** | https://www.openstreetmap.org | External map links generated from stadium latitude/longitude coordinates in the frontend. |
| **Paper** | https://app.paper.design/file/01M965HFZ2TM22BZ045BSD2G8E | UI design tokens and desktop/mobile screen specifications. |

> **Note on FIFA API quirks handled by this project:**
> - Penalty shootout kicks are returned inside `Goals` with `Period = PenaltyShootout` and are filtered out of regular scores, match timelines, and top-scorer totals.
> - `IdAssistPlayer` on `/live/football` goals holds the *conceding goalkeeper* in 2022 and `null` in 2026; real assists and missed penalties are ingested separately from `/timelines/{idMatch}`.
> - Stadium `Capacity`, `Built`, `Latitude`, and `Longitude` are returned as `null` across World Cup seasons, which is why stadium attributes are enriched from `openfootball/worldcup` and Wikidata.
