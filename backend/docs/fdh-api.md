# FIFA FDH API (`fdh-api.fifa.com/v1`)

Reference notes for FIFA's undocumented advanced-statistics and power-ranking
API (`https://fdh-api.fifa.com/v1`), consumed by `fifa.FDHClient` in
`internal/fifa/fdh.go`. Verified live on **2026-12-13** against the 2026 World
Cup final (`IdMatch` `400021543`, `IdIFES` `151710`, season `285023`) and the
2022 final (`400128145`, `IdIFES` `128083`, season `255711`).

Nothing here requires authentication, and there is **no official documentation**
— every route and payload quirk below was found by inspecting FIFA's site bundle
and live responses. For FIFA's main Swagger-backed API (`api.fifa.com/api/v3`),
see [`fifa-api.md`](fifa-api.md).

---

## How it was found

The page `https://www.fifa.com/en/match-centre/match/17/285023/289292/400021543`
is a React app that loads the statistics at runtime. The bundle
(`/static/js/main.*.js` and the chunks in `/static/js/*.chunk.js`) defines an
`axios` client with `baseURL = https://fdh-api.fifa.com/v1` and six functions,
which are all the routes the site uses:

## Routes

| Route | `{id}` | Content |
|---|---|---|
| `GET /stats/match/{id}/teams.json` | **match `IdIFES`** | 141 metrics per team in 2026 (110 in 2022) |
| `GET /stats/match/{id}/players.json` | match `IdIFES` | 112 metrics per player in 2026 (87 in 2022); 52 players in the 2026 final |
| `GET /stats/season/{idSeason}/teams.json` | `IdSeason` | 141 metrics per team, every team of the season in one call (48 in 2026, 269 KB) |
| `GET /stats/season/{idSeason}/team/{idTeam}.json` | `IdSeason`, `IdTeam` | 141 metrics for one team |
| `GET /stats/season/{idSeason}/players.json` | `IdSeason` | 115 metrics per player, every player of the season (1,259 players, 5.2 MB in 2026; 2.2 MB in 2022) |
| `GET /powerranking/match/{id}.json` | match `IdIFES` | Performance ranking of the match |
| `GET /powerranking/season/{idSeason}.json` | `IdSeason` | Performance ranking of the season; only exists for `285023` (404 for `255711` and `17`) |

`/stats/season/{idSeason}/teams.json` is **not** in the bundle: it was found in
the `DATA_SOURCES.md` of the `Jwuthri/WorldCup2026` repository and confirmed
live.

---

## Identifiers and cross-source join (`IdIFES`)

Using `api.fifa.com`'s `IdMatch` (`400021543`) on match routes returns `404`.
The match key here is **`IdIFES`**, which comes from `Properties.IdIFES` of
`GET /api/v3/live/football/{idMatch}` and `GET /api/v3/calendar/matches`
(`{"IdIFES": "151710"}`, see [`fifa-api.md`](fifa-api.md)) and is stored in
`match.ifes_id`.

| ID | Origin | Use in `fdh-api` |
|---|---|---|
| `IdIFES` | `Properties.IdIFES` of `api.fifa.com` (`live/football` and `calendar/matches`; both give the same value, checked on the 2026 and 2022 finals) | Match key (`{id}` on `/stats/match/...` and `/powerranking/match/...`) |
| `IdSeason` | `api.fifa.com` | Same numeric ID (`285023`, `255711`) |
| `IdTeam` / `IdPlayer` | `api.fifa.com` | Same numeric IDs (`43969` = Spain, `229397` = Messi); `-1` is a non-team entry |
| `playerPicture.pictureUrl` | `powerranking` (same asset host as `api.fifa.com`) | Photo at `digitalhub.fifa.com/transform/{uuid}/{Name}_{id}` |

---

## Response format

`stats/*.json` is an object indexed by team ID or player ID, and each value is a
list of `[name, value, isPostMatch]` triples:

```json
{
  "43969": [
    ["Assists", 1, true],
    ["AttemptAtGoal", 20, true],
    ["Possession", 0.6016786694526672, true]
  ]
}
```

- The `name` is text. The set of names can grow without notice, so ingestion
  treats an unknown name as data, not as an error.
- `Possession` on match routes is a **fraction** (0.60 = 60%), unlike the
  percentage in `api.fifa.com` (season `Possession` is already a percentage,
  e.g. `57.9`). On the 2022 final, `fdh-api` also disagrees with `api.fifa.com`
  (`0.465` ARG / `0.406` FRA / `0.129` key `-1` vs. `51.88` / `48.12`), so the
  match page uses one source per match, never both (see the comparison in
  [`fifa-api.md`](fifa-api.md)).
