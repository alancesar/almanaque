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

| File                  | Endpoint                             | Trim Rule                               | Size  |
|-----------------------|--------------------------------------|-----------------------------------------|-------|
| `competition.json`    | `/competitions/17`                   | None                                    | 382 B |
| `season.json`         | `/seasons/285023`                    | None                                    | 1.5 K |
| `team.json`           | `/teams/1884426`                     | None                                    | 955 B |
| `country.json`        | `/countries/BRA`                     | None                                    | 302 B |
| `city.json`           | `/cities/id/400256355`               | None                                    | 308 B |
| `stages.json`         | `/stages?idSeason=285023`            | None (7 ≤ 10)                           | 4.0 K |
| `groups.json`         | `/competitiongroups?idSeason=285023` | `Results[:10]`                          | 6.9 K |
| `stadiums.json`       | `/stadiums/season/285023`            | `Results[:10]`                          | 7.9 K |
| `referees.json`       | `/seasonreferees/season/255711`      | `Results[:10]`                          | 6.2 K |
| `confederations.json` | `/confederations`                    | `Organisation[:3]` per entry            | 22 K  |
| `squads.json`         | `/teams/squads/all/17/285023`        | `Results[:3]`, `Players[:10]` per squad | 66 K  |

## Notes

- **Do not strip unmapped fields.** Fields like `PictureUrl`, `Properties`, and `MediaContent` are preserved as-is — they're the whole point of keeping real samples for future endpoint work.
- All JSON is pretty-printed for human-readable diffs.
- Squads fixture captures 3 teams × 10 players, which covers all four `Position` enum values while keeping the file small.
- Confederations fixture trims only the `Organisation` bloat (unmapped array, ~3.5 KB per entry) while preserving the full association list per confederation.
- Referees use season `255711` (Qatar 2022) because the 2026 season returns an empty referee list — that's correct API behavior, not a bug.
