# Ingestion Pipeline — Architecture, Redis Cache and Per-Handler Flows

This document describes the macro event flow of `cmd/worker` (`admin/` → `cmd/api` → Redis Streams → `cmd/worker`), covering both the ingestion pipeline (`pipelineBindings`) and standalone admin command streams (`adminBindings`), the Redis cache decorators (per-key repository and FIFA client decorators) with a **30-minute** TTL (exclusive to ingestion; `cmd/api` reads straight from PostgreSQL with no cache, except for the international head-to-head, see ADR-11 in `decisions.md`), and detailed per-handler flows for `backend/cmd/worker/main.go`.

---

## 1. Pipeline Macro Flow

`cmd/worker` registers **30 consumer groups** across **14 Redis Streams**: **25** in `pipelineBindings` (1 backfill entry, 21 season-chain steps tracked in `admin_job_step`, and 3 untracked per-match/per-photo fan-out consumers) plus **5** standalone admin command consumers in `adminBindings` (tracked in `admin_job_run` outside the ingestion chain).

The order of the ingestion streams mirrors the foreign-key graph of `backend/migrations/01_schema.sql`, which guarantees that parent entities always exist before their children. Every `cmd/worker` handler runs under the router middleware stack in order (outermost to innermost): `TargetMiddleware` (skips an event republished for another handler, see §1.6), `TraceMiddleware` (propagates W3C trace context across attempts), `FailedEventMiddleware` (parks the event in `failed_event` once retries are exhausted and notifies the step tracker), `Retry` (5 attempts with exponential backoff from 1s to 30s), and `StepTracker` (records `admin_job_step` progress for the 21 tracked steps). Ingestion handlers targeting the FIFA Public API v3 read/write through the 30-minute fail-open Redis decorators (per-key repository and FIFA client decorators for cached operations, or `*database.Postgres` and `*fifa.Client` directly for uncached ones; detailed in §2).

### 1.1 Ingestion Pipeline Spine

```mermaid
flowchart TD
    S0(("INGESTION_REQUESTED")) --> H0["backfill_on_ingestion_requested"]
    H0 -->|"1 per season"| S1(("SEASON_SAVED"))

    subgraph SeqChain["Season Chain (5 tracked steps)"]
        H1["fetch_stages_on_season_saved"]
        H2["fetch_groups_on_stages_fetched"]
        H3["fetch_stadiums_on_groups_fetched"]
        H4["fetch_squads_on_stadiums_fetched"]
        H5["fetch_matches_on_squads_fetched"]

        H1 --> S2(("STAGES_FETCHED"))
        S2 --> H2
        H2 --> S3(("GROUPS_FETCHED"))
        S3 --> H3
        H3 --> S4(("STADIUMS_FETCHED"))
        S4 --> H4
        H4 --> S5(("SQUADS_FETCHED"))
        S5 --> H5
    end

    S1 --> H1

    H5 -->|"1 per season"| S6(("MATCHES_FETCHED"))
    S6 --> FANOUT["16 parallel consumers (see §1.2)"]

    H5 -->|"1 per match"| S7(("MATCH_SAVED"))
    subgraph MatchFanout["Per-match fan-out (untracked)"]
        H23["fetch_match_details_on_match_saved"]
        H24["fetch_match_timeline_on_match_saved"]
        H23 ~~~ H24
    end
    S7 --> H23
    S7 --> H24
```

### 1.2 `MATCHES_FETCHED` Fan-out (16 Tracked Steps + Player Photo Download)

```mermaid
flowchart LR
    S6(("MATCHES_FETCHED"))

    subgraph Tracked["Tracked steps (16)"]
        H6["fetch_season_summary_on_matches_fetched"]
        H7["fetch_standings_on_matches_fetched"]
        H8["fetch_third_place_on_matches_fetched"]
        H9["fetch_top_scorers_on_matches_fetched"]
        H10["fetch_top_attempts_on_matches_fetched"]
        H11["fetch_top_cards_on_matches_fetched"]
        H12["fetch_top_savers_on_matches_fetched"]
        H13["fetch_season_awards_on_matches_fetched"]
        H14["fetch_qualified_teams_on_matches_fetched"]
        H15["fetch_broadcasts_on_matches_fetched"]
        H16["fetch_season_statistics_on_matches_fetched"]
        H17["fetch_match_team_statistics_on_matches_fetched"]
        H18["fetch_match_player_statistics_on_matches_fetched"]
        H19["fetch_match_power_ranking_on_matches_fetched"]
        H21["fetch_coaches_on_matches_fetched"]
        H20["fetch_player_photos_on_matches_fetched"]
    end

    S6 --> H6
    S6 --> H7
    S6 --> H8
    S6 --> H9
    S6 --> H10
    S6 --> H11
    S6 --> H12
    S6 --> H13
    S6 --> H14
    S6 --> H15
    S6 --> H16
    S6 --> H17
    S6 --> H18
    S6 --> H19
    S6 --> H21
    S6 --> H20

    H20 -->|"1 per picture"| S8(("PLAYER_PHOTO_SAVED"))
    S8 --> H22["download_player_photo_on_player_photo_saved (untracked)"]
```

### 1.3 Standalone Admin Commands (`adminBindings`)

These 5 consumer groups run outside the ingestion chain and report on `admin_job_run` (not `admin_job_step`).

```mermaid
flowchart LR
    A1(("SEASON_STATS_RECOMPUTE_REQUESTED")) --> C1["recompute_season_stats_on_requested"]
    A2(("STADIUM_PHOTOS_DOWNLOAD_REQUESTED")) --> C2["download_stadium_photos_on_requested"]
    A3(("BROADCASTS_REFRESH_REQUESTED")) --> C3["refresh_broadcasts_on_requested"]
    A4(("TEAM_RANKINGS_REFRESH_REQUESTED")) --> C4["refresh_team_rankings_on_requested"]
    A5(("PLAYER_PHOTOS_DOWNLOAD_REQUESTED")) --> C5["download_player_photos_on_requested"]
```

### 1.4 Consumer Binding Inventory (30 Consumer Groups)

