# FIFA API Test Fixtures

Real, unedited FIFA API responses (`https://api.fifa.com/api/v3`) trimmed for size and checked into version control.

## Capture Details

- **Captured:** 2026-07-15
- **Source:** `https://api.fifa.com/api/v3`
- **Reference IDs:** 
  - Competition: `17` (FIFA World Cup)
  - Season 2026: `285023`
  - Season Qatar 2022: `255711` (referees only; 2026 has no officials assigned yet)
  - Country: `BRA` (Brazil - Palmeiras' country)
  - Team: `1884426` (Palmeiras - discovered via Gustavo Gomez)
  - City: `400256355` (Atlanta)

## Fixtures and Trim Rules

| File                  | Endpoint                             | Trim Rule                                                    | Size  |
|-----------------------|--------------------------------------|--------------------------------------------------------------|-------|
| `competition.json`    | `/competitions/17`                   | None                                                         | 382 B |
| `season.json`         | `/seasons/285023`                    | None                                                         | 1.5 K |
| `team.json`           | `/teams/1884426`                     | None                                                         | 955 B |
| `country.json`        | `/countries/BRA`                     | None                                                         | 302 B |
| `city.json`           | `/cities/id/400256355`               | None                                                         | 308 B |
| `stages.json`         | `/stages?idSeason=285023`            | None (7 ≤ 10)                                                | 4.0 K |
| `groups.json`         | `/competitiongroups?idSeason=285023` | `Results[:10]`                                               | 6.9 K |
| `stadiums.json`       | `/stadiums/season/285023`            | `Results[:10]`                                               | 7.9 K |
| `referees.json`       | `/seasonreferees/season/255711`      | `Results[:10]`                                               | 6.2 K |
| `confederations.json` | `/confederations`                    | `Organisation[:3]` per entry                                 | 22 K  |
| `squads.json`         | `/teams/squads/all/17/285023`        | `Results[:3]`, `Players[:10]` per squad                      | 66 K  |
| `matches.json`        | `/calendar/matches?idSeason=285023`  | First 7 group-stage results + 3 hand-picked knockout results | 47 K  |
| `stats.json`          | `/competitionstatistics/competition/17` | `SeasonStats[:10]`                                           | 6.1 K |
| `match_details_own_goal.json` | `/live/football/400128131`     | `Coaches[:2]`, `Players[:2]`, `Substitutions[:1]` per team    | 11 K  |

## Notes

- **Do not strip unmapped fields.** Fields like `PictureUrl`, `Properties`, and `MediaContent` are preserved as-is — they're the whole point of keeping real samples for future endpoint work.
- All JSON is pretty-printed for human-readable diffs.
- Squads fixture captures 3 teams × 10 players, which covers all four `Position` enum values while keeping the file small.
- Confederations fixture trims only the `Organisation` bloat (unmapped array, ~3.5 KB per entry) while preserving the full association list per confederation.
- Referees use season `255711` (Qatar 2022) because the 2026 season returns an empty referee list — that's correct API behavior, not a bug.
- `matches.json` is not a straight page of `Results`: it's the first 7 group-stage results (unedited, same order the API returns) followed by 3 real knockout-stage results fetched separately and appended, so the fixture stays at 10 entries while covering group play (index 0-6, including a draw at index 2), a penalty shootout (index 7), extra time (index 8), and a not-yet-played match (index 9). The plain `count=50` default page never reaches the knockout rounds because the season's 104 matches are ordered chronologically and the group stage alone exceeds 50 — see `docs/match-open-questions.md`.
- `match_details_own_goal.json` (captured 2026-07-18, separately from the rest) covers the own-goal case: Argentina beat Australia 2-1 in the Qatar 2022 Round of 16, and Australia's goal (`AwayTeam.Goals[0]`, `Type: 3`) is an own goal by Enzo Fernandez — an Argentina player (`HomeTeam`'s roster, team `43922`) — but the `Goal.IdTeam` on that entry is `43922` too, i.e. the *scorer's own team*, not `43976` (Australia), the team actually credited with the goal via which array it's nested under. `Goal.IdTeam` and the array it lives in disagree by design for own goals; see `football.MatchGoalDetails.TeamID` / `entity.MatchGoal.PlayerTeamID`.
