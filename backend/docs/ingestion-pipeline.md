# Pipeline de Ingestão — Arquitetura, Cache Redis e Fluxos por Handler

Este documento descreve o fluxo macro do pipeline de ingestão (`admin/` → `cmd/api` → Redis Streams → `cmd/consumer`), o uso dos decorators de cache Redis (`CachedRepository` e `CachedClient`) com TTL de **30 minutos** (exclusivos da ingestão; `cmd/api` lê diretamente do PostgreSQL sem cache), e o fluxo detalhado dos handlers em `backend/cmd/consumer/main.go`.

---

## 1. Fluxo Macro do Pipeline

A ordem das streams espelha o grafo de chaves estrangeiras de `backend/migrations/01_schema.sql`, garantindo que entidades-pai sempre existam antes de seus filhos. Todos os handlers de `cmd/consumer` rodam sob os middlewares `FailedEventMiddleware` (estaciona em `failed_event` após esgotar retries) e `Retry` (5 tentativas com backoff exponencial de 1s a 30s).

```mermaid
flowchart TD
    API["cmd/api (POST /api/admin/competitions/{id}/ingest)"] -->|"publish"| S0(("INGESTION_REQUESTED"))

    subgraph Decorators["Decorators de Ingestão (internal/cache — TTL 30m, fail-open)"]
        CC["CachedClient"]
        CR["CachedRepository"]
    end

    subgraph Infra["Infraestrutura"]
        FIFA["FIFA Public API v3 (timeout 30s)"]
        REDIS[("Redis (Streams + Cache ingest:*)")]
        PG[("PostgreSQL (batch + TX)")]
        DLQ["failed_event (após 5 retries)"]
    end

    subgraph Consumer["cmd/consumer (14 Consumer Groups)"]
        H0["0. backfill_on_ingestion_requested (Backfill)"]
        H1["1. fetch_stages_on_season_saved"]
        H2["2. fetch_groups_on_stages_fetched"]
        H3["3. fetch_stadiums_on_groups_fetched"]
        H4["4. fetch_squads_on_stadiums_fetched"]
        H5["5. fetch_matches_on_squads_fetched"]

        H6["6. fetch_season_summary_on_matches_fetched"]
        H7["7. fetch_standings_on_matches_fetched"]
        H8["8. fetch_top_scorers_on_matches_fetched"]
        H8b["9. fetch_top_attempts_on_matches_fetched"]
        H8c["10. fetch_top_cards_on_matches_fetched"]
        H8d["11. fetch_top_savers_on_matches_fetched"]

        H9["12. fetch_match_details_on_match_saved"]
        H10["13. fetch_match_timeline_on_match_saved"]
    end

    S0 --> H0
    H0 -->|"publish (por season passada)"| S1(("SEASON_SAVED"))
    S1 --> H1
    H1 -->|"publish"| S2(("STAGES_FETCHED"))
    S2 --> H2
    H2 -->|"publish"| S3(("GROUPS_FETCHED"))
    S3 --> H3
    H3 -->|"publish"| S4(("STADIUMS_FETCHED"))
    S4 --> H4
    H4 -->|"publish"| S5(("SQUADS_FETCHED"))
    S5 --> H5

    H5 -->|"publish (1 por season)"| S6(("MATCHES_FETCHED"))
    H5 -->|"publish (1 por match)"| S7(("MATCH_SAVED"))

    S6 --> H6
    S6 --> H7
    S6 --> H8
    S6 --> H8b
    S6 --> H8c
    S6 --> H8d

    S7 --> H9
    S7 --> H10

    Consumer -.-> CC
    Consumer -.-> CR
    Consumer -.->|"falha definitiva"| DLQ

    CC -->|"read/write"| REDIS
    CC -->|"cache miss"| FIFA
    CR -->|"read/write-through"| REDIS
    CR -->|"cache miss / batch TX"| PG
```

---

## 2. Mapa de Chaves Redis (`internal/cache`, TTL = `30m`)

Todas as chaves usam o prefixo `ingest:` e degradação **fail-open** (falhas no Redis caem silenciosamente no PostgreSQL ou na API FIFA).