| # | Binding | Stream | Handler Name | Consumer Group | Usecase | Emits | `admin_job_step` |
|---|---|---|---|---|---|---|---|
| 1 | `pipelineBindings` | `INGESTION_REQUESTED` | `backfill_on_ingestion_requested` | `fifa-dataset-backfill` | `RunIngestion` / `Backfill` | `SEASON_SAVED` (1/season) | No (seeds steps; `admin_job_run`) |
| 2 | `pipelineBindings` | `SEASON_SAVED` | `fetch_stages_on_season_saved` | `fifa-dataset-stages` | `FetchStages` | `STAGES_FETCHED` | Yes |
| 3 | `pipelineBindings` | `STAGES_FETCHED` | `fetch_groups_on_stages_fetched` | `fifa-dataset-groups` | `FetchGroups` | `GROUPS_FETCHED` | Yes |
| 4 | `pipelineBindings` | `GROUPS_FETCHED` | `fetch_stadiums_on_groups_fetched` | `fifa-dataset-stadiums` | `FetchStadiums` | `STADIUMS_FETCHED` | Yes |
| 5 | `pipelineBindings` | `STADIUMS_FETCHED` | `fetch_squads_on_stadiums_fetched` | `fifa-dataset-squads` | `FetchSquads` | `SQUADS_FETCHED` | Yes |
| 6 | `pipelineBindings` | `SQUADS_FETCHED` | `fetch_matches_on_squads_fetched` | `fifa-dataset-matches` | `FetchMatches` | `MATCH_SAVED` (1/match), `MATCHES_FETCHED` (1/season) | Yes |
| 7 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_season_summary_on_matches_fetched` | `fifa-dataset-season-summary` | `FetchSeasonSummary` | — | Yes |
| 8 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_standings_on_matches_fetched` | `fifa-dataset-standings` | `FetchStandings` | — | Yes |
| 9 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_third_place_on_matches_fetched` | `fifa-dataset-third-place` | `FetchThirdPlaceStandings` | — | Yes |
| 10 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_top_scorers_on_matches_fetched` | `fifa-dataset-top-scorers` | `FetchTopScorers` | — | Yes |
| 11 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_top_attempts_on_matches_fetched` | `fifa-dataset-top-attempts` | `FetchTopAttempts` | — | Yes |
| 12 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_top_cards_on_matches_fetched` | `fifa-dataset-top-cards` | `FetchTopCards` | — | Yes |
| 13 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_top_savers_on_matches_fetched` | `fifa-dataset-top-savers` | `FetchTopSavers` | — | Yes |
| 14 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_season_awards_on_matches_fetched` | `fifa-dataset-season-awards` | `FetchSeasonAwards` | — | Yes |
| 15 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_qualified_teams_on_matches_fetched` | `fifa-dataset-qualified-teams` | `FetchQualifiedTeams` | — | Yes |
| 16 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_broadcasts_on_matches_fetched` | `fifa-dataset-broadcasts` | `FetchBroadcasts` | — | Yes |
| 17 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_season_statistics_on_matches_fetched` | `fifa-dataset-season-statistics` | `FetchSeasonStatistics` | — | Yes |
| 18 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_match_team_statistics_on_matches_fetched` | `fifa-dataset-match-team-statistics` | `FetchMatchTeamStatistics` | — | Yes |
| 19 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_match_player_statistics_on_matches_fetched` | `fifa-dataset-match-player-statistics` | `FetchMatchPlayerStatistics` | — | Yes |
| 20 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_match_power_ranking_on_matches_fetched` | `fifa-dataset-match-power-ranking` | `FetchMatchPowerRanking` | — | Yes |
| 21 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_player_photos_on_matches_fetched` | `fifa-dataset-player-photos` | `FetchPlayerPhotos` | `PLAYER_PHOTO_SAVED` (1/picture) | Yes |
| 22 | `pipelineBindings` | `MATCHES_FETCHED` | `fetch_coaches_on_matches_fetched` | `fifa-dataset-coaches` | `FetchCoaches` | — | Yes |
| 23 | `pipelineBindings` | `PLAYER_PHOTO_SAVED` | `download_player_photo_on_player_photo_saved` | `fifa-dataset-player-photo-download` | `FetchPlayerPhoto` | — | No |
| 24 | `pipelineBindings` | `MATCH_SAVED` | `fetch_match_details_on_match_saved` | `fifa-dataset-match-details` | `FetchMatchDetails` | — | No |
| 25 | `pipelineBindings` | `MATCH_SAVED` | `fetch_match_timeline_on_match_saved` | `fifa-dataset-match-timeline` | `FetchMatchTimeline` | — | No |
| 26 | `adminBindings` | `SEASON_STATS_RECOMPUTE_REQUESTED` | `recompute_season_stats_on_requested` | `fifa-dataset-season-stats-recompute` | `RunSeasonStatsRecompute` | — | No (`admin_job_run`) |
| 27 | `adminBindings` | `STADIUM_PHOTOS_DOWNLOAD_REQUESTED` | `download_stadium_photos_on_requested` | `fifa-dataset-stadium-photos` | `RunStadiumPhotosDownload` | — | No (`admin_job_run`) |
| 28 | `adminBindings` | `BROADCASTS_REFRESH_REQUESTED` | `refresh_broadcasts_on_requested` | `fifa-dataset-broadcasts-refresh` | `RunBroadcastsRefresh` | — | No (`admin_job_run`) |
| 29 | `adminBindings` | `TEAM_RANKINGS_REFRESH_REQUESTED` | `refresh_team_rankings_on_requested` | `fifa-dataset-team-rankings` | `RunTeamRankingsRefresh` | — | No (`admin_job_run`) |
| 30 | `adminBindings` | `PLAYER_PHOTOS_DOWNLOAD_REQUESTED` | `download_player_photos_on_requested` | `fifa-dataset-player-photos-commons` | `RunPlayerPhotosDownload` | — | No (`admin_job_run`) |

### 1.5 Scheduled Refresh of Running Editions

With `SEASON_REFRESH_INTERVAL` set (e.g. `10m`; off when empty or `0`), `cmd/worker` runs `season.RefreshRunning` on that interval, the first time one interval after it starts. It republishes `SQUADS_FETCHED` for every stored season with `start_date <= now <= end_date + 1 day`, which fetches the matches again and runs everything that follows them (§1.2 and the per-match fan-out).

- **Not a run**: the events carry no `run_id`, so the admin shows no ingestion for them. An event that exhausts its retries still lands in `failed_event`.
- **Not refreshed**: stages, groups, stadiums and squads, which come before the matches in the chain, and match details already stored.
- **Freshness**: what goes through the FIFA client cache (the season statistics, the timelines) is at most 30 minutes old, whatever the interval.
- **Minimum of `5m`**: a match without a power ranking is asked for again on every refresh, `FDH_REQUEST_DELAY` apart, so a shorter interval could queue refreshes faster than they are handled. The worker does not start with a shorter one.
- **Several workers**: each runs its own timer, so set the variable on one of them. A duplicate refresh is harmless, only wasteful.

### 1.6 Failed Events (`failed_event`)

- **What is parked**: one row per event and handler (`event_id`, `handler`), with the payload, the last error and the message metadata (`run_id`, `season_id`, trace). The consumers of a stream share the event, and each can fail on its own.
- **Republish** (`RepublishFailedEvent`): publishes a new message on the original stream with the same payload and metadata, plus a `handler` key. Every consumer group receives it and `TargetMiddleware` acks it in all but the one that failed. With its `run_id` back, the step tracker updates the ingestion run. The row is deleted in the same transaction, only after publishing succeeds; failing again parks a new row.
- **Without a handler** (rows parked before the column existed): the event runs in every consumer of its stream and reports on no run.
- **Renaming a handler**: a row parked under the old name matches no consumer, so republishing it does nothing. Republish or discard such rows before the rename.
- **Discard** (`DiscardFailedEvent`): deletes the row; nothing runs.

---

## 2. Redis Key Map (`internal/cache`, TTL = `30m`)

Every key uses the `ingest:` prefix and **fail-open** degradation (Redis failures silently fall back to PostgreSQL or the FIFA API).

| Decorator | Method(s) | Redis key | Strategy |
|---|---|---|---|
| `CachedCompetitionRepository` | `GetCompetitionByID` / `SaveCompetition` | `ingest:competition:{id}` | Read-through + write-through |
| `CachedCityRepository` | `GetCityByID` / `SaveCity` | `ingest:city:{id}` | Read-through + write-through |
| `CachedTeamRepository` | `GetTeamByID` / `SaveTeam` | `ingest:team:{id}` | Read-through + write-through |
| `CachedPlayerRepository` | `GetPlayerByID` / `SavePlayer` / `SavePlayers` | `ingest:player:{id}` | `Get`: read-through; `SavePlayers`: `MGet` filters the already cached ones → batch `INSERT` of the missing ones only → pipelined `Set` |
| `CachedSeasonStagesRepository` | `ListStagesBySeasonID` / `SaveStages` | `ingest:season_stages:{seasonID}` | `SaveStages` warms the cache per season; `FetchStandings` reads straight from Redis |
| `CachedMatchDetailsRepository` | `HasMatchDetails` / `SaveMatchDetails` | `ingest:match_details:{matchID}` | Stores `"1"` for positive hits only (never caches `false`) |
| `CachedPlayerRepository` | `MissingPlayerIDs` | `ingest:player:{id}` (same keys) | `MGet` first; only the ids Redis does not know go to PostgreSQL (`SELECT player_id ... IN`). An id found in PostgreSQL is not warmed: there is no player to store under its key |
| `CachedStatsClient` | `GetStatsByCompetitionID` | `ingest:fifa:stats:{competitionID}` | Cuts ~23 calls (1 in `Backfill` + 22+ in `FetchSeasonSummary`) down to 1 |
| `CachedCountriesClient` | `GetCountries` | `ingest:fifa:countries` | Read-through on backfill re-runs |
| `CachedConfederationsClient` | `GetConfederations` | `ingest:fifa:confederations` | Read-through on backfill re-runs |
| `CachedTeamClient` | `GetTeam` | `ingest:fifa:team:{teamID}` | Auxiliary read-through for direct calls (`FetchSquads`, `FetchQualifiedTeams`, `FetchCoaches`) |
| `CachedCityClient` | `GetCity` | `ingest:fifa:city:{cityID}` | Auxiliary read-through for direct calls (`FetchStadiums`) |
| `CachedPlayerClient` | `GetPlayer` | `ingest:fifa:player:{id}` | Read-through, found players only: an unknown player (`null`) stays an error and is asked again (`EnsurePlayers`) |
| `CachedMatchTimelineClient` | `GetMatchTimeline` | `ingest:fifa:timeline:{matchID}` | Avoids re-fetching ~1,000+ timelines during the ingestion window (`FetchMatchTimeline`) |

In `cmd/worker`, each cache decorator wraps a small per-key interface: 6 repository interfaces (`CompetitionRepository`, `CityRepository`, `TeamRepository`, `PlayerRepository`, `SeasonStagesRepository`, `MatchDetailsRepository`) and 7 single-method FIFA client interfaces (`StatsClient`, `CountriesClient`, `ConfederationsClient`, `TeamClient`, `CityClient`, `PlayerClient`, `MatchTimelineClient`).

- **Repositories**: uncached usecases receive `*database.Postgres` directly; purely cached usecases (`FetchStages`, `EnsurePlayers`, `FetchMatchDetails`) receive their per-key decorator directly; mixed usecases (`Backfill`, `FetchStadiums`, `FetchSquads`, `FetchQualifiedTeams`, `FetchCoaches`, `FetchStandings`) compose thin local 2-level embedding wrappers (`uncachedRepository{ *database.Postgres }` + the relevant per-key decorators) so cached methods win selector resolution with no pass-through boilerplate.
- **FIFA clients**: uncached usecases receive `*fifa.Client` directly; purely cached usecases (`EnsurePlayers`, `FetchMatchTimeline`) receive their per-key decorator directly; mixed usecases (`Backfill`, `FetchStadiums`, `FetchSquads`, `FetchSeasonSummary`, `FetchQualifiedTeams`, `FetchCoaches`) compose thin local 2-level embedding wrappers (`uncachedClient{ *fifa.Client }` + the relevant per-key decorators) using the same embedding pattern.

---

## 3. Detailed Flow — `backfill_on_ingestion_requested` (`Backfill`)

```mermaid
sequenceDiagram
    participant P as Backfill
    participant CC as Cache Decorators / fifa.Client
    participant CR as CachedCompetitionRepository / Postgres
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    Note over P: 1. SystemSetup (CachedCountriesClient + CachedConfederationsClient)
    P->>CC: GetCountries(ctx)
    CC->>R: GET ingest:fifa:countries
    alt Cache Miss
        CC->>F: GET /countries?count=300
        CC->>R: SET ingest:fifa:countries (30m)
    end
    P->>CR: SaveCountries(countries)
    CR->>DB: TX + batch INSERT country ON CONFLICT DO NOTHING

    P->>CC: GetConfederations(ctx)
    CC->>R: GET ingest:fifa:confederations
    alt Cache Miss
        CC->>F: GET /confederations
        CC->>R: SET ingest:fifa:confederations (30m)
    end
    P->>CR: SaveConfederations(confederations)
    CR->>DB: TX + batch INSERT confederation ON CONFLICT DO NOTHING

    Note over P: 2. FetchCompetition (DB/Cache before FIFA; uncached fifa.Client)
    P->>CR: GetCompetitionByID(competitionID)
    CR->>R: GET ingest:competition:{id}
    alt Cache Miss
        CR->>DB: SELECT * FROM competition WHERE competition_id = $1
        alt Found in Postgres
            CR->>R: SET ingest:competition:{id} (30m)
        else ErrRecordNotFound
            P->>CC: GetCompetition(competitionID)
            CC->>F: GET /competitions/{id}
            P->>CR: SaveCompetition(comp)
            CR->>DB: INSERT competition ON CONFLICT DO NOTHING
            CR->>R: SET ingest:competition:{id} (30m)
        end
    end

    Note over P: 3. Competition statistics (CachedStatsClient warms cache for FetchSeasonSummary)
    P->>CC: GetStatsByCompetitionID(competitionID)
    CC->>R: GET ingest:fifa:stats:{competitionID}
    alt Cache Miss
        CC->>F: GET /competitionstatistics/competition/{id}
        CC->>R: SET ingest:fifa:stats:{competitionID} (30m)
    end

    Note over P: 4. FetchSeason (for each season; uncached fifa.Client)
    loop Each season
        P->>CC: GetSeason(seasonID)
        CC->>F: GET /seasons/{seasonID}
        P->>CR: SaveSeason(season)
        CR->>DB: INSERT season ON CONFLICT DO NOTHING
        P->>R: XADD SEASON_SAVED (full payload, includes HostTeams)
    end
