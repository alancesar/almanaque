# FIFA Public API (`api.fifa.com/api/v3`)

Reference notes for FIFA's public API (`https://api.fifa.com/api/v3`), consumed
by `fifa.Client` in `internal/fifa`: live-verified routes, payload quirks, and
where reality diverges from the official swagger. Verified live on
**2026-12-13** (with flags and ball possession checked on **2026-12-14**)
against the 2026 World Cup final (`IdMatch` `400021543`, `IdIFES` `151710`,
season `285023`) and the 2022 final (`400128145`, season `255711`).

Nothing here requires authentication.

- **Official swagger**: `https://api.fifa.com/ApiFdcpSwagger/docs/v1` (UI:
  `https://api.fifa.com/ApiFdcpSwagger/ui/index`), copied locally to
  [`swagger_v1.json`](swagger_v1.json). The project's rules for adding endpoints
  are in `AGENTS.md` ("Adding an Endpoint"): the swagger diverges from reality,
  nullable fields especially, so every new route is checked live.
- **Advanced match and season statistics**: FIFA's match-centre analytics
  (xG, distances, linebreaks, phases, power rankings) do **not** come from this
  host — they live on the separate, undocumented `fdh-api.fifa.com/v1`,
  documented in [`fdh-api.md`](fdh-api.md).

Every route of the swagger the project needs is used (`/watch` and the flags
below were the last ones). `/picture/flags-{format}-{size}/{ABBR}` is **not** in
the swagger; it shows up in the `teamFlag` field of the `powerranking`
responses (see [`fdh-api.md`](fdh-api.md)), with the `{format}` and `{size}`
parameters left unfilled.

---

## Endpoints and live-verified behaviour

### `/picture/flags-{format}-{size}/{ABBR}` (used, by the frontend)

Checked live on 2026-12-14 against the 235 codes of `/countries`. Only the
format `sq` answers an image (a PNG with a 3:2 flag, whatever the name says):
size 1 is 42x28, 2 is 70x46, 3 is 150x100 and 4 is 250x167. `1x1`, `4x3` and
`3x2` answer `200` with an **empty body**, for every size and code, so a status
check is not enough. `sq-2` carries data for 234 of the 235 codes (the exception
is `VDR`, North Vietnam), the extinct countries `SCG` (Serbia and Montenegro)
and `TCH`/`URS`/`YUG`/`GDR` included. The frontend's flagcdn table maps only 88
codes, so 147 codes (Finland, Iceland, Thailand, Venezuela, the Serbia and
Montenegro of 2006...) used to render an empty box. The frontend now resolves a
flag as the bundled SVG of an extinct country, then flagcdn, then this route
(`sq-2` up to 80 px, `sq-4` above it), and a neutral box only when none has one.
The responses carry `Access-Control-Allow-Origin: *` and
`Cache-Control: public, max-age=3600, s-maxage=2592000`.

### `/teamsqualified/season/{idSeason}` (used)