| Decorator | Método(s) | Chave Redis | Estratégia |
|---|---|---|---|
| `CachedRepository` | `GetCompetitionByID` / `SaveCompetition` | `ingest:competition:{id}` | Read-through + write-through |
| `CachedRepository` | `GetCityByID` / `SaveCity` | `ingest:city:{id}` | Read-through + write-through |
| `CachedRepository` | `GetTeamByID` / `SaveTeam` | `ingest:team:{id}` | Read-through + write-through |
| `CachedRepository` | `GetPlayerByID` / `SavePlayer` / `SavePlayers` | `ingest:player:{id}` | `Get`: read-through; `SavePlayers`: `MGet` filtra já cacheados → batch `INSERT` apenas dos ausentes → pipeline `Set` |
| `CachedRepository` | `ListStagesBySeasonID` / `SaveStages` | `ingest:season_stages:{seasonID}` | `SaveStages` aquece o cache por season; `FetchStandings` lê direto do Redis |
| `CachedRepository` | `HasMatchDetails` / `SaveMatchDetails` | `ingest:match_details:{matchID}` | Armazena `"1"` apenas para hits positivos (nunca cacheia `false`) |
| `CachedClient` | `GetStatsByCompetitionID` | `ingest:fifa:stats:{competitionID}` | Reduz ~23 chamadas (1 no `Backfill` + 22+ no `FetchSeasonSummary`) para 1 |
| `CachedClient` | `GetCountries` | `ingest:fifa:countries` | Read-through em re-runs do backfill |
| `CachedClient` | `GetConfederations` | `ingest:fifa:confederations` | Read-through em re-runs do backfill |
| `CachedClient` | `GetTeam` | `ingest:fifa:team:{teamID}` | Read-through auxiliar em chamadas diretas |
| `CachedClient` | `GetCity` | `ingest:fifa:city:{cityID}` | Read-through auxiliar em chamadas diretas |
| `CachedClient` | `GetMatchTimeline` | `ingest:fifa:timeline:{matchID}` | Evita re-fetch de ~1.000+ timelines durante a janela de ingestão |

---

## 3. Fluxo Detalhado — `backfill_on_ingestion_requested` (`Backfill`)

```mermaid
sequenceDiagram
    participant P as Backfill
    participant CC as CachedClient
    participant CR as CachedRepository
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    Note over P: 1. SystemSetup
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

    Note over P: 2. FetchCompetition (DB/Cache antes da FIFA)
    P->>CR: GetCompetitionByID(competitionID)
    CR->>R: GET ingest:competition:{id}
    alt Cache Miss
        CR->>DB: SELECT * FROM competition WHERE competition_id = $1
        alt Encontrado no Postgres
            CR->>R: SET ingest:competition:{id} (30m)
        else ErrRecordNotFound
            P->>CC: GetCompetition(competitionID)
            CC->>F: GET /competitions/{id}
            P->>CR: SaveCompetition(comp)
            CR->>DB: INSERT competition ON CONFLICT DO NOTHING
            CR->>R: SET ingest:competition:{id} (30m)
        end
    end

    Note over P: 3. Estatísticas da competição (aquece cache para FetchSeasonSummary)
    P->>CC: GetStatsByCompetitionID(competitionID)
    CC->>R: GET ingest:fifa:stats:{competitionID}
    alt Cache Miss
        CC->>F: GET /competitionstatistics/competition/{id}
        CC->>R: SET ingest:fifa:stats:{competitionID} (30m)
    end

    Note over P: 4. FetchSeason (para cada season com StartDate <= now)
    loop Cada temporada passada
        P->>CC: GetSeason(seasonID)
        CC->>F: GET /seasons/{seasonID}
        P->>CR: SaveSeason(season)
        CR->>DB: INSERT season ON CONFLICT DO NOTHING
        P->>R: XADD SEASON_SAVED (payload completo inclui HostTeams)
    end
```

---

## 4. Fluxos Detalhados — Os 10 Handlers de `cmd/consumer`

### Handler 1: `fetch_stages_on_season_saved`
- **Stream**: `SEASON_SAVED` | **Consumer Group**: `fifa-dataset-stages` | **Usecase**: `FetchStages`