```

---

## 4. Detailed Flows — `cmd/worker` Ingestion Handlers

### Handler 1: `fetch_stages_on_season_saved`
- **Stream**: `SEASON_SAVED` | **Consumer Group**: `fifa-dataset-stages` | **Usecase**: `FetchStages`

```mermaid
sequenceDiagram
    participant H as FetchStages
    participant FC as fifa.Client
    participant CR as CachedSeasonStagesRepository
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>FC: GetStagesBySeasonID(seasonID)
    FC->>F: GET /stages?idSeason={seasonID}
    H->>CR: SaveStages(stages)
    CR->>DB: TX + batch INSERT stage ON CONFLICT DO NOTHING
    CR->>R: SET ingest:season_stages:{seasonID} (30m)
    H->>R: XADD STAGES_FETCHED
```

---

### Handler 2: `fetch_groups_on_stages_fetched`
- **Stream**: `STAGES_FETCHED` | **Consumer Group**: `fifa-dataset-groups` | **Usecase**: `FetchGroups`

```mermaid
sequenceDiagram
    participant H as FetchGroups
    participant FC as fifa.Client
    participant CR as Postgres
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>FC: GetGroupsBySeasonID(seasonID)
    FC->>F: GET /competitiongroups?idSeason={seasonID}
    H->>CR: SaveGroups(groups)
    CR->>DB: TX + batch INSERT "group" ON CONFLICT DO NOTHING
    H->>R: XADD GROUPS_FETCHED