Lists the teams that have a place in a season, before any fixture names them
(Women's World Cup 2027, `289120`: 29 of 32; World Cup 2026: 48). A result has
`IdCompetition`, `IdSeason`, `IdStage` (always `null`), `IdTeam`, `IdCountry`,
`TeamName` (localized) and `TeamType`. It answers for finished seasons too (2022
lists its 32), but the project only needs it for upcoming ones. The step
`fetch_qualified_teams_on_matches_fetched` stores the teams missing from `team`
(through `GET /teams/{id}`) and links them in `season_qualified_team`, which the
edition's team list unions with the teams found in its matches.

### `/groupstanding/third/{idSeason}` (used)

The ranking of the third-placed teams of the groups, for the editions where the
best ones advance. Same lines as `/standings/season/{id}/stage/{id}` (so
`StandingResponse` decodes it), but `Position` is the **rank among the thirds**
(1 to 12), `IdGroup` says which group the team finished third in, and
`FairPlayCoefficient` is missing (the tie-break is `TeamConductScore`). The 2026
World Cup (`285023`) lists 12, ranks 1 to 8 `ConfirmedQualified` and 9 to 12
`Eliminated`; 2022 (`255711`) answers `{"Results":[]}` without an error. Stored
in `third_place_standing` (not in `standing`, whose `(stage_id, team_id)` key
already holds the group line), replaced whole on each run, and served by
`GET /api/seasons/{id}/third-place`.

### `/watch/season/{idSeason}/{idCountry}` (used)

Where to watch: the channels that show each match of a season in one country.
Ask it **per country**: `/watch/season/{idSeason}` without one answers all 85
countries in 8.6 MB and ignores every query filter (`idCountry`,
`countryCode`...), while `/watch/season/285023/BRA` is a single object of about
97 KB (`IdSeason`, `IdCompetition`, `IdCountry`, `IdCountryIso3166Alpha2`,
`CountryName`, `Matches[]`), not the paged envelope. A match has `IdMatch`,
`Date` and `Sources[]` with `IdChannel`, `Name`, `Logo`, `TvChannelUrl`,
`IOsUrl`, `AndroidUrl`, `Url` and `Language`; the final of 2026 lists Cazé TV,
Globoplay, GETV, TV Globo, sportv and SBT for Brazil. The URLs carry stray
whitespace (a leading space, a trailing tab), the same channel can appear once
per language, and an edition with no schedule (the Women's World Cup 2027,
`289120`) or a country with no coverage answers `200` with a bare `null`, never
a 404. The swagger also has `/watch/match/{idSeason}/{idMatch}/{idCountry}`,
`/watch/countries?idSeason=` and `/watch/channels?idCountry=`, unused.

Stored in `match_broadcast` for the countries of `broadcast_country` (edited in
the admin, `BRA` seeded), replaced per season and country on each fetch. The
step `fetch_broadcasts_on_matches_fetched` skips editions that have ended; the
admin's "Atualizar transmissões" run fetches any edition. Served by
`GET /api/matches/{id}/broadcasts?country=`.

### `/live/football/{idMatch}`: `Officials` and `OfficialityStatus` (#48)

`Officials` is stored in `match_official` by `FetchMatchDetails`, one row per
official with the job it did in that match (`OfficialType`, the
`football.OfficialType` enum; swagger `0=Unknow … 13=Timekeeper`). Checked on
all 64 matches of Qatar 2022 (`255711`): 9 officials every time, types
`1, 2, 3, 4, 5, 7, 8, 9, 10` (referee, two assistants, fourth official, VAR,
offside VAR, assistant VAR, support VAR, reserve assistant); `6`, `11`, `12` and
`13` never appear.

- `OfficialType` is not `football.RefereeRole`: the numbers coincide and the
  meanings do not (`4` is the fourth official here, a reserve referee there). Do
  not reuse one for the other.
- `OfficialId` is the `IdReferee` of `GET /seasonreferees/season/{id}` of the
  same season: all 576 officials of the 64 matches are in that season's 129
  referees. A comparison across different seasons finds nothing, which is how
  the first check wrongly concluded they did not join. It is not a foreign key,
  because the referees are a separate fetch.
- A referee's season `Role` is not the match's `OfficialType`: the same person
  can be the fourth official in one match and a VAR in another (`Role` 1 held
  the fourth official in 56 matches, `2` in 8, and `0` the VAR in 4). The
  per-match job is the one stored.
- `OfficialityStatus` is `1` (`MainEvents`) in every match, in `live/football`
  and in `calendar/matches` alike (64 of 64). `0` and `2` were never seen, so it
  carries no information and is not decoded or stored. Look at it again only if
  a live match shows another value.

### `/players/{idPlayer}` (used, as a fallback)

One player. The ingestion asks for it only when a match, a ranking or an award
references a player the squads endpoint omitted (`58666`, Szerfke, Poland 1938:
`Weight` and `Height` `0.0`, `BirthDate` filled, `PictureUrl` and
`PlayerPicture` `null`). An unknown id answers `200` with a bare `null`, not a
404. `PlayerResponse` maps `Name` and `Alias` (localized) to `Name` and
`ShortName`.

### `/players/seasons/{idSeason}` and `/coaches/season/{idSeason}` (used, #52)

Both return 50 results by default (the coaches also a `ContinuationToken`), so
the client asks for `count=1000` and `count=500`: one page then holds the whole
season (831 players in 2022, 181 coaches in 2026).

- **Pictures.** `PlayerPicture` is `{Id, PictureUrl}` (`digitalhub.fifa.com`);
  the top-level `PictureUrl` is always `null`. `Id` is the version of the
  picture, written `ED0D521C-8D83-45C7-ABFCAE45BF479906` (not a canonical
  UUID). Checked on every men's World Cup edition: **only 2022 (831 of 831
  players) and 2026 (528 of 528) have pictures**; 2018 and all the older ones
  send `{Id: null, PictureUrl: null}` for every player. Of the women's, 2023 has
  them (735 of 736). `BirthDate` is filled
  for every player of every edition. `Client.GetPlayerPhotos` drops the players
  without a picture; `fetch_player_photos_on_matches_fetched` stores
  `player.photo_url` / `player.photo_guid` and publishes `PLAYER_PHOTO_SAVED`
  for `FetchPlayerPhoto` to download to `PLAYER_IMAGES_DIR`.