- The third element, `isPostMatch`, was `true` in every sample seen. Its exact
  meaning was not confirmed and it is not stored.
- In `match/teams.json` and `season/teams.json` the set of names is the same
  (141 in 2026). In `match/players.json` there are 112, a subset of the team
  ones.

`powerranking/match/{id}.json` returns `competitionId`, `matchId`, `period`,
`fullTime`, `messageTimeUtc`, `outfieldPlayers` and `goalkeepers`. Each player:

```
teamId, teamName[], teamFlag, playerId, playerName[], playerPicture{id, pictureUrl},
attackingScore, defensiveScore, creativityScore,
attackingRank, defensiveRank, creativityRank,
attackingRankChange, defensiveRankChange, creativityRankChange,
attackingRankWithinTeam, defensiveRankWithinTeam, creativityRankWithinTeam
```

`powerranking/season/{id}.json` has `competitionId`, `nMatches`,
`competitionStage`, `messageTimeUtc`, `outfieldPlayers`, `goalkeepers` and
`tournamentHistory` (202 outfield players and 28 goalkeepers in 2026). Names
(`teamName`, `playerName`) come in 12 languages, as `[{locale, description}]`.

---

## Metrics per team (141, 2026 edition)

Names verified in `/stats/match/151710/teams.json` and in
`/stats/season/285023/teams.json`. None of them is in the `api.fifa.com`
swagger. In 2022 the set is smaller (110); see the next section.

```
Assists, AttemptAtGoal, AttemptAtGoalAgainst, AttemptAtGoalAgainstOnTarget, AttemptAtGoalBlocked,
AttemptAtGoalFromBallProgression, AttemptAtGoalFromCorner, AttemptAtGoalFromCross,
AttemptAtGoalFromFreeKicks, AttemptAtGoalFromOther, AttemptAtGoalFromPass, AttemptAtGoalFromPenalty,
AttemptAtGoalFromRebound, AttemptAtGoalInsideThePenaltyArea,
AttemptAtGoalInsideThePenaltyAreaOnTarget, AttemptAtGoalOffTarget, AttemptAtGoalOnTarget,
AttemptAtGoalOutsideThePenaltyArea, AttemptAtGoalOutsideThePenaltyAreaOnTarget,
AttemptedBallProgressions, AttemptedSwitchesOfPlay, AvgSpeed, BallRecoveryTime, CleanSheets,
CompletedBallProgressions, CompletedSwitchesOfPlay, Corners, Crosses, CrossesCompleted,
DefensivePressuresApplied, DirectDefensivePressuresApplied, DirectFreeKicks, DirectRedCards,
DistanceHighSpeedRunning, DistanceHighSpeedSprinting, DistanceJogging, DistanceLowSpeedSprinting,
DistanceWalking, DistributionsCompletedUnderPressure, DistributionsUnderPressure,
FinalThirdEntriesReceptionCentralChannel, FinalThirdEntriesReceptionInsideLeftChannel,
FinalThirdEntriesReceptionInsideRightChannel, FinalThirdEntriesReceptionLeftChannel,
FinalThirdEntriesReceptionRightChannel, FinalThirdPitchControl, ForcedTurnovers, FoulsAgainst,
FoulsFor, FreeKicks, GoalKicks, GoalkeeperDefensiveActionsInsidePenaltyArea,
GoalkeeperDefensiveActionsOutsidePenaltyArea, GoalkeeperSavePercentage, GoalkeeperSaves,
GoalkeeperSavesOnTarget, Goals, GoalsConceded, GoalsFromDirectFreeKicks, GoalsInsideThePenaltyArea,
GoalsOutsideThePenaltyArea, HeadedAttemptAtGoal, IndirectFreeKicks, IndirectRedCards,
LinebreaksAttempted, LinebreaksAttemptedAllLines, LinebreaksAttemptedAttackingAndMidfieldLine,
LinebreaksAttemptedAttackingLine, LinebreaksAttemptedAttackingLineCompleted,
LinebreaksAttemptedAttackingLineCompletedOnly, LinebreaksAttemptedAttackingLineOnly,
LinebreaksAttemptedCompleted, LinebreaksAttemptedDefensiveLine,
LinebreaksAttemptedDefensiveLineCompleted, LinebreaksAttemptedDefensiveLineCompletedOnly,
LinebreaksAttemptedDefensiveLineOnly, LinebreaksAttemptedMidfieldAndDefensiveLine,
LinebreaksAttemptedMidfieldLine, LinebreaksAttemptedMidfieldLineCompleted,
LinebreaksAttemptedMidfieldLineCompletedOnly, LinebreaksAttemptedMidfieldLineOnly,
LinebreaksAttemptedUnderPressure, LinebreaksCompletedAllLines,
LinebreaksCompletedAttackingAndMidfieldLine, LinebreaksCompletedMidfieldAndDefensiveLine,
LinebreaksCompletedUnderPressure, MatchesPlayed, NumberOfInvolvements, NumberOfPossessionSequences,
NumberOfShotEndingSequences, OffersToReceiveInBehind, OffersToReceiveInBetween,
OffersToReceiveInFront, OffersToReceiveInside, OffersToReceiveOutside, OffersToReceiveTotal,
Offsides, OwnGoals, Passes, PassesCompleted, Penalties, PenaltiesScored,
PhaseAggregateAttackingTransition, PhaseAggregateBuildUpOpposed, PhaseAggregateBuildUpUnopposed,
PhaseAggregateCounterPress, PhaseAggregateCounterattack, PhaseAggregateDefensiveTransition,
PhaseAggregateFinalThird, PhaseAggregateHighBlock, PhaseAggregateHighPress, PhaseAggregateLongBall,
PhaseAggregateLowBlock, PhaseAggregateLowPress, PhaseAggregateMidBlock, PhaseAggregateMidPress,
PhaseAggregateProgression, PhaseAggregateRecovery, PhaseAggregateSetPieces, PitchControl,
Possession, ReceivedOffersToReceive, ReceptionsBetweenMidfieldAndDefensiveLine, ReceptionsInBehind,
ReceptionsUnderDirectPressure, ReceptionsUnderIndirectPressure, ReceptionsUnderNoPressure,
ReceptionsUnderPressure, RedCards, SpeedRuns, Sprints, SubstitutionsIn, SubstitutionsOut,
TakeOnsCompleted, Threat, ThrowIns, TimePlayed, TopSpeed, TotalDistance, XG, YellowCards
```

