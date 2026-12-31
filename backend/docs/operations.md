# Database, Deploy and Observability

How the schema is managed, how the project ships, and how it is monitored.

## Database & Migrations

Schema management uses hand-written SQL init scripts in [backend/migrations/](../migrations/) mounted read-only into Postgres's `/docker-entrypoint-initdb.d/` via [compose.yml](../../compose.yml) (deliberately avoiding ORM `AutoMigrate`; see [conventions.md](conventions.md)):

- **`01_schema.sql`** — Core relational schema (explicit FIFA numeric primary keys, foreign keys, indexes, admin change triggers), plus the seed rows the application expects (the `show-upcoming-seasons` flag and `BRA` as the first broadcast country).
- **`02_stadium_metadata.sql`** — Schema of the capacity, opening year, latitude/longitude and photo of the stadiums, with the photo's credit, joined via `LEFT JOIN` on reads. It starts empty: the admin fills it from [tools/stadium-metadata](../../tools/stadium-metadata), which has all 214 World Cup stadiums (1930–2026).
- **`03_player_metadata.sql`** — Schema of the curated player names and of the photos from Wikimedia Commons, joined via `LEFT JOIN` on reads, so `player` keeps FIFA's names. It starts empty: the admin fills it from [tools/player-metadata](../../tools/player-metadata), whose names come from the [Fjelstul World Cup Database](https://www.github.com/jfjelstul/worldcup) (© 2023 Joshua C. Fjelstul, Ph.D., [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/legalcode)) and Wikipedia (same license), and until then the API answers FIFA's names.
- **`backend/patches/team_heir.sql`** — Patch for a database created before `team_heir` existed: the table and its rows. Run it before deploying the API that reads it.
- **`backend/patches/match_substitution_review.sql`** — Patch (in [backend/patches](../patches), not mounted in `initdb.d`) for a database created before `match_substitution_review` existed. Substitutions FIFA sends without a player (the 8 old-World-Cup ones, where `IdPlayerOn` is blank) wait in that table for the admin's "Revisão" tab; the 8 known cases are listed in [backend/docs/historical-missing-substitutions.md](historical-missing-substitutions.md).
- **`backend/patches/failed_event_handler.sql`** — Patch for a database created before `failed_event` had the `handler` and `metadata` columns. Run it before deploying the worker that writes them: without the columns it cannot park an event, which is then redelivered until it can.

### Stats Provenance (`source`)

`season_stats` and `season_top_scorer` carry a `source` column (`fifa` | `derived`). FIFA's endpoints send zeros (`/competitionstatistics`) and nulls (`GoalsScoredOnPenalty`) for a running edition such as 2026, so the admin's Estatísticas tab (Recalcular / Forçar) recomputes them from `match`, `match_goal`, `match_assist`, `match_booking`, `match_player` and `match_substitution` and stores them as `derived`. By default it only fills what FIFA left empty; Forçar (`force=true`) recomputes everything derivable (it reproduces FIFA's Qatar 2022 numbers exactly). The ingestion upserts never let a zero from FIFA overwrite a `derived` row; real FIFA data (`matches_played > 0`) takes it back. Attempts, minutes and goalkeeper saves cannot be derived. Rules and flow: [domain-features.md](domain-features.md#season-statistics-recompute) and [ingestion-pipeline.md](ingestion-pipeline.md#5-statistics-recompute-admin).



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

**Production stack.** The production `compose.yml` and `.env` live only on the server and run `redis`, `api`, `worker`, and `web` (nginx serving both the public site and admin SPAs), connecting to Postgres and the reverse proxy configured on the host. The schema is not created by the stack: apply `backend/migrations/*.sql` to the database by hand (and later changes with `psql`, see [conventions.md](conventions.md)). The production stack never sets `ADMIN_AUTH_DISABLED`.

## Observability

Telemetry is **opt-in** and runs on a server, not locally. The apps export logs (`slog`), traces and metrics (the worker's Prometheus registry, bridged) over **OTLP/HTTP** with basic auth to an OpenTelemetry Collector, which routes metrics to **Prometheus**, logs to **Loki** and traces to **Tempo**; **Grafana** reads from all three. Without credentials nothing is exported and the apps only log to stdout.

- Enable it by setting `OTEL_EXPORTER_OTLP_ENDPOINT` plus `OTEL_USER`/`OTEL_PASSWORD` (or `OTEL_EXPORTER_OTLP_HEADERS`); see [.env.example](../../.env.example). Code: `backend/internal/telemetry`.
- The server stack (OTel Collector, Prometheus, Loki, Grafana) and its configs live only on the server, not in this repo. Only `observability/grafana` (provisioning) is versioned here.
- Traces: one trace per API request or admin ingestion, from `otelhttp` in `internal/router` through the Redis Streams hop (the `Publisher` injects the W3C `traceparent` into `message.Metadata`, `event.TraceMiddleware` continues it in the worker) down to SQL (`otelsql`), Redis (`redisotel`) and the FIFA/fdh-api/photo calls (`otelhttp` transport). Logs written with a context (`InfoContext`, ...) carry `trace_id`/`span_id`, and Grafana jumps from a log line to its trace. `OTEL_TRACES_SAMPLER_ARG` sets the fraction kept. The Collector needs a `traces` pipeline to Tempo (server side, not in this repo).
- Metrics come from `cmd/worker`: Watermill router metrics, Redis stream/consumer-group lag (`internal/metrics/stream_collector.go`) and parked-event counts (`internal/metrics/parked_events.go`). `:2112/metrics` is still exposed for local debugging.
- Grafana auto-provisions the Prometheus and Loki datasources alongside 10 dashboards in [observability/grafana/provisioning/dashboards/json/](../../observability/grafana/provisioning/dashboards/json/):
  - `almanaque.json` (pipeline overview)
  - 9 per-stream queue dashboards, one for each stream (`INGESTION_REQUESTED`, `SEASON_SAVED`, `STAGES_FETCHED`, `GROUPS_FETCHED`, `STADIUMS_FETCHED`, `SQUADS_FETCHED`, `MATCHES_FETCHED`, `MATCH_SAVED`, `SEASON_STATS_RECOMPUTE_REQUESTED`)


