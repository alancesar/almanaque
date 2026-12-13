# Frontend TODOs

The planned frontend (browse competitions → editions → matches) is designed
in Paper: [FIFA Dataset — Frontend](https://app.paper.design/file/01M965HFZ2TM22BZ045BSD2G8E).
Desktop screens 01–12 are implemented in `frontend/`; mobile (Visão geral, Grupos, Jogo) is
implemented as responsive classes (`md:` = desktop) on the same pages; dark theme is in place (toggle in the nav).
Stack: React + shadcn/ui + Tailwind v4, UI in PT-BR, light theme first.

| Page          | Holds                                                                                                        |
|---------------|--------------------------------------------------------------------------------------------------------------|
| Fundamentos   | Tokens (Tailwind v4 names, shadcn semantics, dark values included) and the shadcn component sheet.           |
| Desktop       | 11 screens at 1440: Início, Competição, Edição (Visão geral, Jogos, Grupos, Mata-mata, Times, Estádios, Artilharia), Jogo, Time na edição. |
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
| 09 Edição › Times       | `ListTeams(seasonID)`                                                                             | distinct teams of the season (FIFA `/competitions/teams/{idSeason}`, or `match`/`standing`) + `standing` for the campaign; coach: secondary source                           |
| 10 Edição › Estádios    | `ListStadiums(seasonID)`                                                                          | `stadium` + `stadium_metadata` (capacity, opened year, lat/long, photo from openfootball/worldcup + Wikidata) + `city` + `country`; matches and attendance aggregated from `match.stadium_id` |
| 11 Edição › Artilharia  | `ListTopScorers`, `ListTopAssists`, `ListTopAttempts`, `ListTopCards`, `ListTopSavers` | `season_top_scorer`, `match_assist` (+ `season_top_scorer` fallback), `season_top_attempt`, `season_top_card`, `season_top_saver` + `player` + `team`; rank as FIFA returns it; photo, position, age: secondary source |
| 16 Jogadores            | `ListAwards()`, `GetPlayerProfile(playerID)`, `SearchPlayers(query)`, `ListSeasonAwards(seasonID)` | `season_award` (FIFA `/award/season/{id}`) + `player` + `team` + `season` (year, competition)                                                                              |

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
  the minute when it is `0`. The backend keeps `Minute` as FIFA's raw string
  (`MatchEvent.Minute`, `MatchAssist.Minute`) and has no parser for the
  `NN'[+MM']` format, so today the parsing lives in the frontend only. If an
  API feature needs numeric minutes (e.g. "events between 80' and 90'"), add the
  parser in the backend instead of repeating it per client.
- **Timeline `Timestamp` is not the real event time for old matches.** The 1930
  timeline (71 events over 18 matches, only `Goal`, `GoalFromPenalty`, `OwnGoal`
  and `RedCard`) carries backfill dates (`2022-11-14T...`), not 1930 kickoffs.
  Order by array position (`sequence`), never by `Timestamp`, and don't show it.
- **`LineupX`/`LineupY`** (pitch coordinates) exist on starters in 2022 but are
  absent on every 2026 match checked. `position` is only GK/DEF/MID/FWD (no
  left/right, no DM in a 4-1-2-3), and array order is not pitch order. The
  pitch needs a fallback — by line only, or a list.
- **Substitutes carry `Position 4` (Unknown)**; their position is the
  substitution's `SubstitutePosition`.
- **`MatchTime` is useless**: `"0'"` on all 64 Qatar 2022 matches, `109'` on a
  2026 final that went to 120'. Don't render it.
- The Paper design now matches the data for France's 4-3-3 in the 2022 final.

## Schema Gaps

The design works around these; revisit if the screens need more.

- No images: flags come from `country.iso2_code` via flagcdn.
- No host country on `season`: derived via stadium → city → country.
- Officials are not linked to `match`, though `/live/football` sends them
  (`Officials`, 8–9 per match, 2026 included). The calendar's `CompetitionMatch`
  also declares `Officials` and `OfficialityStatus` in the swagger (see #48).
- Coaches are sent (`Coaches`) but dropped on save, as are coach bookings
  (`PlayerID == nil` is skipped in `saveTeamSheet`).

## Missing Edition Tabs

The edition header (Paper › Desktop) lists **Times**, **Estádios** and
**Artilharia**. They are designed as screens 09–11 (wireframes, Qatar 2022
data; fields FIFA does not provide are dashed with a "2ª fonte" chip) but not
implemented. Illustrative, not from the API: capacities, opening years,
occupancy, coach names and ages. What the current data supports:

| Tab        | Backend new                                        | Data new                                              |
|------------|----------------------------------------------------|-------------------------------------------------------|
| Artilharia | none                                               | none (more rankings optional, see below)              |
| Times      | `ListTeams(seasonID)` (+ route)                    | optional: team goals ranking, per-team season stats   |
| Estádios   | `ListStadiums(seasonID)` with aggregates (+ route) | capacity/photo: not available from FIFA, external only |

Checked against `backend/docs/swagger_v1.json` and the live API (Qatar 2022,
season `255711`):

- **Artilharia**: `/seasons/{id}/top-scorers`, `top-assists`, `top-attempts`,
  `top-cards` and `top-savers` power all 5 criteria tabs. `top-attempts` (2018+),
  `top-cards` (all editions, skipping non-player IDs such as booked coaches in
  2026) and `top-savers` (2018, 2022) are ingested from FIFA's
  `/topseasonplayerstatistics/season/{id}/` endpoints; `top-assists` derives from
  `match_assist` (2022, 2026 — capturing 0-goal assisters like Griezmann) and
  falls back to `season_top_scorer` (2018).
- **Times**: group tables (`GetGroupStandings`), squad (`GetSquad`) and the
  "Time na edição" screen (08) exist. Missing is the list of a season's teams.
  FIFA has `/competitions/teams/{idSeason}` (32 teams, with confederation,
  abbreviation, city), so it can replace deriving them from `match`/`standing`.
  Also available, probed live:
  - `/topseasonteamstatistics/season/{id}/topscorers`: goals ranking per team
    (France 16, Argentina 15), with goals scored/conceded and on penalty.
    `GoalsScoredInOpenPlay` and `GoalsOnSetPieces` come back `null`.
  - `/seasonstatistics/season/{id}/team/{idTeam}`: ~100 statistics per team
    (`Type` number, `Value`, `Rank`). The `Type` meanings are in the swagger:
    `RankStatistic.Type` lists ~760 named values (`1=Goals`, `2=BallPossession`,
    `3=TotalAttempts`, ...). The response shape is unconfirmed (one probe with a
    guessed team ID returned no statistics); see #54.
- **Estádios**: only `stadium(name, city_id)` + city/country exist, and
  `GetStadiumByID` has no HTTP route. FIFA's `/stadiums/season/{id}` and
  `/stadiums/{id}` declare `Capacity`, `Latitude`, `Longitude`, `Built`,
  `Turf`, `Street`, but **the live API returns them `null`** for all 8 Qatar
  2022 stadiums; only name, city and `Roof` (`false`) come back. So the tab is
  limited to what we have: name, city, country and aggregates over
  `match.stadium_id` (matches, total/average attendance). Capacity and photo
  would need an external source; `Properties.IdIFES` (e.g. `5047372`) could be
  its key.

## Findings From Manual Review

Notes taken while browsing the running frontend, checked against the code:

- `frontend/src/lib/format.ts`: `FLAGS` is a fixed map of ~80 FIFA codes → ISO.
  Missing: `COD` (Congo), `BIH` (Bosnia) and extinct teams (`YUG`, `TCH`, `URS`,
  `GDR`), so the flag renders as a neutral box. `NAMES_PT` already has `FRG`
  ("Alemanha Ocidental"), so the missing name on the 1974 edition screen comes
  from another path (find where the name is read).
- `STAGES_PT` / `stageShort` had no `Round of 32` (2026). FIFA names the third-place
  stage `Bronze final` in 2026, so `SeasonKnockout.tsx` did not recognise it and
  laid it out as a column to the right of the final (the layout itself is still a UX TODO).
- `ChampionPath.tsx` hardcodes `Ved k='F'` for the final; `pathResult` returns `E`
  when `winnerOf` is null, which ignores shootouts.
- `SeasonMatches.tsx` has separate "Confronto" and "Súmula →" links per row.
- `Match.tsx`: timeline kinds are goal/yellow/red/sub, one line each; lineup dots
  only change colour for the captain, no cards on the pitch.
- `HeadToHead.tsx`: comparison bars use `bg-foreground`/`bg-accent`, unrelated to
  the colours in the page header. There is no "goleada" rule; "Maior goleada"
  shows for any biggest win (Espanha × Argentina, 1–2).
- `Competition.tsx:69`: `list.slice(0, 7)` behind a "show previous editions" button.
- [x] 2026 zeros (goals, matches, average) and null penalty goals: FIFA's
      `/competitionstatistics` sends zeros and `/topscorers` sends
      `GoalsScoredOnPenalty: null` for 2026. `make season-stats SEASON=285023`
      (`cmd/season-stats`) fills `season_stats` and `season_top_scorer`
      (goals, assists, penalty goals, matches played) from the stored matches,
      marked `source = 'derived'` so a later FIFA sync cannot zero them again.
      The rules reproduce FIFA's Qatar 2022 numbers exactly (`FORCE=1`).
- Saves have no 2026 data from `/topseasonplayerstatistics/.../topsaver` (2018
  and 2022 only); `avg_total_attempts`, minutes and attempts are not derivable.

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
- [x] Map and persist `AgeType` (`Main`, `Under17`, `Under20`, `Olympic`, etc.)
      on `team` and `competition` (schema, `internal/fifa`, `internal/database`,
      re-ingestion), and expose it as a filter/guard in `GET /api/teams` and
      head-to-head comparisons so senior and youth/Olympic teams are not mixed.
      Existing databases: recreate and re-ingest.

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
- [x] Edition tabs Artilharia, Times, Estádios designed in Paper (screens
      09–11, plus rows in Mapa de dados)
- [x] Edition tabs Artilharia, Times, Estádios (screens 09–11): `ListTeams` /
      `ListStadiums` use cases and `/seasons/{id}/teams` and `/stadiums`
      routes, plus the three pages. Estádios has no capacity/photo (FIFA
      returns them `null`; marked "2ª fonte")
- [x] Pick and integrate the secondary source for stadiums: `stadium_metadata`
      table seeded in `backend/migrations/02_stadium_metadata.sql` with all
      214 World Cup stadiums (1930–2026) cross-referenced from
      `openfootball/worldcup` (2014–2026 capacities and coordinates) and
      Wikidata/Wikipedia/Wikimedia Commons (historical 1930–2010 venues,
      opening years, Arena Pantanal coordinates and photos); joined on stadium
      reads and displayed on screen 10 (Estádios)
- [ ] Player photo, age and team coach come from FIFA after all (checked against
      the updated swagger and live, Qatar 2022): `/players/seasons/{id}` →
      `PlayerPicture.PictureUrl` (831 of 831; the top-level `PictureUrl` is
      `null`), `BirthDate` (already stored as `player.birth_date` and exposed by
      the API, only the screens do not use it), `/coaches/season/{id}` (name,
      birth date, team, role). Position already lives in `squad_player.position`;
      `RealPosition` has the same granularity and `RealPositionSide` is always `3`.
      No FIFA source for coach photos or left/right positions. Ingestion: #52;
      local photo hosting: #53
- [x] Top scorer rank: FIFA's `Rank` is the rule and the tie-break differs per
      edition (Qatar 2022 gives distinct ranks to players level on goals), so
      show it as returned. The comment on `TopScorer.Rank` is fixed and the
      `ORDER BY rank, goals DESC, player_id` in `ListTopScorers` was checked
      against 15 editions (1930–2026): FIFA's list already comes sorted by
      rank then goals; repeated ranks only appear in the tail of 2022 and 2026
      (1 and 0 goals), where `player_id` is a deterministic tie-break
- [x] Artilharia screen 11 lists ranks 4–10 only (the podium repeats the top
      3); kept that way, and all 5 criteria tabs (Gols, Assistências,
      Finalizações, Cartões, Defesas) are wired end-to-end (`top-assists`,
      `top-attempts`, `top-cards`, `top-savers` endpoints + FIFA ingestion for
      attempts/cards/savers and `match_assist` SQL derivation for assists)
- [x] Mobile: Visão geral, Grupos, Jogo (responsive on the desktop pages, `md` = 768px;
      no hamburger menu, since Edições/Times/Jogadores in the nav are placeholders)
- [x] Dark theme: `.dark` class on `<html>` (OS preference by default, choice stored in `localStorage`, applied in `index.html` before first paint), toggle in `TopNav`; the always-dark panels use the `ink` token
- [x] Match screen: fixed France's formation to 4-3-3 in the Paper design
      (fallback lineup done, `MatchTime` is not rendered)

### Bugs (manual review)

- [x] Home: competition card no longer wraps badly (`min-h` instead of a fixed
      height, stats wrap, champion stat is `nowrap`)
- [x] Edition 2026 shows 0 goals, 0 matches and 0 average (attendance is fine).
      Checked live: FIFA's `/competitionstatistics/competition/17` returns
      `MatchesPlayed 0`, `GoalsScored 0`, `AverageAttendance 0` for season
      `285023` (2022: 64 / 172 / 53191). Fixed on our side: `make season-stats
      SEASON=285023` fills `season_stats` from the stored matches
      (`source = 'derived'`), and a later FIFA sync cannot zero it again
- [x] Top scorers 2026 show no penalty goals. Checked live: `/topscorers` sends
      `GoalsScoredOnPenalty: null` for every player of `285023`. Fixed the same
      way: `make season-stats` derives `penalty_goals` into `season_top_scorer`
- [x] Saves tab empty for 2026: confirmed FIFA's `/topsaver` returns an empty
      `PlayerStatsList` for `285023` (2018 and 2022 have data); the tab now says
      FIFA has not published it instead of a generic message
- [x] Missing flags: `COD` and `BIH` added to `FLAGS`; extinct countries (`YUG`,
      `TCH`, `URS`, `GDR`) are served from `frontend/public/flags/*.svg`
      (simplified drawings: replace with the official Wikimedia SVGs if more
      fidelity is wanted). FIFA has no ISO code for them
- [x] West Germany (1974): the edition list resolved the host by
      `iso_2_code`, and FIFA's `/countries/FRG` sends alpha-2 `FR` (France). Now
      `hostName` prefers the FIFA code (`NAMES_PT`)
- [x] Knockout: `Round of 32` translated ("16 avos de final"); FIFA's third-place
      stage is named `Bronze final` in 2026, `Play-off for third place` and
      `Match for third place` elsewhere, so `isThirdPlace` covers all three (it
      is why the match showed up as a column in 2026). Legacy stage names
      (`1st Round`, `Group Stage`...) also mapped

### UX (manual review)

- [x] Knockout: third-place match as a card under the final in the same column
      (final highlighted on top); label "Disputa de 3º lugar", not "bronze final"
- [x] Champion path: drop the "F" for the final; use V/E/D like the other rows
      (V when won on penalties)
- [x] Edition › Jogos: remove the "Súmula" button and "Confronto" link; make the
      row/score clickable to the match page; head-to-head only inside the match page
- [x] Match › timeline: substitutions on two lines with arrows (→ in, ← out);
      goals with assist on two lines (ball icon for the scorer, boot icon for the
      assister; use the icon library already in use)
- [x] Match › lineup: keep the team colour on the dot and add a card icon next
      to the name (yellow, red; two yellows when sent off for a second yellow, plus
      a red for a straight red); sent-off players get a disabled look; the timeline
      keeps the red card
- [x] Head-to-head: "goleada" rule = margin ≥ 3 and winner scored ≥ 4 (3–0 is not,
      4–1 is); only label "Maior goleada" when it holds
- [x] Head-to-head: same colour per team on the header and on the comparison bars
      (today black/blue vs blue/yellow). One fixed colour per team, not derived from
      the flag; the match kit is no use since this is historical data
- [x] Replace the J/V/E/D/GP legend with a tooltip on each abbreviation
- [x] Competition page: remove "show previous editions" and list all of them
- [x] Edition › Artilharia: rename to "Estatísticas de jogadores"; the "Gols" tab
      becomes "Artilharia"; keep Assistências, Finalizações, Cartões, Defesas
- [x] Stadium images come from Wikipedia: store them on our side (local storage
      served by the API, a home-made CDN, no S3 dependency). `make stadium-images`
      (`backend/cmd/stadium-images`) downloads every `stadium_metadata.photo_url` into
      `backend/data/stadiums` (`STADIUM_IMAGES_DIR`); the API serves
      `/api/stadiums/{id}/photo`. Run it once per environment
- [x] Stadium detail page (clickable from Estádios): map from the coordinates (OpenStreetMap embed), plus the matches and editions it hosted
      (`GET /api/stadiums/{id}`, `frontend/src/pages/Stadium.tsx`)

### New screens and features (manual review)

- [x] Nav "Edições": `/editions` lists every edition of every competition (newest first,
      grouped by competition) from `ListCompetitions` + `ListSeasons`; designed in Paper
      (desktop screen 13, mobile M4), `frontend/src/pages/Editions.tsx`
- [x] Nav "Times": `/teams` lists every team that played a World Cup (filter by
      confederation and name, sort by participations/titles/name) and `/teams/:id` breaks
      the team down by edition (campaign, W/D/L, goals, points). Designed in Paper
      (desktop 14 and 15, mobile M5 and M6). `GET /api/teams/summaries?competition_id=` and
      `GET /api/teams/{id}/history?competition_id=` (`ListTeamSummaries`, `GetTeamHistory`
      over `match`: a shootout win counts as a draw, points are 3/1/0, the campaign is the
      furthest stage played). Women's/youth teams are out because the competition is
      required. FIFA splits some teams in two (West Germany, Germany), so they show up
      as separate rows
- [x] Nav "Jogadores": `/players` lists the repeat winners ("Mais premiados") and the winners
      per award (Chuteira de Ouro, Bola de Ouro, Luva de Ouro, Melhor Jovem), with a name
      search; `/players/:id` shows the player's awards. Source: FIFA's
      `/award/season/{id}?count=100`, stored in `season_award` (one row per winner, so the
      1962 Golden Boot has six) by `FetchSeasonAwards` on `MATCHES_FETCHED`. Routes:
      `GET /api/players/awards`, `/api/players/search?q=` (2+ characters, 20 results),
      `/api/players/{id}` and `/api/seasons/{id}/awards`. FIFA gaps, no fallback: no Golden
      Ball before 1978, no Golden Glove before 2010 (Yashin), no Young Player in 2022 and
      2026, and 2022 has no silver/bronze awards. `BYP` and `YBG` are the same Young Player
      award. Existing databases: apply `season_award` from `01_schema.sql` and re-run the
      producer. Designed in Paper (desktop 16 and 17, mobile M7); photo, position and age
      wait for the secondary source item
- [x] ⌘K search: includes teams and players. Players come from the existing
      `GET /api/players/search?q=` (debounced, 2+ characters); teams are filtered on
      the client from `/api/teams/summaries` by their PT-BR names ("Alemanha"), so no
      new endpoint was needed
- [x] Load competitions with a defined schedule (e.g. Women's World Cup 2027,
      season `289120`): ready, not yet enabled. FIFA already publishes all 64
      matches (`MatchStatus 1`, null scores, null `Home`/`Away` in the knockout
      and playoff slots, `PlaceHolderA/B`, standings with a non-numeric `IdTeam`
      such as `"A4 - PO 1 (AUT/SLV)"`). No fixtures table: fixtures are `match`
      rows with nullable team/score columns (see AGENTS.md for the `ALTER`).
      `Backfill` skips upcoming seasons unless `INGEST_INCLUDE_UPCOMING=true`
      (`usecase.WithUpcoming`); `MATCH_SAVED` is only published for matches that
      are neither `ToBePlayed` nor `Live`; `GET /api/seasons/{id}/matches?status=ToBePlayed`
      lists fixtures; counts only see played matches; `SeasonSummary.upcoming`
      drives the "Em breve" badge and keeps "Mais recente" on the latest started
      edition; the edition overview lists "Próximos jogos". Enabling it is a
      separate step: set the flag on `cmd/worker`, apply the `match` `ALTER`
      to the database, re-run the producer for competition `103`, then check
      `failed_event` is empty. Past editions render unchanged (all `Played`).
- [ ] Pool ("bolão") support on top of the fixtures: head-to-head history already
      exists (`ListHeadToHeadMatches`); win probability is still pending, as a new
      read usecase over `ListTeamMatchResults` (win rate, goals, recency) with no
      new schema. FIFA's `fifarankings/rankings/byCountry/{idCountry}` is a
      possible extra input but needs a schema; whether it is worth it is #55.
      Per-user guesses need their own entity and are out of scope