Useful families: `AttemptAtGoal*` (shots by origin and area), `Linebreaks*`
(line-breaking passes), `Phase*` (phases of play: high/mid/low block, pressing,
counterattack, transition), `Distance*` and `Sprints` (physical), `XG`,
`Threat`, `PitchControl`, `ForcedTurnovers`, `BallRecoveryTime`.

---

## Edition differences and project ingestion

The numbers above (141 per team, 112 per player) hold for **2026**. Comparing
the 2022 final (`IdIFES` `128083`) with the 2026 final (`151710`):

| | 2022 final | 2026 final |
|---|---|---|
| Distinct metrics per team | 110 | 141 |
| Distinct metrics per player | 87 | 112 |
| `XG` | does not exist | exists |
| `TotalDistance` | exists | exists |
| Keys of `teams.json` | `-1`, `43922`, `43946` | `43969`, `43922` |

- 33 names exist only in 2026 (for example `AttemptAtGoalFromCorner`,
  `AttemptAtGoalFromCross`, `AvgSpeed`, `BallRecoveryTime`, `CleanSheets`,
  `DirectRedCards`). Only 2 exist only in 2022 (`GoalkeeperGoalPreventions`,
  `GoalsConcededFromAttemptAtGoalAgainst`).
- In 2022 the `-1` team has a single metric, `Possession` (0.129). It looks like
  the contested possession, with no owner. Not confirmed.