```mermaid
sequenceDiagram
    participant H as FetchStages
    participant CC as CachedClient
    participant CR as CachedRepository
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>CC: GetStagesBySeasonID(seasonID)
    CC->>F: GET /stages?idSeason={seasonID}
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
    participant CC as CachedClient
    participant CR as CachedRepository
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>CC: GetGroupsBySeasonID(seasonID)
    CC->>F: GET /competitiongroups?idSeason={seasonID}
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
    participant CC as CachedClient
    participant CR as CachedRepository
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>CC: GetStadiumsBySeasonID(seasonID)
    CC->>F: GET /stadiums/season/{seasonID}

    loop Cada cityID distinto e != 0
        H->>CR: GetCityByID(cityID)
        CR->>R: GET ingest:city:{cityID}
        alt Cache Miss
            CR->>DB: SELECT * FROM city WHERE city_id = $1
            alt Encontrado no Postgres
                CR->>R: SET ingest:city:{cityID} (30m)
            else ErrRecordNotFound
                H->>CC: GetCity(cityID)
                CC->>R: GET ingest:fifa:city:{cityID}
                alt Cache Miss FIFA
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
    participant CC as CachedClient
    participant CR as CachedRepository
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>CC: GetSquads(competitionID, seasonID)
    CC->>F: GET /teams/squads/all/{competitionID}/{seasonID}

    loop Cada teamID distinto da season
        H->>CR: GetTeamByID(teamID)
        CR->>R: GET ingest:team:{teamID}
        alt Cache Miss
            CR->>DB: SELECT * FROM team WHERE team_id = $1
            alt Encontrado no Postgres
                CR->>R: SET ingest:team:{teamID} (30m)
            else ErrRecordNotFound
                H->>CC: GetTeam(teamID)
                CC->>R: GET ingest:fifa:team:{teamID}
                alt Cache Miss FIFA
                    CC->>F: GET /teams/{teamID}
                    CC->>R: SET ingest:fifa:team:{teamID} (30m)
                end
                H->>CR: SaveTeam(team)
                CR->>DB: INSERT team ON CONFLICT DO NOTHING
                CR->>R: SET ingest:team:{teamID} (30m)
            end
        end
    end

    Note over H,CR: Jogadores únicos coletados em memória e filtrados via Redis MGet
    H->>CR: SavePlayers(uniquePlayers)
    CR->>R: MGET ingest:player:{id1} ... ingest:player:{idN}
    alt Há jogadores ausentes no cache
        CR->>DB: TX + batch INSERT player (apenas ausentes) ON CONFLICT DO NOTHING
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
    participant CC as CachedClient
    participant CR as CachedRepository
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>CC: GetMatchesBySeasonID(seasonID)
    CC->>F: GET /calendar/matches?idSeason={seasonID}&count=500
    H->>CR: SaveMatches(matches)
    CR->>DB: TX + batch INSERT match ON CONFLICT (match_id) DO UPDATE

    loop Cada partida salva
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
    participant CC as CachedClient
    participant CR as CachedRepository
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    Note over H: Usa season.HostTeams já presente no payload do evento (0 GET /seasons)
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
    alt Cache Miss (normalmente HIT aquecido pelo Backfill)
        CC->>F: GET /competitionstatistics/competition/{competitionID}
        CC->>R: SET ingest:fifa:stats:{competitionID} (30m)
    end

    H->>CR: SaveSeasonStats(seasonStats)
    CR->>DB: INSERT season_stats (source = 'fifa') ON CONFLICT (season_id) DO UPDATE<br/>WHERE season_stats.source <> 'derived' OR EXCLUDED.matches_played > 0
    Note over DB: Linha 'derived' (ver seção 5) só é retomada pela FIFA quando ela envia matches_played > 0. Zeros da FIFA (edição em andamento) não sobrescrevem.
```

---

### Handler 7: `fetch_standings_on_matches_fetched`
- **Stream**: `MATCHES_FETCHED` | **Consumer Group**: `fifa-dataset-standings` | **Usecase**: `FetchStandings`

```mermaid
sequenceDiagram
    participant H as FetchStandings
    participant CC as CachedClient
    participant CR as CachedRepository
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    Note over H: Lê stages do cache/banco em vez de chamar GET /stages na FIFA
    H->>CR: ListStagesBySeasonID(seasonID)
    CR->>R: GET ingest:season_stages:{seasonID}
    alt Cache Miss (normalmente HIT aquecido pelo FetchStages)
        CR->>DB: SELECT * FROM stage WHERE season_id = $1 ORDER BY "order", stage_id
        CR->>R: SET ingest:season_stages:{seasonID} (30m)
    end

    loop Cada stage do tipo GroupStage ou League
        H->>CC: GetStandings(seasonID, stageID)
        CC->>F: GET /standings/season/{seasonID}/stage/{stageID}?count=500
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
    participant CC as CachedClient
    participant CR as CachedRepository
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>CC: GetTopScorers(seasonID)
    CC->>F: GET /topseasonplayerstatistics/season/{seasonID}/topscorers
    Note over H: Filtra em memória apenas jogadores com Goals > 0
    H->>CR: SaveTopScorers(scorers)
    CR->>DB: TX + batch INSERT season_top_scorer (source = 'fifa') ON CONFLICT (season_id, player_id) DO UPDATE<br/>WHERE season_top_scorer.source <> 'derived' OR EXCLUDED.matches_played > 0
    Note over DB: Mesma regra de proteção de season_stats: uma linha 'derived' não é zerada pela FIFA. GoalsScoredOnPenalty null (2026) é gravado como 0 e preenchido depois pelo recálculo.
```

---

### Handler 9: `fetch_match_details_on_match_saved`
- **Stream**: `MATCH_SAVED` | **Consumer Group**: `fifa-dataset-match-details` | **Usecase**: `FetchMatchDetails`

