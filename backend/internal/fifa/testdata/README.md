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
| `timeline_final_2022.json` | `/timelines/400128145` | `Event` filtered to types 0, 1, 6, 7, 8, 26, 34, 39, 40, 41, 43, 46, 51, 60, 65, plus the 2 events after each assist (`1`) | 24 K |
| `timeline_2026.json` | `/timelines/400021543` | `Event` filtered to types 0, 1, 6, 7, 8, 26, 34, 39, 40, 41, 43, 46, 51, 60, 65, plus the 2 events after each assist (`1`) | 8 K |
| `timeline_post.json` | `/timelines/400128132` | `Event` filtered to types 0, 1, 6, 7, 8, 26, 34, 39, 40, 41, 43, 46, 51, 60, 65, plus the 2 events after each assist (`1`) | 20 K |
| `timeline_own_goal.json` | `/timelines/400235479` | `Event` filtered to types 0, 1, 6, 7, 8, 26, 34, 39, 40, 41, 43, 46, 51, 60, 65, plus the 2 events after each assist (`1`) | 8 K |
| `timeline_1990.json` | `/timelines/103` | None | 12 K |
| `standings.json` | `/standings/season/255711/stage/285063` | `Results` filtered to Group C (4 of 32 teams) | 10 K |
| `qualified_teams_289120.json` | `/teamsqualified/season/289120` | `Results[:3]` (3 of 29 teams) | 1 K |
| `standings_third_285023.json` | `/groupstanding/third/285023` | `Results[0]`, `[7]`, `[8]` (ranks 1, 8 and 9: the last qualified and the first eliminated) | 6 K |
| `broadcasts_285023_BRA.json` | `/watch/season/285023/BRA` | `Matches` kept to the opener (`400021443`, first 3 `Sources`) and the final (`400021543`, all 6); the opener's first `Url` keeps its leading space and the final's GETV `Url` its trailing tab | 3 K |
| `broadcasts_null.json` | `/watch/season/289120/BRA` | None (what an edition or country with nothing answers: `null`) | 5 B |
| `player_58666.json` | `/players/58666` | None (Poland 1938, absent from the squads endpoint: zero weight/height, null pictures) | 1 K |
| `player_null.json` | `/players/999999999` | None (what an unknown player answers: 200 with a bare `null`) | 4 B |
| `season_players_255711.json` | `/players/seasons/255711?count=1000` | `Results[:3]` (3 of 831); all 3 have a `PlayerPicture`; captured 2026-12-14 | 5 K |
| `season_players_254645.json` | `/players/seasons/254645?count=1000` | `Results[:2]` (2 of 736), Russia 2018: `PlayerPicture` is `{Id: null, PictureUrl: null}`; captured 2026-12-14 | 3 K |
| `coaches_255711.json` | `/coaches/season/255711?count=500` | `Results` filtered to the team of the first entry (2 of 117): an assistant (`Role` 1) and the manager (`Role` 0) | 1 K |
| `empty_results.json` | `/groupstanding/third/255711` | None (what an edition without the ranking answers) | 15 B |
| `top_scorers.json` | `/topseasonplayerstatistics/season/255711/topscorers` | `PlayerStatsList` trimmed to the first 3 of 117 | 2 K |
| `season_bracket.json` | `/seasonbracket/season/255711` | last stage of each of `KnockoutStages`/`GroupsStages`, one match each, `Groups` emptied; `Winner` (Argentina) untouched | 4 K |
| `season_bracket_open.json` | `/seasonbracket/season/255711` | `Winner` set to `null` and both stage lists emptied, standing in for a season without a winner | 1 K |
| `awards_255711.json` | `/award/season/255711?count=100` | only `AGB`, `FFP`, `GGA`, `AGS`, `1ST`; `Winners[:6]`; names, descriptions and `AdditionalInfo` emptied | 4 K |
| `awards_21.json` | `/award/season/21?count=100` | only `BYP`, `AGS`, `1ST`; `Winners[:6]` (the 1962 Golden Boot has six winners); names and `AdditionalInfo` emptied | 9 K |
| `matches_upcoming.json` | `/calendar/matches?idSeason=289120` | Women's World Cup 2027 (competition `103`): results `[0, 3, 15, 48, 63]` of 64 (both teams known, only `Home`, only `Away`, neither); captured 2026-12-12 | 15 K |
| `standings_upcoming.json` | `/standings/season/289120/stage/289127` | `Results` filtered to Group A, which includes the playoff slot `"A4 - PO 1 (AUT/SLV)"` in `IdTeam`; captured 2026-12-12 | 9 K |