```

---

### Handler 3: `fetch_stadiums_on_groups_fetched`
- **Stream**: `GROUPS_FETCHED` | **Consumer Group**: `fifa-dataset-stadiums` | **Usecase**: `FetchStadiums`

```mermaid
sequenceDiagram
    participant H as FetchStadiums
    participant CC as CachedCityClient / fifa.Client
    participant CR as CachedCityRepository / Postgres
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>CC: GetStadiumsBySeasonID(seasonID)
    CC->>F: GET /stadiums/season/{seasonID}

    loop Each distinct cityID != 0
        H->>CR: GetCityByID(cityID)
        CR->>R: GET ingest:city:{cityID}
        alt Cache Miss
            CR->>DB: SELECT * FROM city WHERE city_id = $1
            alt Found in Postgres
                CR->>R: SET ingest:city:{cityID} (30m)
            else ErrRecordNotFound
                H->>CC: GetCity(cityID)
                CC->>R: GET ingest:fifa:city:{cityID}
                alt FIFA Cache Miss
                    CC->>F: GET /cities/id/{cityID}
                    CC->>R: SET ingest:fifa:city:{cityID} (30m)
                end
                H->>CR: SaveCity(city)
                CR->>DB: INSERT city ON CONFLICT DO NOTHING
                CR->>R: SET ingest:city:{cityID} (30m)
            end
        end
    end

    H->>CR: SaveStadiums(stadiums)
    CR->>DB: TX + batch INSERT stadium ON CONFLICT DO NOTHING
    H->>R: XADD STADIUMS_FETCHED
```

---

### Handler 4: `fetch_squads_on_stadiums_fetched`
- **Stream**: `STADIUMS_FETCHED` | **Consumer Group**: `fifa-dataset-squads` | **Usecase**: `FetchSquads`

```mermaid
sequenceDiagram
    participant H as FetchSquads
    participant CC as CachedTeamClient / fifa.Client
    participant CR as CachedTeam/PlayerRepository / Postgres
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>CC: GetSquads(competitionID, seasonID)
    CC->>F: GET /teams/squads/all/{competitionID}/{seasonID}

    loop Each distinct teamID of the season
        H->>CR: GetTeamByID(teamID)
        CR->>R: GET ingest:team:{teamID}
        alt Cache Miss
            CR->>DB: SELECT * FROM team WHERE team_id = $1
            alt Found in Postgres
                CR->>R: SET ingest:team:{teamID} (30m)
            else ErrRecordNotFound
                H->>CC: GetTeam(teamID)
                CC->>R: GET ingest:fifa:team:{teamID}
                alt FIFA Cache Miss
                    CC->>F: GET /teams/{teamID}
                    CC->>R: SET ingest:fifa:team:{teamID} (30m)
                end
                H->>CR: SaveTeam(team)
                CR->>DB: INSERT team ON CONFLICT DO NOTHING
                CR->>R: SET ingest:team:{teamID} (30m)
            end
        end
    end

    Note over H,CR: Unique players are collected in memory and filtered through Redis MGet
    H->>CR: SavePlayers(uniquePlayers)
    CR->>R: MGET ingest:player:{id1} ... ingest:player:{idN}
    alt Some players are missing from the cache
        CR->>DB: TX + batch INSERT player (missing ones only) ON CONFLICT DO NOTHING
        CR->>R: PIPELINE SET ingest:player:{id} (30m)
    end

    H->>CR: SaveSquadPlayers(allSquadPlayers)
    CR->>DB: TX + batch INSERT squad_player ON CONFLICT DO NOTHING
    H->>R: XADD SQUADS_FETCHED