- **Coaches.** `IdCoach`, `IdTeam`, `Name` (localized), `BirthDate`,
  `IdCountry`, `Role`, `JoinDate`. `Role` is `0` manager or `1` assistant (the
  swagger also lists `9999`, unknown; not seen). Each team has exactly one
  manager (32 in 2022, 48 in 2026) and the assistants vary (85 and 133).
  `JoinDate` is `null` and `PictureUrl` is `null` for every coach seen. Every
  edition checked answers (13 to 181), the older ones with the managers only.
  Ingested by `fetch_coaches_on_matches_fetched` into `coach` and served by
  `GET /api/teams/{id}/seasons/{seasonID}/coaches`.

### The swagger's match statistics routes: empty for the 2026 final

| Route | Result |
|---|---|
| `/teamstatistics/match/{idMatch}/team/{idTeam}` | `200` with a `null` body |
| `/playerstatistics/match/{idMatch}/team/{idTeam}/players` | `200` with `Results: []` |

The statistics the match page shows do **not** come from here, but from
`fdh-api.fifa.com/v1` (see [`fdh-api.md`](fdh-api.md)).

### Ball possession (`/calendar/matches` and `/live/football/{idMatch}`)

`BallPossession` appears in `/calendar/matches` and in `/live/football/{idMatch}`
with `Intervals`, `LastX`, `OverallHome` and `OverallAway`, as a **percentage**
(0–100). The project stores `OverallHome`/`OverallAway` in
`match.home_possession` / `match.away_possession` (`Intervals` and `LastX` are
not read); a `null` stays `NULL`, and a later `null` never erases a stored
value. Checked live (2026-12-14): 2022 sends it for 64 of 64 matches, 2026 for
none of 104. The match page uses it when present and falls back to the `fdh-api`
possession otherwise, one source per match, never both.

| Match | `calendar/matches` | `live/football` | `fdh-api` (fraction, see [`fdh-api.md`](fdh-api.md)) |
|---|---|---|---|
| 2022 final (`400128145`, `IdIFES` `128083`) | 51.88 / 48.12 | 51.88 / 48.12 | 0.465 (ARG), 0.406 (FRA), 0.129 (key `-1`) |
| 2026 final (`400021543`, `IdIFES` `151710`) | `null` | `null` | 0.602 (ESP), 0.325 (ARG) |