## Notes

- **Do not strip unmapped fields.** Fields like `PictureUrl`, `Properties`, and `MediaContent` are preserved as-is — they're the whole point of keeping real samples for future endpoint work.
- All JSON is pretty-printed for human-readable diffs.
- Squads fixture captures 3 teams × 10 players, which covers all four `Position` enum values while keeping the file small. Squads nest (48 teams × 26 players), so the flat cap of 10 used elsewhere would give 226 KB. The swapped variant, 10 teams × 3 players, is bigger (96 KB vs 66 KB) and worse: only the deeper player list reaches a Forward, so it misses `Position` 3.
- Confederations fixture trims only the `Organisation` bloat (unmapped array, ~3.5 KB per entry) while preserving the full association list per confederation.
- Referees use season `255711` (Qatar 2022) because the 2026 season returns an empty referee list — that's correct API behavior, not a bug.
- `matches.json` is not a straight page of `Results`: it's the first 7 group-stage results (unedited, same order the API returns) followed by 3 real knockout-stage results fetched separately and appended, so the fixture stays at 10 entries while covering group play (index 0-6, including a draw at index 2), a penalty shootout (index 7), extra time (index 8), and a not-yet-played match (index 9). The plain `count=50` default page never reaches the knockout rounds because the season's 104 matches are ordered chronologically and the group stage alone exceeds 50.
- `match_details_own_goal.json` (captured 2026-07-18, separately from the rest) covers the own-goal case: Argentina beat Australia 2-1 in the Qatar 2022 Round of 16, and Australia's goal (`AwayTeam.Goals[0]`, `Type: 3`) is an own goal by Enzo Fernandez — an Argentina player (`HomeTeam`'s roster, team `43922`) — but the `Goal.IdTeam` on that entry is `43922` too, i.e. the *scorer's own team*, not `43976` (Australia), the team actually credited with the goal via which array it's nested under. `Goal.IdTeam` and the array it lives in disagree by design for own goals; see `football.MatchGoalDetails.TeamID` / `entity.MatchGoal.PlayerTeamID`.
- The `timeline_*.json` fixtures (captured 2026-12-06) cover what `MatchTimelineResponse.ToDomain` reads: penalties and assists. `timeline_final_2022.json` is the Qatar 2022 final (penalties in play, a shootout with a saved kick `60` and one off target `65`, assists in the 2022 shape, where the assist event's `IdSubPlayer` is the scorer). `timeline_2026.json` is the 2026 final, whose assist event has `IdSubPlayer: null` and a shot (`12`) between it and the goal, which instead names the assister in its own `IdSubPlayer`. `timeline_post.json` (JPN–CRO, Qatar 2022 Round of 16) has a shootout kick off the post (`51`). `timeline_own_goal.json` (CAN–MAR) has an own goal (`34`). `timeline_1990.json` (match `103`, ENG–CMR 1990) is untrimmed: penalties with no goalkeeper (`IdSubPlayer: null`) and no assists at all.
- `head_to_head_international.json` (captured 2026-12-22) has 3 of the 106 matches of `/internationalMatches/headtohead/43922/43924/matches?includeInheritance=true&language=pt`: one with a numeric `IdMatch`, one decided on penalties and one with a null `IdMatch`.

## fdh-api fixtures

Captured 2026-12-13 from `https://fdh-api.fifa.com/v1` (undocumented, see `docs/fdh-api.md`), unedited apart from the trim rule and compacted JSON.

| File | Endpoint | Trim Rule |
|------|----------|-----------|
| `fdh_match_teams_2022.json` | `/stats/match/128083/teams.json` (2022 final) | None: keys `-1`, `43922`, `43946`; 110 metrics per team |
| `fdh_match_teams_2026.json` | `/stats/match/151710/teams.json` (2026 final) | None: 141 metrics per team |
| `fdh_match_players_2026.json` | `/stats/match/151710/players.json` | First 3 of 52 players |
| `fdh_powerranking_match_2026.json` | `/powerranking/match/151710.json` | `outfieldPlayers[:2]`, `goalkeepers[:1]` |

`/powerranking/match/128083.json` (the 2022 final) answers `404`, which the client reads as "no data".