```

---

### Handler 5: `fetch_matches_on_squads_fetched`
- **Stream**: `SQUADS_FETCHED` | **Consumer Group**: `fifa-dataset-matches` | **Usecase**: `FetchMatches`

```mermaid
sequenceDiagram
    participant H as FetchMatches
    participant FC as fifa.Client
    participant CR as Postgres
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>FC: GetMatchesBySeasonID(seasonID)
    FC->>F: GET /calendar/matches?idSeason={seasonID}&count=500
    H->>CR: SaveMatches(matches)
    CR->>DB: TX + batch INSERT match ON CONFLICT (match_id) DO UPDATE

    loop Each saved match
        H->>R: XADD MATCH_SAVED
    end

    H->>R: XADD MATCHES_FETCHED
```

---

### Handler 6: `fetch_season_summary_on_matches_fetched`
- **Stream**: `MATCHES_FETCHED` | **Consumer Group**: `fifa-dataset-season-summary` | **Usecase**: `FetchSeasonSummary`

```mermaid
sequenceDiagram
    participant H as FetchSeasonSummary
    participant CC as CachedStatsClient / fifa.Client
    participant CR as Postgres
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    Note over H: Uses the season.HostTeams already in the event payload (0 GET /seasons)
    H->>CR: SaveSeasonHostTeams(seasonID, season.HostTeams)
    CR->>DB: TX + batch INSERT season_host_team ON CONFLICT DO NOTHING

    H->>CC: GetSeasonChampionID(seasonID)
    CC->>F: GET /seasonbracket/season/{seasonID}
    alt championID != nil
        H->>CR: SaveSeasonChampion(seasonID, championID)
        CR->>DB: UPDATE season SET champion_team_id = $2
    end

    H->>CC: GetStatsByCompetitionID(competitionID)
    CC->>R: GET ingest:fifa:stats:{competitionID}
    alt Cache Miss (normally a HIT warmed by Backfill)
        CC->>F: GET /competitionstatistics/competition/{competitionID}
        CC->>R: SET ingest:fifa:stats:{competitionID} (30m)
    end

    H->>CR: SaveSeasonStats(seasonStats)
    CR->>DB: INSERT season_stats (source = 'fifa') ON CONFLICT (season_id) DO UPDATE<br/>WHERE season_stats.source <> 'derived' OR EXCLUDED.matches_played > 0
    Note over DB: A 'derived' row (see section 5) is only taken back by FIFA when it sends matches_played > 0. Zeros from FIFA (running edition) do not overwrite it.
```

---

### Handler 7: `fetch_standings_on_matches_fetched`
- **Stream**: `MATCHES_FETCHED` | **Consumer Group**: `fifa-dataset-standings` | **Usecase**: `FetchStandings`

```mermaid
sequenceDiagram
    participant H as FetchStandings
    participant FC as fifa.Client
    participant CR as CachedSeasonStagesRepository / Postgres
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    Note over H: Reads stages from the cache/database instead of calling GET /stages on FIFA
    H->>CR: ListStagesBySeasonID(seasonID)
    CR->>R: GET ingest:season_stages:{seasonID}
    alt Cache Miss (normally a HIT warmed by FetchStages)
        CR->>DB: SELECT * FROM stage WHERE season_id = $1 ORDER BY "order", stage_id
        CR->>R: SET ingest:season_stages:{seasonID} (30m)
    end

    loop Each stage of type GroupStage or League
        H->>FC: GetStandings(seasonID, stageID)
        FC->>F: GET /standings/season/{seasonID}/stage/{stageID}?count=500
        H->>CR: SaveStandings(standings)
        CR->>DB: TX + batch INSERT standing ON CONFLICT (stage_id, team_id) DO UPDATE
    end
```

---

### Handler 8: `fetch_top_scorers_on_matches_fetched`
- **Stream**: `MATCHES_FETCHED` | **Consumer Group**: `fifa-dataset-top-scorers` | **Usecase**: `FetchTopScorers`

```mermaid
sequenceDiagram
    participant H as FetchTopScorers
    participant FC as fifa.Client
    participant CR as Postgres
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>FC: GetTopScorers(seasonID)
    FC->>F: GET /topseasonplayerstatistics/season/{seasonID}/topscorers
    Note over H: Filters in memory, keeping only players with Goals > 0 (noise filter, like cards, attempts and saves)
    H->>CR: EnsurePlayers: MissingPlayerIDs (CachedPlayerRepository), GetPlayer (CachedPlayerClient), SavePlayers (see Missing players)
    H->>CR: SaveTopScorers(scorers)
    CR->>DB: TX + batch INSERT season_top_scorer (source = 'fifa') ON CONFLICT (season_id, player_id) DO UPDATE<br/>WHERE season_top_scorer.source <> 'derived' OR EXCLUDED.matches_played > 0
    Note over DB: Same protection rule as season_stats: a 'derived' row is not zeroed by FIFA. A null GoalsScoredOnPenalty (2026) is stored as 0 and filled in later by the recompute.