The two `api.fifa.com` endpoints agree. The `fdh-api` does not match them on the
2022 final, and it carries a third team entry with ID `-1` (probably the
contested possession, not confirmed). Possession is not comparable across the
two sources until that difference is understood.

> Careful when querying: `calendar/matches?idSeason=...&idMatch=...` **ignores**
> the `idMatch` filter and returns the first match of the season. To find a
> match, list the season (`count=500`) and filter by `IdMatch` on the client.

### Rankings and `internationalMatches`

Evaluated for the pool ("bolão", #55) on 2026-12-13. Both families cover every
national team and match, not only World Cup editions, so they hold what the
stored `match` rows (World Cup matches only) cannot. `rankings/approved` and
`rankingschedules/all` are now used by `RunTeamRankingsRefresh` (stored in
`team_ranking`, feeding `GET /api/seasons/{id}/probabilities`); `byCountry` and
most `internationalMatches` routes remain unused; `headtohead/.../matches` feeds
`GET /api/teams/{id}/head-to-head/{opponentID}/international`.

| Route | Status | Notes |
|---|---|---|
| `GET /fifarankings/rankings/approved?gender=2&sportType=0&count=400` | Used | Latest approved ranking of every team (205 for women), `ContinuationToken` null. Carries no publication date (fetched separately from `/rankingschedules/all?gender=&type=0`). |
| `GET /fifarankings/rankings/byCountry/{CODE}?gender=2&sportType=0` | Unused | Whole history of a team: 97 publications from 2003-07-16 to 2026-12-07 (`IdRankingSchedule`, `PublicationDateUtc`, `Rank`, `PrevRank`, `TotalPoints`, `RatedMatches`). |
| `GET /internationalMatches?gender=2&teamId={id}&count=&sortBy=2` | Unused | Paged list of a team's A-matches (`ContinuationToken`). |
| `GET /internationalMatches/headtohead/{teamA}/{teamB}/matches?includeInheritance=true&language=pt` | Used | Match list over every competition, newest first, not paged, the same in either order. Read on demand by `cmd/api`. |
| `GET /internationalMatches/headtohead/{teamA}/{teamB}` | Unused | Totals; they equal the ones counted from the list, a shootout being a draw. |
| `GET /internationalMatches/statistics/{teamId}` | Unused | Totals: matches, wins, draws, defeats, goals for and against. |
| `GET /internationalMatches/competitions?gender=2&teamId={id}&year=` | Unused | Competition classification codes with match counts (`FWWC`, `FWWC_Q`, `FSW`, `CW`, `WOFT`, `WOFT_Q`, `FW`). |

Things that differ from the swagger or catch you out:

- `sportType` is `0` for football. With `1` (futsal) `byCountry` answers `200`
  with `[]` and `approved` answers `400`.
- `Winner` is `null` on a draw; the `HomeWins`... `NeutralLosses` fields of
  `headtohead` come back `null`.
- Matches carry opaque alphanumeric `IdCompetition`, `IdSeason` and `IdStage`,
  not the numeric ids the rest of the API uses. `IdMatchIfes` is numeric and
  `TeamAId`/`TeamBId` are the same team ids the project stores.
- **Inheritance**: without `includeInheritance=true` the matches of a team that no
  longer exists are missing (Germany–France has 20 instead of 35). An inherited
  team keeps its own ID and country code, so in Czechoslovakia–Soviet Union
  neither ID is the one asked for (Czechia–Russia). `GET /teams/{id}` and
  `/internationalMatches/teams/all` with the same parameter say who inherits from
  whom (`BequeatherTeamIds`, `BeneficiaryTeamIds`), but only the extinct team's own
  `BeneficiaryTeamIds` is complete: Zaire names Congo DR as its heir, and neither
  Congo DR nor `/internationalMatches/teams/all` mentions Zaire.
- `IdMatch` is `null` for most matches (88 of 106 for Brazil–Argentina); `Date`
  has no time. Youth teams answered an empty list.
- With `language=pt`, a continental cup is `Final continental` in
  `CompetitionName`; `SeasonName` has the cup, sometimes only in English
  (`Copa America 2019`).
- `TeamName`, `CompetitionName` and the like are localized arrays
  (`LocalizedString`).

**Does the ranking beat a win rate?** Back-test over the 264 stored Women's
World Cup matches of 2003–2023 (rankings start in 2003), draws left out (222
decisive matches). Ranking signal: the team's last publication before the match,
`P = 1/(1 + 10^(-Δpoints/600))`. Baseline: the share of the two teams' smoothed
win and loss rates over the World Cup matches stored before that match.

| | Accuracy | Brier | Log loss |
|---|---|---|---|
| Baseline (World Cup win rate) | 0.725 | 0.188 | 0.559 |
| FIFA ranking points | 0.806 | 0.159 | 0.491 |
| Ranking, only the 22 matches with a team without World Cup history | 0.955 (baseline 0.636) | 0.062 | 0.260 |

The ranking is more accurate in five of the six editions. Limits: the baseline
has no goals or recency, a draw model was not evaluated and home advantage is
not modelled. For the 2027 Women's World Cup fixtures (season `289120`) the 29
teams already decided are all in the approved ranking, each with at least 73
recorded matches, the latest between 2026-06-09 and 2026-12-05 and 28 of 29
with 2026 qualifiers. `headtohead` also adds history the project does not store:
Brazil–Argentina (women) has 0 stored matches against 22 there.

#### Win probability model (implemented for the pool, #58)

`football.WinProbability` uses the ranking points directly:
`s = 10^(Δpoints/600)`, `D = s + 1 + ν√s`, `P(home) = s/D`, `P(draw) = ν√s/D`,
`P(away) = 1/D` with `ν = 0.45` (Davidson draw model). On the same 264 matches
ν = 0.43 minimises the log loss (0.844 against 0.851 for a constant draw rate);
0.45 is that fit rounded, in-sample and with one parameter, so treat it as a
calibration, not a validated result. No home advantage is modelled. Two traps
found while building it: `rankings/approved` returns neither
`IdRankingSchedule` nor a publication date, so the date comes from
`rankingschedules/all?gender=&type=0` (without the `fifarankings/` prefix, which
answers 404), and the schedule ids that endpoint returns do not work with
`rankingsbyschedule`.

---

## Data quirks of the match endpoints (`/live/football`, `/timelines`)

Checked against `/live/football/{idMatch}` and `/timelines/{idMatch}` for
`400128145` (2022 final, ARG–FRA, penalties), `400235460` (KSA–MEX), `400235494`
(GHA–URU, in-game penalty missed), `400235479` (CAN–MAR, own goal) and
`400021543` (2026 final, ESP–ARG, extra time). Anything that reads these
responses has to handle the following.

**What `/live/football` does not have**

- **Missed penalties.** `Goals` holds only converted kicks. Misses, in the
  shootout or in play (Ayew, GHA–URU 21'), appear nowhere, and the order of the
  shootout kicks is only approximate (minutes repeat). The timeline has them
  (below).
- **Real assists.** In 2022, `IdAssistPlayer` is the *conceding goalkeeper* on
  every goal; in 2026 it is `null`. The project stores it as
  `match_goal.conceded_goalkeeper_id` ("beaten goalkeeper"), never as an assist.

**What the project reads from the timeline.** The full timeline (322 events in
the 2022 final, mostly passes and throw-ins) stays out; only these events are
kept, by `FetchMatchTimeline`:

- **Penalties** (`match_penalty`): event types `41` (scored), `46` (hit the
  bar), `51` (hit the post), `60` (saved), `65` (off target), in play and in the
  shootout. Keep the array order (the array is sorted by `Timestamp`), period,
  minute, taker, goalkeeper (`IdSubPlayer`, `null` before the 2000s) and the
  running `HomePenaltyGoals` / `AwayPenaltyGoals`.
- **Assists** (`match_assist`): event type `1`, `IdPlayer` is the assister. The
  scorer is not reliably on the assist event: in 2022 its `IdSubPlayer` is the
  scorer, in 2026 it is `null` and the goal's `IdSubPlayer` is the assister,
  with a shot event in between. Each assist is paired with the next goal (`0`,
  `39`, `40`, `43`) of the same team in array order; own goals (`34`) and
  penalties (`41`) never carry one. Matches from 1990 on have no assist events
  at all.

**Quirks the read side must handle**

- **Shootout kicks are in `Goals`** with `Period = PenaltyShootout` (`11`).
  Filter them out of scores, the timeline, top scorers and goals per player, or
  Messi gets 3 extra goals in the 2022 final.
- **`Minute` is a string** (`"45'+7'"`, `"120'+1'"`) and can be empty (a
  half-time substitution in `400021543`). `Period` can be `0` (a 91'
  substitution in `400128145`) or `FullTime` (cards shown after the whistle in
  `400235494`). Order by period, then parsed minute, then `sequence`, and derive
  the period from the minute when it is `0`. The backend keeps `Minute` as
  FIFA's raw string and has no parser for `NN'[+MM']`, so the parsing lives in
  the frontend only.
- **The timeline `Timestamp` is not the real event time of old matches.** The
  1930 timeline (71 events over 18 matches, only `Goal`, `GoalFromPenalty`,
  `OwnGoal` and `RedCard`) carries backfill dates (`2022-11-14T...`), not 1930
  kickoffs. Order by array position (`sequence`), never by `Timestamp`, and do
  not show it.
- **`LineupX` / `LineupY`** (pitch coordinates) exist on starters in 2022 and
  are absent on every 2026 match checked. `Position` is only GK / DEF / MID /
  FWD (no left or right, no DM in a 4-1-2-3) and the array order is not the
  pitch order, so the pitch needs a fallback.
- **Substitutes carry `Position 4` (Unknown)**; their position is the
  substitution's `SubstitutePosition`.
- **`MatchTime` is useless**: `"0'"` on all 64 Qatar 2022 matches, `109'` on a
  2026 final that went to 120'. Do not render it.

---

## Identifiers and cross-source keys

| ID | Origin | Use |
|---|---|---|
| `IdMatch` | `api.fifa.com` | Match key across the project |
| `IdIFES` | `Properties.IdIFES` of `live/football` and of `calendar/matches` (both give the same value; checked on the 2026 and 2022 finals) | Stored in `match.ifes_id`; match key in [`fdh-api.md`](fdh-api.md) |
| `OfficialId` (`live/football`) | `api.fifa.com` | Same as `IdReferee` of `seasonreferees/season/{id}` for the match's season (#48) |
| `IdSeason` | `api.fifa.com` | Shared across `api.fifa.com` and `fdh-api` (`285023`, `255711`) |
| `IdTeam` / `IdPlayer` | `api.fifa.com` | Shared across `api.fifa.com` and `fdh-api` (`43969` = Spain, `229397` = Messi) |
| `PlayerPicture.PictureUrl` | `api.fifa.com` (and `powerranking` in `fdh-api`) | Photo at `digitalhub.fifa.com/transform/{uuid}/{Name}_{id}` |

---

## Related FIFA hosts and assets

| Host / Path | What it is | Verified |
|---|---|---|
| `digitalhub.fifa.com` | Player photos (`PlayerPicture.PictureUrl`) | Yes, in issue #52 |
| `api.fifa.com/api/v3/geo/esigeo.json` | Geographic data used by FIFA's website | Only the mention in the bundle; not tested |

---

## Reproducing

```bash
# A match's IdIFES (used to join with fdh-api.fifa.com/v1)
curl -s "https://api.fifa.com/api/v3/live/football/400021543?language=en" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['Properties']['IdIFES'])"
```
