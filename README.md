<p align="center">
  <img src="frontend/public/icon-512.png" alt="" width="128">
</p>

<h1 align="center">Almanaque</h1>

<p align="center">
  <b>Every match, every goal, since 1930.</b><br>
  An open explorer for the history of the men's and women's FIFA World Cups,<br>
  with the pipeline that builds its dataset from FIFA's public APIs.
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white">
  <img alt="React" src="https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black">
  <img alt="Tailwind CSS" src="https://img.shields.io/badge/Tailwind_CSS-4-06B6D4?logo=tailwindcss&logoColor=white">
  <img alt="PostgreSQL" src="https://img.shields.io/badge/PostgreSQL-17-4169E1?logo=postgresql&logoColor=white">
  <img alt="Redis" src="https://img.shields.io/badge/Redis-7.4-DC382D?logo=redis&logoColor=white">
</p>

<p align="center">
  <a href="#screens">Screens</a> ·
  <a href="#features">Features</a> ·
  <a href="#getting-started">Getting started</a> ·
  <a href="#architecture">Architecture</a> ·
  <a href="#documentation">Documentation</a> ·
  <a href="#data-sources--attribution">Data sources</a>
</p>

Almanaque ("almanac" in Portuguese) covers the 23 editions of the men's World Cup (1930–2026) and the women's World Cup from 1991 on, with Brazil 2027 next. The interface is in Brazilian Portuguese; the code and the docs are in English.

> Almanaque is an independent project. It is not affiliated with, endorsed by or sponsored by FIFA.

## Screens

![Home page, with the men's and the women's World Cups](.github/assets/screens/home.png)

| Match report | Knockout bracket |
|---|---|
| ![Report of the Qatar 2022 final](.github/assets/screens/match.png) | ![Knockout bracket of Qatar 2022, in the dark theme](.github/assets/screens/knockout.png) |
| **Head-to-head** | **Edition overview** |
| ![Brazil against Argentina in World Cups](.github/assets/screens/head-to-head.png) | ![Overview of the 2023 Women's World Cup](.github/assets/screens/edition.png) |
| **Team history** | **Player profile** |
| ![Brazil's campaigns, edition by edition](.github/assets/screens/team.png) | ![Marta's profile](.github/assets/screens/player.png) |

<sub>Photo of Marta: [Hameltion](https://commons.wikimedia.org/wiki/File:NC_Courage_vs_Orlando_Pride_%28Jun_2024%29_073_%28cropped%29.jpg), [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0).</sub>

## Features

- **Editions**: overview, schedule, group tables, knockout bracket, teams, stadiums and player rankings.
- **Match reports**: lineups on the pitch, goals, assists, cards, substitutions and shootouts kick by kick, plus advanced statistics where FIFA publishes them.
- **Teams and players**: campaigns edition by edition, awards, squads and photos with their credits.
- **Head-to-head**: the full record between two national teams, in World Cups or in every competition.
- **Admin app**: starts and follows ingestions, recomputes statistics, reviews gaps in FIFA's data and replays failed events.
- **Light and dark themes**, on desktop and mobile.

## Getting started

You need [Go](https://go.dev) 1.26+, [Node.js](https://nodejs.org) 26 with npm (the version CI uses), and Docker with Docker Compose.

```bash
git clone https://github.com/alancesar/almanaque.git
cd almanaque
ADMIN_AUTH_DISABLED=true make up
```

`make up` starts PostgreSQL, Redis, the API, the worker and both web apps. `ADMIN_AUTH_DISABLED=true` skips the admin login and is for local use only.

| Service | URL |
|---|---|
| Web explorer | http://localhost:5173 |
| Admin | http://localhost:5174 |
| API | http://localhost:8080 |
| Worker metrics | http://localhost:2112/metrics |

The database starts empty. To fill it, open the admin:

1. In **Competições**, click **Ingerir** on "FIFA World Cup™" or "FIFA Women's World Cup™". The advanced statistics take the longest, because the worker spaces out those requests; the pages fill in as the data arrives.
2. In **Jogadores**, send [`players.csv`](tools/player-metadata/players.csv) with **Enviar nomes**, for the curated player names. After that, **Enviar fotos** takes [`photos.csv`](tools/player-metadata/photos.csv), with the Wikimedia Commons photos.
3. In **Estádios**, send [`stadiums.csv`](tools/stadium-metadata/stadiums.csv) with **Enviar CSV**, for capacities, opening years, coordinates and photos.

`make down` stops the containers, and `make help` lists every other target. The optional settings are in [`.env.example`](.env.example).

## Architecture

The admin asks for an ingestion, the API publishes the command to Redis Streams, and the worker walks the FIFA APIs in foreign-key order and writes to PostgreSQL. The explorer only reads. Failed events are retried and then parked for review, so one bad message never stalls a queue.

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

| Path | What it holds |
|---|---|
| [`backend/`](backend) | Go API (`cmd/api`), ingestion worker (`cmd/worker`) and a custom layout linter (`cmd/layout`) |
| [`frontend/`](frontend) | Public explorer: React, Vite, Tailwind CSS, shadcn/ui |
| [`admin/`](admin) | Operational admin, same stack |
| [`tools/`](tools) | Curated CSV files of players and stadiums, and the scripts that build the player ones |
| [`observability/`](observability) | Grafana datasources and dashboards |
| [`web/`](web) | Production nginx image that serves both web apps |

## Documentation

| Document | Covers |
|---|---|
| [HTTP API](backend/docs/http-api.md) | Every route, and the admin authentication |
| [Ingestion pipeline](backend/docs/ingestion-pipeline.md) | Event flow, Redis cache and per-handler diagrams |
| [Features](backend/docs/domain-features.md) | Admin jobs, statistics, photos, coaches and upcoming editions |
| [Database, deploy and observability](backend/docs/operations.md) | Schema management, CI/CD and telemetry |
| [Conventions](backend/docs/conventions.md) · [Decisions](backend/docs/decisions.md) | Code conventions and the architecture decision records |
| [FIFA API](backend/docs/fifa-api.md) · [FDH API](backend/docs/fdh-api.md) | Verified routes and quirks of the two upstream APIs |

## Development

```bash
make check      # linters, unit tests and builds of the backend and both web apps
make check-all  # the same, plus the integration tests against PostgreSQL
```

The backend linters need [golangci-lint](https://golangci-lint.run). Issues and pull requests are welcome: use [conventional commits](https://www.conventionalcommits.org), run `make check` before opening a pull request, and see [AGENTS.md](AGENTS.md) for the repository's working rules.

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

> **Note on FIFA API quirks handled by this project:**
> - Penalty shootout kicks are returned inside `Goals` with `Period = PenaltyShootout` and are filtered out of regular scores, match timelines, and top-scorer totals.
> - `IdAssistPlayer` on `/live/football` goals holds the *conceding goalkeeper* in 2022 and `null` in 2026; real assists and missed penalties are ingested separately from `/timelines/{idMatch}`.
> - Stadium `Capacity`, `Built`, `Latitude`, and `Longitude` are returned as `null` across World Cup seasons, which is why stadium attributes are enriched from `openfootball/worldcup` and Wikidata.

## License

The code is under the [MIT License](LICENSE). It does not cover third-party data and images: the curated player names derive from the [Fjelstul World Cup Database](https://github.com/jfjelstul/worldcup) (© 2023 Joshua C. Fjelstul, Ph.D.) and Wikipedia, with changes, and stay under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/legalcode); each photo keeps the license credited next to it; and the match data belongs to FIFA.