```

---

### Handlers 8e and 8f: `fdh-api` statistics (the match one is three steps)

- **Stream**: `MATCHES_FETCHED` | **Consumer Groups**: `fifa-dataset-season-statistics`, `fifa-dataset-match-team-statistics`, `fifa-dataset-match-player-statistics`, `fifa-dataset-match-power-ranking` | **Usecases**: `FetchSeasonStatistics`, `FetchMatchTeamStatistics`, `FetchMatchPlayerStatistics`, `FetchMatchPowerRanking`

They read FIFA's undocumented `fdh-api.fifa.com/v1` through `fifa.FDHClient` (not through `fifa.Client` or the cache decorators) and are tracked steps like the others. A 404 is "no data": the client returns an empty result and the step still succeeds (coverage differs by edition: the season power ranking exists only for 285023, and the 2022 final has no match power ranking). Any other status fails the attempt and is retried. Between two requests the use cases wait `FDH_REQUEST_DELAY` (default `2s`).

```mermaid
sequenceDiagram
    participant H as FetchSeasonStatistics / FetchMatchTeamStatistics / ...PlayerStatistics / ...PowerRanking
    participant D as FDHClient
    participant CR as Postgres
    participant F as fdh-api

    H->>D: GetSeasonTeamStatistics / GetSeasonPlayerStatistics / GetSeasonPowerRanking (season)
    D->>F: GET /stats/season/{seasonID}/teams.json, .../players.json, /powerranking/season/{seasonID}.json
    H->>CR: SaveSeasonStatistics
    CR->>CR: TX + batch INSERT season_team_stat, season_player_stat, season_power_ranking ON CONFLICT DO UPDATE

    Note over H: The three match steps are separate consumer groups and run at the same time — each does one resource
    H->>CR: ListMatchesMissingTeamStatistics / ...PlayerStatistics / ...PowerRanking (seasonID)
    CR-->>H: played matches with ifes_id and no row in match_team_stat / match_player_stat / match_power_ranking
    loop Each such match
        H->>D: GetMatchTeamStatistics / GetMatchPlayerStatistics / GetMatchPowerRanking (IdIFES)
        D->>F: GET /stats/match/{ifesID}/teams.json, or .../players.json, or /powerranking/match/{ifesID}.json
        H->>CR: SaveMatchTeamStatistics / SaveMatchPlayerStatistics / SaveMatchPowerRanking
        CR->>CR: single TX + batch INSERT into that table ON CONFLICT DO UPDATE
    end
```

Mapping rules (in `internal/fifa/fdh.go`): the `-1` team key is team 0 (not a team); a key that is not numeric is skipped; a repeated `(owner, name)` keeps the largest value; `Possession` is scaled from a fraction to a percentage; the third element of each triple (`isPostMatch`) is not stored. A match FIFA has no data for is skipped and asked again on the next run. The match steps are idempotent: a match that already has rows of a resource is not fetched again for it. They were one step before the split, which made three requests per match in turn (about 15 minutes for the 104 matches of the 2026 World Cup); apart they take about a third of that, at about three requests every two seconds in all. A match with no power ranking (the 2022 final) stays pending for that step and costs one request on every ingestion. Runs recorded before the split carry the old step `fetch_match_statistics_on_matches_fetched`.

---

### Handler 8g: `fetch_player_photos_on_matches_fetched`

- **Stream**: `MATCHES_FETCHED` | **Consumer Group**: `fifa-dataset-player-photos` | **Usecase**: `FetchPlayerPhotos`

Reads `GET /players/seasons/{id}?count=1000` directly through `fifa.Client` (uncached), keeps the players that have a `PlayerPicture` and stores the URL and GUID in `player.photo_url` / `player.photo_guid` with `SavePlayerPhotos`, one `UPDATE` that leaves a row whose GUID is unchanged untouched. It runs after the squads, which created the players; one not stored is skipped. It then publishes `PLAYER_PHOTO_SAVED` (envelope `event.PlayerPhoto`, payload `football.PlayerPhoto`) for **every** picture it listed, new or not: the events are at-least-once and the download consumer is the idempotent side (it skips a picture whose file is stored and whose GUID it already downloaded), so running an edition again costs one message per player and no download, and a publish that failed on an attempt is made up for on the retry. Only the men's 2022 and 2026 and the women's 2023 World Cups have pictures; for any other edition the step stores and publishes nothing and still succeeds.

```mermaid
sequenceDiagram
    participant H as FetchPlayerPhotos
    participant FC as fifa.Client
    participant CR as Postgres
    participant R as Redis
    participant F as FIFA API

    H->>FC: GetPlayerPhotos(seasonID)
    FC->>F: GET /players/seasons/{seasonID}?count=1000
    H->>CR: SavePlayerPhotos(photos)
    loop Each picture
        H->>R: XADD PLAYER_PHOTO_SAVED
    end
```

---

### Handler 8h: `fetch_coaches_on_matches_fetched`

- **Stream**: `MATCHES_FETCHED` | **Consumer Group**: `fifa-dataset-coaches` | **Usecase**: `FetchCoaches`

Reads `GET /coaches/season/{id}?count=500` through `fifa.Client` (with `CachedTeamClient` caching `GetTeam` lookups) and stores every coach, managers and assistants, in `coach` (`(season_id, team_id, coach_id)`, `role` as the `football.CoachRole` name) with an upsert, so a rerun updates what FIFA corrected. A coach's team that is not stored yet is fetched first (`ensureTeam`, as `FetchQualifiedTeams` does); the participants already are, since the squads step saved them. Every edition checked answers (13 to 181 coaches); one without a list stores nothing and the step still succeeds. Served by `GET /api/teams/{id}/seasons/{seasonID}/coaches` (manager first, then the assistants by name; `404` for a hidden season, an empty list for a team without coaches).

```mermaid
sequenceDiagram
    participant H as FetchCoaches
    participant CC as CachedTeamClient / fifa.Client
    participant CR as CachedTeamRepository / Postgres
    participant F as FIFA API

    H->>CC: GetCoaches(seasonID)
    CC->>F: GET /coaches/season/{seasonID}?count=500
    loop Each distinct team
        H->>CR: GetTeamByID (GetTeam via CachedTeamClient + SaveTeam when missing)
    end
    H->>CR: SaveCoaches(coaches)
    CR->>CR: TX + batch INSERT coach ON CONFLICT DO UPDATE