- Not every edition carries every season-level metric (checked on
  `/stats/season/{id}/teams.json`, issue #86): the 2026 World Cup (`285023`) has
  the `PhaseAggregate*`, `Linebreaks*`, `Threat`, `PitchControl` and `Sprints`
  families, while the 2022 one (`255711`, 94 names) only has
  `DistanceHighSpeedRunning`, `DistanceHighSpeedSprinting` and `ForcedTurnovers`
  of the profile metrics. `PitchControl` is an average (55.25), not a total; the
  unit of `PhaseAggregate*` and `Threat` is not documented.
- **Storage and ingestion**: a fixed set of columns cannot be assumed, so the
  project stores metrics by `(name, value)` in `match_team_stat`,
  `match_player_stat`, `season_team_stat`, `season_player_stat`, plus
  `match_power_ranking` and `season_power_ranking` (mapping `-1` to team `0`).
  Ingestion reads `match.ifes_id` (populated from `Properties.IdIFES` during
  `FetchMatches`) across four tracked steps — one for the season and three for
  matches (team statistics, player statistics, and power ranking; originally two
  steps in issue #82, see [`ingestion-pipeline.md`](ingestion-pipeline.md),
  "Handlers 8e and 8f").

---

## What other projects observed

Read from the code of the five most popular repositories that use the `fdh-api`:

- **`estiens/world_cup_json`** (`app/models/json_stat.rb`): guesses the `IdIFES`
  (`128020 + match number`) and probes from -20 to +20 until the response has
  the teams, because the number is not exact. Today it is enough to read
  `Properties.IdIFES`. That code also indexed `teams.json` by the **3-letter
  FIFA code** (`ARG`), and today the key is the numeric `IdTeam`: the format
  changed since 2022/2023, which confirms the API is not stable. It also mapped
  `LinebreaksCompletedAllLines` as "tackles" (the `Tackles` metric does not
  exist), a questionable translation.
- **`tonyelhabr/sports_viz`**: uses `stats/match/{IdIFES}/players.json` for the
  2023 Women's World Cup (season `285026`) and the U20 World Cup (season
  `284700`), so the route works for other competitions. It notes that the
  `IdMatch` "won't join with the match stats" and that the `IdIFES` does. In a
  U20 match (`137442`) it saw **duplicated** records of the same metric for the
  same player (`TotalDistance`) and resolved it by keeping the largest value. I
  **did not reproduce duplicates** in the 2022 and 2026 finals (0 repeated
  pairs), but ingestion tolerates them by keeping the largest value. It uses
  `TimePlayed` to normalise per 90 minutes.
- **`Bustami/efi-fifa-data-wc-2026`**: walks the matches by `IdIFES` with
  `Sys.sleep(2)` between calls (caution about request rate, no known limit).
- **`stiles/notebooks`** (2022 World Cup): reads `season/255711/team/{id}.json`
  with `pd.read_json`, which yields 3 columns, those of the
  `[name, value, isPostMatch]` triple; it drops the third.
- **`liverday/world-cup-api`**: only creates an `axios` client with the
  `fdh-api` as base (`statsApi`), with no routes, so it adds no information.

---

## Server behaviour

- Static host behind Akamai, with `Access-Control-Allow-Origin: *`.
- `Cache-Control: max-age=10`: data refreshes in near real time during a match.
- Any nonexistent path returns `404` with a 10–11 byte body (`Not found`). The
  root and `/v1` too.
- No documentation: `/swagger`, `/swagger.json`, `/openapi.json`, `/docs`,
  `/api-docs`, `/health`, `/robots.txt`, `/sitemap.xml` and
  `/.well-known/security.txt` return `404`.

## Risks

- **Undocumented** API: it can change without notice.
- It was not checked whether FIFA's terms allow using it outside the official
  site. The ingestion is polite (one request at a time per step,
  `FDH_REQUEST_DELAY` apart, stored matches never fetched again), but that
  question is still open.
- The format was confirmed only for the editions and matches cited at the top.

---

## Other unverified hosts and third-party sources

Other hosts seen while inspecting FIFA's website or cited in
`Jwuthri/WorldCup2026`'s `DATA_SOURCES.md`. **Not tested** — included only as a
starting point:

- `cxm-api.fifa.com/fifaplusweb/api` — FIFA's site content API (`themePalette`),
  seen on the page alongside `fdh-api`; not tested.
- `365scores` (`webws.365scores.com`) — player rating, heatmap and xG per shot.
- `Sofascore` (`www.sofascore.com/api/v1`) — blocks curl by TLS fingerprint.
- Post-match PDF reports on the FIFA Training Centre.

---

## Reproducing

```bash
# 1. Fetch a match's IdIFES from api.fifa.com/api/v3
curl -s "https://api.fifa.com/api/v3/live/football/400021543?language=en" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['Properties']['IdIFES'])"

# 2. Team statistics for the match
curl -s https://fdh-api.fifa.com/v1/stats/match/151710/teams.json

# 3. Every team of the season
curl -s https://fdh-api.fifa.com/v1/stats/season/285023/teams.json

# 4. Performance ranking of the match
curl -s https://fdh-api.fifa.com/v1/powerranking/match/151710.json
```

## References

- Issue #54: team and player statistic types (source: `fdh-api`).
- `stiles/world-cup`: uses the `fdh-api` season routes
  (`/stats/season/{season}/team/{idTeam}.json` and `/players.json`).
- `Jwuthri/WorldCup2026` (`DATA_SOURCES.md`), `estiens/world_cup_json`,
  `tonyelhabr/sports_viz`, `bimbocant/world_cup_analyzr`,
  `Bustami/efi-fifa-data-wc-2026`: use the match routes with `IdIFES`.
- `stiles/notebooks` (2022 World Cup): uses the season routes.
  `liverday/world-cup-api` only defines the HTTP client, with no routes.
