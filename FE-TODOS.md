# Frontend TODOs

The planned frontend (browse competitions → editions → matches) is designed
in Paper: [FIFA Dataset — Frontend](https://app.paper.design/file/01M965HFZ2TM22BZ045BSD2G8E).
Desktop screens are implemented in `frontend/`; mobile and dark are pending.
Stack: React + shadcn/ui + Tailwind v4, UI in PT-BR, light theme first.

| Page          | Holds                                                                                                        |
|---------------|--------------------------------------------------------------------------------------------------------------|
| Fundamentos   | Tokens (Tailwind v4 names, shadcn semantics, dark values included) and the shadcn component sheet.           |
| Desktop       | 8 screens at 1440: Início, Competição, Edição (Visão geral, Jogos, Grupos, Mata-mata), Jogo, Time na edição. |
| Mobile        | 3 screens at 390: Visão geral, Grupos, Jogo.                                                                 |
| Mapa de dados | Screen → use case → tables. Mirrored below.                                                                  |

Screens use real Qatar 2022 data (season `255711`, final `400128145`).

## Data Map

Every `pkg/usecase` today is ingestion; the screens need read use cases.
"Existing" = already in `internal/database/repository.go`; everything else is
new.

| Screen                  | Use case                                                                                          | Source                                                                                                                                                                       |
|-------------------------|---------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| 01 Início               | `ListCompetitions()`                                                                              | `competition` + counts of `season`, `match`, `match_goal` (excluding shootout kicks)                                                                                         |
| 02 Competição › Edições | `ListSeasons(competitionID)`                                                                      | `season`; champion = `winner_id` of the last Knockout-stage match; host = stadium → city → country                                                                           |
| 03 Edição › Visão geral | `GetSeasonOverview(seasonID)`, `ListTopScorers(seasonID)`                                         | reuses `GetSeasonByID`; `stage` + `match` aggregates (goals, matches, attendance); `match_goal` minus own goals and minus `period = PenaltyShootout` + `player` + `team`      |
| 04 Edição › Jogos       | `ListMatches(MatchFilter)`                                                                         | `match` + `team` + `stadium` + `stage`; `local_date` groups by day                                                                                                           |
| 05 Edição › Grupos      | `GetGroupStandings(seasonID)`                                                                     | `"group"` + `match.regular_score_*` per `group_id` → P, W, D, L, GF, GA, GD, Pts (computed, not stored)                                                                      |
| 06 Edição › Mata-mata   | `GetKnockoutBracket(seasonID)`                                                                    | `stage` (type = Knockout, ordered by `"order"`) + `match`, including `penalty_shootout_score_*` (only trustworthy once the 0–0 bug below is fixed)                            |
| 07 Jogo (súmula)        | `GetMatchByID` (existing), `GetMatchDetails` (existing), `GetMatchTimeline(matchID)`              | `match`, `match_player` (lineup, captain, position, lineup x/y), `match_goal`, `match_booking`, `match_substitution`, `player` (names); `match_penalty`, `match_assist`      |
| 08 Time na edição       | `GetTeamByID` (existing), `GetSquadByTeamAndSeasonID` (existing), `ListMatches(MatchFilter)`             | `team`, `squad_player` (number, position), `player`; goals per player via `match_goal` (excluding shootout kicks)                                                            |

## Findings From the Live API

Checked against `/live/football/{idMatch}` and `/timelines/{idMatch}` for
`400128145` (2022 final, ARG–FRA, penalties), `400235460` (KSA–MEX),
`400235494` (GHA–URU, in-game penalty missed), `400235479` (CAN–MAR, own
goal) and `400021543` (2026 final, ESP–ARG, extra time, `ResultType 3`).

### What `GetMatchDetails` (`/live/football`) does not have

- **Missed penalties.** `Goals` holds only converted kicks. Misses — in the
  shootout (Coman, Tchouaméni) or in play (Ayew, GHA–URU 21') — appear
  nowhere, and shootout kick order is only approximate (minutes repeat).
- **Real assists.** In 2022, `IdAssistPlayer` is the *conceding goalkeeper*
  on every goal (Di María 36' → Lloris; Mbappé 81' → E. Martínez); in 2026
  it is `null`. `MatchGoalDetails.ConcededGoalkeeperID` /
  `match_goal.conceded_goalkeeper_id` (renamed from `AssistPlayerID` /
  `assist_player_id`) therefore mean "beaten goalkeeper", not assist.

### Decision: ingest a slice of the timeline

`/timelines/{idMatch}` covers both gaps; the full timeline (322 events in the
final, mostly passes and throw-ins) stays out. Ingest only:

- **Penalties** — event types `41` (scored), `46` (hit the bar), `51` (hit the
  post), `60` (saved), `65` (off target), in-game and shootout: array order
  (the array is sorted by `Timestamp`), period, minute, taker, goalkeeper
  (`IdSubPlayer`, `null` before the 2000s), running
  `HomePenaltyGoals`/`AwayPenaltyGoals`. `51` shows up in 3 of the 5 Qatar
  2022 shootouts (`400128132`, `400128137`, `400128141`).
- **Assists** — event type `1`, `IdPlayer` = assister, replacing the
  goalkeeper-valued `AssistPlayerID`. The scorer is not reliably on the
  assist event: in 2022 its `IdSubPlayer` is the scorer, in 2026 it is `null`
  and the goal's `IdSubPlayer` is the assister instead, with a shot event in
  between. Each assist is paired with the next goal (`0`, `39`, `40`, `43`) of
  the same team in array order; own goals (`34`) and penalties (`41`) never
  carry one. Matches from 1990 have no assist events at all.

Stored in `match_penalty` and `match_assist` (in `1_schema`), filled by
`FetchMatchTimeline` on its own consumer group of `MATCH_SAVED`, in parallel
with match details. Neither table references `match_goal`; join an assist to
its goal on `(match_id, player_id = scorer_id, period, minute)` (the timeline's
`MatchMinute` and the details' `Minute` share the same format).

With this, screen 07 has a source for everything except pitch positions: the
timeline has no lineup coordinates, so the pitch still depends on
`LineupX`/`LineupY` (below) and its fallback. Running scores per goal and per
period are computed from `match_goal` without shootout kicks.

### FIFA endpoints the read side stores

Instead of deriving everything in SQL, `FetchSeasonSummary`, `FetchStandings`
and `FetchTopScorers` (consumer groups on `MATCHES_FETCHED`) store what FIFA
already computes. Probed live against Qatar 2022 and 2026:

| Endpoint | Stored in | Replaces |
|----------|-----------|----------|
| `GET /seasons/{id}` | `season.start_date/end_date`, `season_host_team` | host derived from stadium → city → country |
| `GET /seasonbracket/season/{id}` (`Winner`) | `season.champion_team_id` | champion derived from the last Knockout match |
| `GET /competitionstatistics/competition/{id}` | `season_stats` | goals/matches/attendance aggregates |
| `GET /standings/season/{id}/stage/{stage}` | `standing` | group tables computed from `match` |
| `GET /topseasonplayerstatistics/season/{id}/topscorers` | `season_top_scorer` | top scorers computed from `match_goal` (FIFA already leaves out shootout kicks) |

Not stored: the bracket's matches (already in `match`) and standings'
`MatchResults` (null). `ListCompetitions` stays SQL: FIFA's
`/competitions/all` has no counts. Existing databases: re-run the producer.

### Data quirks the read side must handle

- **Shootout kicks are in `Goals`** with `Period = PenaltyShootout` (11).
  Filter them out of scores, timeline, top scorers and goals per player, or
  Messi gets 3 goals in the 2022 final.
- **`Minute` is a string** (`"45'+7'"`, `"120'+1'"`) and can be empty (a
  half-time substitution in `400021543`). `Period` can be `0` (a 91' sub in
  `400128145`) or `FullTime` (cards shown after the whistle in `400235494`).
  Sort by period, then parsed minute, then `sequence`; derive the period from
  the minute when it is `0`.
- **`LineupX`/`LineupY`** (pitch coordinates) exist on starters in 2022 but are
  absent on every 2026 match checked. `position` is only GK/DEF/MID/FWD (no
  left/right, no DM in a 4-1-2-3), and array order is not pitch order. The
  pitch needs a fallback — by line only, or a list.
- **Substitutes carry `Position 4` (Unknown)**; their position is the
  substitution's `SubstitutePosition`.
- **`MatchTime` is useless**: `"0'"` on all 64 Qatar 2022 matches, `109'` on a
  2026 final that went to 120'. Don't render it.
- The Paper design shows France in 4-2-3-1 in the final; the data says 4-3-3.

## Schema Gaps

The design works around these; revisit if the screens need more.

- No images: flags come from `country.iso2_code` via flagcdn.
- No host country on `season`: derived via stadium → city → country.
- Officials are not linked to `match`, though `/live/football` sends them
  (`Officials`, 8–9 per match, 2026 included).
- Coaches are sent (`Coaches`) but dropped on save, as are coach bookings
  (`PlayerID == nil` is skipped in `saveTeamSheet`).

## TODO

### Bugs (ingestion)

- [x] `PenaltyShootoutScore` is `&{0,0}` on matches without a shootout: the
      2022 calendar sends `0`/`0` instead of `null` (59 of 64 matches; 2026
      sends `null`). Set it only when `ResultType == PenaltyShootout`
      (`internal/fifa/match.go:82`).
- [x] Own goals round-trip to the wrong team sheet: FIFA nests an own goal
      under the credited team with `IdTeam` = scorer's team; save keeps that,
      but `appendGoalsInTeamSheet` groups by `PlayerTeamID`, so CAN–MAR
      (`400235479`) reads back 0–3 instead of 1–2. Add a DB round-trip test.
- [x] Rename `AssistPlayerID` to `ConcededGoalkeeperID` (migration 2): real
      assists live in `match_assist`.

### Ingestion (new)

- [x] `GetMatchTimeline` back on `Client`, mapping only penalty (`41`, `46`,
      `51`, `60`, `65`) and assist (`1`) events
- [x] Migration + entity for match penalties (in-game and shootout) and real
      assists
- [x] `FetchMatchTimeline` on its own `MATCH_SAVED` consumer group. Existing
      databases: re-run the producer to backfill
- [x] `LineupX`/`LineupY` on `MatchPlayerDetails` + `match_player` (in
      `1_schema`; `0` = absent). FIFA's grid is x 2–18, y 1–12, goalkeeper at
      y = 1 and attackers at y = 12; substitutes and 2026 carry none, so the
      pitch fallback below is still needed. Existing databases: recreate and
      re-run the producer

### Read side (Go)

- [x] `GetMatchTimeline(matchID)` (penalties in kick order, shootout + in-game, plus assists)
- [x] `ListCompetitions`
- [x] `ListSeasons(competitionID)` (champion + host derivation)
- [x] `GetSeasonOverview(seasonID)`
- [x] `ListTopScorers(seasonID)` (no own goals, no shootout kicks)
- [x] `ListMatches(MatchFilter)` (`SeasonID` + optional `StageID`, `GroupID`, `TeamID`)
- [x] `GetGroupStandings(seasonID)`
- [x] `GetKnockoutBracket(seasonID)`
- [x] Thin use cases over the existing repository reads: `GetMatch`,
      `GetMatchDetails`, `GetTeam`, `GetSquad`

### API

- [x] `backend/cmd/api`: thin HTTP/JSON over the read use cases (same "no logic"
      rule as `Client`). chi + chi/render; handlers in
      `backend/internal/handler/{competition,season,match,team}`, wiring in
      `backend/internal/router`. Routes, all under `/api`: `/competitions`,
      `/competitions/{id}/seasons`, `/seasons/{id}/{overview,top-scorers,standings,bracket,matches}`
      (`matches` takes `stage_id`, `group_id`, `team_id`), `/matches/{id}`
      (+ `/details`, `/timeline`), `/teams/{id}`,
      `/teams/{id}/seasons/{id}/squad`; `/healthz` stays at the root. No CORS:
      the Vite dev server proxies `/api` to `:8080`

### Frontend

- [x] Scaffold React + shadcn/ui + Tailwind v4; import the Fundamentos tokens
      (`frontend/`, Vite + React Router + TanStack Query, npm; body font is
      Inter, which is what the Paper screens render, not the Geist the token
      page names; dev server proxies `/api` to `:8080`)
- [x] Screens 01–08 (desktop). Match lineup already falls back to one row per
      line when `lineup_x/y` is absent
- [ ] Mobile: Visão geral, Grupos, Jogo
- [ ] Dark theme (tokens already defined)
- [ ] Match screen: fix France's formation in the Paper design (fallback
      lineup done, `MatchTime` is not rendered)