```

---

### Handler 8i: `download_player_photo_on_player_photo_saved`

- **Stream**: `PLAYER_PHOTO_SAVED` | **Consumer Group**: `fifa-dataset-player-photo-download` | **Usecase**: `FetchPlayerPhoto`

Not an ingestion step (it is not in `job.IngestionSteps()`, like match details): the run does not wait for it. One event per player, the payload is the `football.PlayerPhoto`, so the handler needs no lookup. It is the idempotent side of an at-least-once stream:

- **Skip** when the player's file exists in `PLAYER_IMAGES_DIR` **and** the GUID recorded in Redis (`player_photo:{id}`, no expiry, written by `cache.PhotoMarker`) equals the event's. The disk is the truth for "exists", Redis for "which version"; a flushed Redis, a deleted file or a new GUID downloads again.
- **Download** through `playerphoto.Store` (temp file and atomic rename), and only then record the GUID: a failure leaves no marker and the retry starts over.
- **URL check**: only `https://digitalhub.fifa.com` is fetched (no other host, no user info), because the URL travels in an event. Anything else (or an event without player or GUID) fails with `ErrInvalidInput` without a request; it is retried like any error and then parked in `failed_event`, where it is visible. Redirects are held to the same rule by `playerphoto` (`photostore.Config.RedirectHosts`): only `https` on that host and at most 3, otherwise the download fails with `ErrRedirectRefused` without requesting the target. The stadium photos set no `RedirectHosts`, because their curated Wikimedia Commons URLs redirect to `upload.wikimedia.org`.
- **Concurrency**: the Redis subscriber delivers one message at a time to a consumer group, so a worker downloads one photo at a time; the use case also caps the downloads in flight (4) in case that ever changes. Several workers multiply it.
- **Rate limit**: a 429 returns an error wrapping `apperr.ErrRateLimited` and the router's `Retry` middleware backs off (1 s doubling to 30 s, 5 attempts); after that the event is parked and a later ingestion run publishes it again.
- **Metric**: `fifa_dataset_player_photo_downloads_total{result}` with `downloaded`, `skipped` and `failed` (each failed attempt, retries included).

```mermaid
sequenceDiagram
    participant H as FetchPlayerPhoto
    participant D as Disk (PLAYER_IMAGES_DIR)
    participant R as Redis
    participant F as digitalhub.fifa.com

    H->>H: validate URL (https, digitalhub.fifa.com)
    H->>D: Exists(playerID)
    H->>R: GET player_photo:{playerID}
    alt stored and same GUID
        H-->>H: skip
    else missing, replaced or marker lost
        H->>F: GET PictureURL
        H->>D: temp file + rename {playerID}.img
        H->>R: SET player_photo:{playerID} = GUID
    end
```

---

### Handler 9: `fetch_match_details_on_match_saved`
- **Stream**: `MATCH_SAVED` | **Consumer Group**: `fifa-dataset-match-details` | **Usecase**: `FetchMatchDetails`

```mermaid
sequenceDiagram
    participant H as FetchMatchDetails
    participant FC as fifa.Client
    participant CR as CachedMatchDetailsRepository
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>CR: HasMatchDetails(matchID)
    CR->>R: GET ingest:match_details:{matchID}
    alt Cache Hit ("1")
        CR-->>H: true (0 Postgres queries, 0 GET FIFA)
    else Cache Miss
        CR->>DB: SELECT EXISTS(SELECT 1 FROM match_player WHERE match_id = $1)
        alt Exists in Postgres
            CR->>R: SET ingest:match_details:{matchID} "1" (30m)
            CR-->>H: true (0 GET FIFA)
        else Does not exist (false is not cached)
            H->>FC: GetMatchDetails(matchID)
            FC->>F: GET /live/football/{matchID}
            H->>CR: EnsurePlayers: MissingPlayerIDs (CachedPlayerRepository), GetPlayer (CachedPlayerClient), SavePlayers (see Missing players)
            H->>CR: SaveMatchDetails(details)
            CR->>DB: single TX + batch INSERT match_player, match_goal, match_booking, match_substitution (Home + Away — a substitution without a player goes to match_substitution_review)
            Note over CR,DB: Atomic rollback on error — never leaves a half-saved match
            CR->>R: SET ingest:match_details:{matchID} "1" (30m)
        end
    end
```

---

### Handler 10: `fetch_match_timeline_on_match_saved`
- **Stream**: `MATCH_SAVED` | **Consumer Group**: `fifa-dataset-match-timeline` | **Usecase**: `FetchMatchTimeline`

```mermaid
sequenceDiagram
    participant H as FetchMatchTimeline
    participant CC as CachedMatchTimelineClient
    participant CR as Postgres
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>CC: GetMatchTimeline(matchID)
    CC->>R: GET ingest:fifa:timeline:{matchID}
    alt Cache Miss
        CC->>F: GET /timelines/{matchID}
        CC->>R: SET ingest:fifa:timeline:{matchID} (30m)
    end

    H->>CR: SaveMatchTimeline(timeline)
    alt Penalties or Assists not empty
        CR->>DB: single TX + batch INSERT match_penalty and match_assist ON CONFLICT DO UPDATE
    else Both empty
        Note over CR: Short-circuit (0 Postgres queries)
    end
```

---

### Missing players (`EnsurePlayers`)

The squads endpoint is the only source of the `player` table, and a player who played a match can
be missing from it (Szerfke, `58666`, Poland 1938). Every foreign key to `player` would then fail,
so the handlers that save rows pointing at players (`FetchMatchDetails`, `FetchMatchTimeline`,
`FetchTopScorers`, `FetchTopAttempts`, `FetchTopCards`, `FetchTopSavers`, `FetchSeasonAwards`) call
`EnsurePlayers` (`pkg/usecase/player/ensure.go`, attached with `WithPlayerFallback`) right before
the save: `MissingPlayerIDs` (Redis `MGet`, then PostgreSQL for the rest), then `GET /players/{id}`
for each missing one, then `SavePlayers`. FIFA answers an unknown id with `200` and a bare `null`,
which fails the handler with `ErrRecordNotFound` naming the id: no placeholder row is created, the
event is parked in `failed_event` and the gap stays visible. The squad read
(`GetSquadByTeamAndSeasonID`) shows these players anyway: it adds the ones in `match_player` for the
team and season that `squad_player` lacks, with the shirt number and position of their latest match.

---

## 5. Statistics Recompute (admin)

Outside the ingestion chain: the admin's Estatísticas page queues a recompute per edition (or for all of them) and the worker runs the `RecomputeSeasonStats` use case (SQL in `internal/database/fact_season_aggregate.go`), recomputing `season_stats` and `season_top_scorer` from the matches already saved. It exists for running editions (2026), where `/competitionstatistics` returns zeros and `/topscorers` returns `GoalsScoredOnPenalty: null`.