```mermaid
sequenceDiagram
    participant H as FetchMatchDetails
    participant CC as CachedClient
    participant CR as CachedRepository
    participant R as Redis
    participant F as FIFA API
    participant DB as PostgreSQL

    H->>CR: HasMatchDetails(matchID)
    CR->>R: GET ingest:match_details:{matchID}
    alt Cache Hit ("1")
        CR-->>H: true (0 queries Postgres, 0 GET FIFA)
    else Cache Miss
        CR->>DB: SELECT EXISTS(SELECT 1 FROM match_player WHERE match_id = $1)
        alt Existe no Postgres
            CR->>R: SET ingest:match_details:{matchID} "1" (30m)
            CR-->>H: true (0 GET FIFA)
        else Não existe (false não é cacheado)
            H->>CC: GetMatchDetails(matchID)
            CC->>F: GET /live/football/{matchID}
            H->>CR: SaveMatchDetails(details)
            CR->>DB: TX única + batch INSERT match_player, match_goal, match_booking, match_substitution (Home + Away)
            Note over CR,DB: Rollback atômico em caso de erro — nunca deixa partida pela metade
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
    participant CC as CachedClient
    participant CR as CachedRepository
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
    alt Penalties ou Assists não vazios
        CR->>DB: TX única + batch INSERT match_penalty e match_assist ON CONFLICT DO UPDATE
    else Ambos vazios
        Note over CR: Short-circuit (0 queries Postgres)
    end
```

---

## 5. Recálculo de Estatísticas (`cmd/season-stats`)

Fora do pipeline de streams: `make season-stats [SEASON=<id>] [FORCE=1]` roda o use case `RecomputeSeasonStats` (SQL em `internal/database/fact_season_aggregate.go`) e recalcula `season_stats` e `season_top_scorer` a partir das partidas já salvas. Serve para edições em andamento (2026), em que `/competitionstatistics` devolve zeros e `/topscorers` devolve `GoalsScoredOnPenalty: null`.

As duas tabelas têm a coluna `source` (`fifa` | `derived`), que diferencia a origem de cada linha.

```mermaid
sequenceDiagram
    participant U as make season-stats
    participant UC as RecomputeSeasonStats
    participant DB as PostgreSQL

    U->>UC: seasonID (ou todas), force
    Note over UC,DB: Uma única transação por edição
    UC->>DB: SELECT agregados de match, match_goal, match_assist,<br/>match_booking, match_player, match_substitution
    UC->>DB: INSERT season_stats (source = 'derived') ON CONFLICT DO UPDATE<br/>WHERE force OR source = 'derived' OR matches_played = 0
    UC->>DB: INSERT season_top_scorer (source = 'derived') ON CONFLICT DO UPDATE<br/>WHERE force OR source = 'derived' OR matches_played = 0
    alt force = false
        UC->>DB: UPDATE penalty_goals das linhas 'fifa' que vieram 0 (null da FIFA)
    end
    alt linhas novas inseridas
        UC->>DB: UPDATE rank (RANK() OVER gols DESC, assistências DESC, minutos ASC)
    end
```

### Quem escreve o quê

| Cenário | Resultado |
|---------|-----------|
| FIFA envia dados reais, linha ausente ou `fifa` | Grava/atualiza com `source = 'fifa'`. |
| FIFA envia zeros, linha `derived` | Linha preservada. |
| FIFA envia `matches_played > 0`, linha `derived` | FIFA retoma a linha (`source = 'fifa'`). |
| `season-stats` sem `FORCE`, linha `fifa` com dados | Não toca (só preenche `penalty_goals` que a FIFA mandou nulo). |
| `season-stats` sem `FORCE`, linha ausente, `derived` ou com `matches_played = 0` | Grava `derived`. |
| `season-stats` com `FORCE=1` | Recalcula tudo o que é derivável e marca `derived`. |

### Regras do cálculo

Validadas contra a Copa de 2022: com `FORCE=1`, o resultado reproduz os números da FIFA.

- Partida jogada: `match_status` = `Played`.
- `regular_score_*` já inclui prorrogação e gols contra, e exclui as cobranças da disputa de pênaltis.
- Cartões amarelos por partida somam `Yellow` + `DoubleYellow`; vermelhos só `Red`.
- Público médio ignora partidas sem público informado.
- Gols de artilheiro excluem gols contra e `PenaltyShootout`.
- Aparições: titulares mais substitutos que entraram (de `match_substitution`, pois as escalações de 2026 não têm `field_status`).
- Ranking: gols, assistências, menos minutos.
- Não deriváveis (nunca tocados): `minutes_played`, `attempts`, `attempts_on_target`, `avg_total_attempts`, defesas de goleiro (FIFA sem dado em 2026).