Both tables have a `source` column (`fifa` | `derived`) that tells where each row came from. Every run is recorded in `admin_job_run` (`job_type = 'season_stats'`; `queued` → `running` → `succeeded` | `failed`, with the result JSON or the error), and a partial unique index keeps a single queued/running run per season.

```mermaid
sequenceDiagram
    participant A as admin/
    participant API as cmd/api
    participant R as Redis Streams
    participant W as cmd/worker
    participant UC as RecomputeSeasonStats
    participant DB as PostgreSQL

    A->>API: POST /api/admin/seasons/{id}/stats/recompute?force=
    API->>DB: INSERT admin_job_run (status = 'queued')
    alt a run is already queued/running
        API-->>A: 409 Conflict
    end
    API->>R: SEASON_STATS_RECOMPUTE_REQUESTED {run_id, season_id, force}
    API-->>A: 202 Accepted (run)
    R->>W: recompute_season_stats_on_requested
    W->>DB: UPDATE admin_job_run SET status = 'running'
    W->>UC: seasonID, force
    Note over UC,DB: A single transaction per edition
    UC->>DB: SELECT aggregates from match, match_goal, match_assist,<br/>match_booking, match_player, match_substitution
    UC->>DB: INSERT season_stats (source = 'derived') ON CONFLICT DO UPDATE<br/>WHERE force OR source = 'derived' OR matches_played = 0
    UC->>DB: INSERT season_top_scorer (source = 'derived') ON CONFLICT DO UPDATE<br/>WHERE force OR source = 'derived' OR matches_played = 0
    alt force = false
        UC->>DB: UPDATE penalty_goals of the 'fifa' rows that came as 0 (FIFA null)
    end
    alt new rows inserted
        UC->>DB: UPDATE rank (RANK() OVER goals DESC, assists DESC, minutes ASC)
    end
    W->>DB: UPDATE admin_job_run SET status = 'succeeded' | 'failed', result, error
```

"Recalcular todas" calls `POST /api/admin/seasons/stats/recompute`, which queues one run per stored season and skips the ones that already have an active run (the answer counts `queued` and `skipped`). A failed handler is retried by the worker on the same run; once its retries are exhausted the event is parked in `failed_event` and the run stays `failed`. A command redelivered for a run that already succeeded is ignored.

### Who writes what

| Scenario | Result |
|---------|-----------|
| FIFA sends real data, row missing or `fifa` | Writes/updates with `source = 'fifa'`. |
| FIFA sends zeros, `derived` row | Row preserved. |
| FIFA sends `matches_played > 0`, `derived` row | FIFA takes the row back (`source = 'fifa'`). |
| Recompute without force, `fifa` row with data | Does not touch it (only fills in the `penalty_goals` that FIFA sent as null). |
| Recompute without force, row missing, `derived` or with `matches_played = 0` | Writes `derived`. |
| Recompute with force (Forçar) | Recomputes everything derivable and marks it `derived`. |

### Calculation rules

Validated against the 2022 World Cup: with force, the result reproduces FIFA's numbers.

- Played match: `match_status` = `Played`.
- `regular_score_*` already includes extra time and own goals, and excludes the penalty shootout kicks.
- Yellow cards per match add `Yellow` + `DoubleYellow`; reds are `Red` only.
- Average attendance ignores matches without reported attendance.
- Top scorer goals exclude own goals and `PenaltyShootout`.
- Appearances: starters plus substitutes who came on (from `match_substitution`, since 2026 lineups have no `field_status`).
- Rank: goals, assists, fewer minutes.
- Not derivable (never touched): `minutes_played`, `attempts`, `attempts_on_target`, `avg_total_attempts`, goalkeeper saves (FIFA has no data for 2026).

---

## 6. Ingestion Run Tracking (admin)

Every ingestion started from the admin is a row of `admin_job_run` (`job_type = 'ingestion'`, `competition_id`, no `season_id`; `queued` → `running` → `succeeded` | `failed`). `POST /api/admin/competitions/{id}/ingest` creates it `queued` (the partial unique index on `competition_id` allows one queued/running run per competition, the API answers `409` for a second one) and publishes `INGESTION_REQUESTED` with the `run_id` in the payload. `competition_id` has no foreign key: the first ingestion creates the competition row.

The worker runs `RunIngestion`: `StartJobRun`, then `Backfill` with the run in the context. `Backfill` seeds `admin_job_step` (one row per season and step, `pending`) for every season **before** publishing the first `SEASON_SAVED`, so the run cannot end while a season is still to start. A failure of `Backfill` itself closes the run `failed` (a retry reuses the row). If it succeeds, `SettleIngestionRun` closes a run that has no step left (no seasons).

The steps are the 21 season-chain handlers, keyed by their handler name (`job.IngestionSteps()`; match details, match timelines, and player photo downloads are not tracked). The run id travels in `message.Metadata` (`run_id`, plus `season_id` on season events): the `StepTracker` middleware, inside `Retry`, puts it in the handler's context so every publisher copies it to what it publishes, and marks the step `running` on each attempt, `done` on success (keeping the error of a failed attempt meanwhile). When retries run out, `FailedEventMiddleware` parks the event and tells the tracker, which marks the step `failed`. After every step change the run is settled: when no step is `pending` or `running` it becomes `failed` if any step failed, else `succeeded` (a redelivered event that finally succeeds turns a `failed` run into `succeeded`). Tracking errors are logged, never fail the handler.

The trace crosses the same hop: `Publisher.publish` opens a `publish <event>` span and injects the W3C `traceparent` into `message.Metadata`, next to `run_id`/`season_id`; `event.TraceMiddleware`, the outermost of the worker router (outside `Retry`, so one span covers every attempt), extracts it and opens `consume <event>`. Everything a handler does and every event it publishes then hangs under that span, so an admin ingestion is a single trace from the API request to the last season step. Without telemetry configured the tracer is a no-op and nothing is injected.

Reads: `GET /api/admin/competitions` carries `last_run` (counters per season) and `GET /api/admin/competitions/{id}/ingestion` the latest run with every step. Not covered yet: per-match counters, reprocessing a parked event from the admin, retention of old runs and cancelling a run.

