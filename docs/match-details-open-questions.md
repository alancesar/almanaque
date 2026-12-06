# Open questions from designing `MatchDetails`

Filed while analyzing `/api/v3/timelines/{idMatch}` to design
`pkg/football/match_details.go`. Raw samples backing every claim below live in
`docs/samples/`: `matches/season_1.json` (1930, 18 matches) and
`matches/season_255711.json` (Qatar 2022, 64 matches) from `/calendar/matches`,
plus `timelines/qatar2022_*.json` (4 selected 2022 matches: an opener decided
in regular time, two matches decided on penalties after extra time — including
the Final — and one Round-of-16 penalty shootout).

The 18 `timelines/season1_*.json` captures (all of the 1930 tournament) backed
item 4 and have since been dropped — 71 events across 18 matches, too sparse
and too synthetic to be worth carrying. They remain in git history at
`54b050e`; `git show 54b050e:docs/samples/timelines/season1_1084.json` restores
any of them, and `/api/v3/timelines/{idMatch}` still serves them live.

## 1. `Period` and `Type` enums

`[VERIFIED]` — swagger `LiveMatchTimelineEvent.Period`/`.Type` descriptions
give the full, authoritative enumeration (18 periods, 104 event types,
`docs/swagger_v1.json`). Transcribed in full rather than only the ~26 values
observed in the samples, since the swagger spec is a complete source, not a
guess — no reason to under-build it.

Two renames were needed to avoid Go identifier collisions: swagger's `0=
Unknown` (`Period`) and `9999=Unknown` (`Type`) can't both be a bare
`Unknown` constant in the same package, so they're `UnknownPeriod` and
`UnknownEventType`.

## 2. Event fields FIFA fills in only for some `Type`s

`[VERIFIED]` — across the 4 Qatar samples (1044 events), field presence by
key:

| Field                            | Present   | Notes                                                            |
|-----------------------------------|-----------|-------------------------------------------------------------------|
| `EventId`/`Timestamp`/`MatchMinute`/`Period`/`Type`/`HomeGoals`/`AwayGoals`/`HomePenaltyGoals`/`AwayPenaltyGoals` | 1044/1044 | always present — mapped as non-pointer fields |
| `IdTeam`                          | 1008/1044 | absent on `StartTime`, `EndTime`, `EndMatch`, `CoinToss`, `VarNotification` |
| `IdPlayer`                        | 1001/1044 | same absence pattern as `IdTeam` |
| `IdSubTeam`/`IdSubPlayer`         | 812/1044  | absent entirely in 1930 data; present on Goal (opponent/goalkeeper context), Assist (scorer), Substitution (player coming on) |
| `EventDescription`                | 439/1044  | absent on `ThrowIn`, `Dribbling`, `Clearance`, `AerialDuel`, `DroppedBall`, `CoinToss`, and — surprisingly — `Penalty` (the *award*; the follow-up `GoalFromPenalty`/miss event carries the description instead) |
| `PositionX`/`PositionY`/`GoalGatePositionY`/`GoalGatePositionZ` | 104/1044 | only on shot-related events (`Goal`, `Shot`, `GoalFromPenalty`, misses, saves) |
| `GoalGatePositionX`               | 0/1044    | key never sent at all, not even `null` — dropped from the entity entirely |
| `Qualifiers`                      | 0/1044    | always `[]` in every sample — not modeled |
| `VarNotificationData`/`VarDetail` | 1/1044    | one VAR check in the entire sample set (disallowed goal, offside) |

All of the "absent on some types" fields are mapped as pointers
(`TeamID`, `PlayerID`, `SecondaryTeamID`, `SecondaryPlayerID`, `Description`,
`Position`, `GoalPosition`) per CLAUDE.md's "pointers only where the zero
value lies" — these are genuinely FIFA-omitted, not empty-by-convention.

## 3. `IdSubTeam`/`IdSubPlayer` are overloaded per event `Type`

`[VERIFIED]` — cross-checked against `EventDescription` text in the Final
(`qatar2022_400128145.json`):

- **Goal** (`Type 0`): `IdTeam`/`IdPlayer` = scorer; `IdSubTeam`/`IdSubPlayer`
  = the *conceding* side (e.g. the beaten goalkeeper's team/player), not an
  assist.
- **Assist** (`Type 1`): `IdTeam`/`IdPlayer` = the assisting player;
  `IdSubTeam`/`IdSubPlayer` = the scorer (matches the preceding Goal event's
  primary actor).
- **Substitution** (`Type 5`): `IdTeam` = the team making the change,
  `IdPlayer` = player going off, `IdSubPlayer` = player coming on,
  `IdSubTeam` = same as `IdTeam` (redundant in this case).

Given the meaning depends on `Type`, `MatchEvent` keeps FIFA's own generic
naming (`SecondaryTeamID`/`SecondaryPlayerID`) rather than inventing
per-type fields — that would require a distinct struct variant per event
type, which is speculative given only 3 of 104 types have been checked this
closely.

## 4. 1930 timeline data is sparse and its timestamps are synthetic

**Note:** the `timelines/season1_*.json` samples this item was verified against
were dropped from `docs/samples/` (see the header) — they survive at `54b050e`
and on the live API. The findings below stand as recorded; re-checking them
means refetching.

`[VERIFIED]` — every 1930 event (71 total across 18 matches) uses only 4
`Type` values: `Goal`, `GoalFromPenalty`, `OwnGoal`, `RedCard`. No
substitutions, cards other than red, VAR, or shot data exist for this era
(unsurprising — most of those concepts didn't exist yet, and dependent on
this happening to be the earliest World Cup FIFA has backfilled timeline
data for at all). `Timestamp` values are all `2022-11-14T...` — clearly a
backfill/data-entry date, not the real 1930 kickoff time. `Timestamp` is
still mapped as a plain `time.Time` (matches `Match.Date`/`Player.BirthDate`
convention), but don't treat it as a reliable "when did this event really
happen" signal for pre-modern-era matches.

## 5. No match in the sampled data reaches extra time without also reaching penalties

`[VERIFIED]` — checked `ResultType` across all 64 Qatar 2022 matches
(`docs/samples/matches/season_255711.json`): every `ResultType: 2`
(`PenaltyShootout`) match is exactly `{Netherlands v Argentina, Croatia v
Brazil, Morocco v Spain, Japan v Croatia, Argentina v France}` — the five
knockout matches decided on penalties. Zero matches have `ResultType: 3`
(`ExtraTime`, i.e. decided in extra time without penalties) in this
tournament. This means `Period` values `ExtraFirstHalf`(7)/`ExtraHalfTime`
(8)/`ExtraSecondHalf`(9)/`PenaltyShootout`(11) are only sample-verified
*together* (via the Final and the Croatia–Brazil QF), never in isolation —
worth re-checking against a tournament that had a pure extra-time decision
if one needs testing separately from the penalty-shootout path.

## 6. VAR sub-codes (`VarDetail.Incident`/`Reason`/`Status`/`Result`) are not modeled

`[VERIFIED]` — swagger fully documents these (17/17/5/19 values
respectively), but they appeared exactly once in the entire sample set (one
disallowed-goal-for-offside VAR check in the tournament opener). Modeling
four more enums — each colliding by name with the existing `EventType`
values (`Goal`, `RedCard`, `YellowCard`, ...) and requiring `Var`-prefixed
identifiers to disambiguate — for a single observed data point is premature.

**To do:** if/when VAR detail is needed, add a `VarCheck` struct with either
raw `uint` fields or fully-named `VarIncident`/`VarReason`/`VarStatus`/
`VarResult` enums (transcribe from `docs/swagger_v1.json`'s `VarDetail`
definition, same approach as items 1 above) once there's a concrete need to
report on VAR decisions.

## 7. `Minute` is kept as FIFA's raw string, not parsed

`[VERIFIED]` — `MatchMinute` values include plain minutes (`"36'"`) and
stoppage-time notation (`"45'+7'"`, `"127'"` for extra time). `MatchEvent.
Minute` stores this verbatim as a `string`, matching how `Match.MatchTime`
already keeps FIFA's raw display string rather than a structured type.

**To do:** if a future feature needs to sort/compare minutes numerically
(e.g. "show all events between minute 80 and 90"), this needs a real parser
for the `NN'[+MM']` format — not attempted here since nothing currently
consumes it that way.

## 8. `internal/fifa` response type and `Client` method — removed

**Removed:** `GetMatchTimeline`, `MatchTimelineResponse`, the `match_timeline` table, the `EventType` enum and the `timelines.json` fixture were deleted as dead code: no flow ever called them. What follows is kept as history; `git log` has the code.

`[VERIFIED]` — `internal/fifa/details.go` (`MatchTimelineResponse` +
`MatchTimelineEventResponse`, both with `ToDomain()`) and
`Client.GetMatchTimeline(matchID uint)` are now written, closing out
CLAUDE.md's "Adding an Endpoint" steps 3–4. (The domain file was renamed
from `match_details.go` to `pkg/football/details.go` after the initial
pass, so `internal/fifa/details.go` mirrors that naming.)
`LiveMatchTimeline.Properties`/`.IsUpdateable` were checked across all 22
downloaded samples and are `null` in every one — not mapped.

Test fixture: `internal/fifa/testdata/timelines.json` is a curated
19-event slice of the real Qatar Final (`docs/samples/timelines/
qatar2022_400128145.json`), not the full 322-event raw dump — hand-picked
to cover a `StartTime` (no team/player), a `Shot` (with `PositionX/Y` and
`GoalGatePositionY/Z`), a `Penalty` award, a `GoalFromPenalty` in regular
time, an `Assist`, a `Goal`, a `Substitution`, a `YellowCard`, and the full
penalty-shootout sequence ending in `EndMatch` — all real IDs/timestamps/
descriptions, just filtered down from the full match.

**Found while wiring this up:** `internal/fifa/match.go`'s existing
`Winner *string` → `WinnerID *uint` conversion
(`if mr.Winner != nil { m.WinnerID = new(stringToUint(*mr.Winner)) }`) was
the exact same shape needed for `IdTeam`/`IdPlayer`/`IdSubTeam`/
`IdSubPlayer` → `*uint` here, so it became a new shared helper,
`stringPtrToUintPtr`, next to `stringToUint` in `client.go` — and
`match.go`'s call site was simplified to reuse it (dropped the `if` guard
entirely, moved into the struct literal, matching CLAUDE.md's "Reuse the
Client Helpers" guidance).

## 9. `internal/database` persistence — done

`[VERIFIED]` — `../internal/database/entity/match_event.go` (`MatchEvent`, keyed by
composite `(MatchID, EventID)` — no header table, mirroring the
`Squad`/`SquadPlayer` precedent of no `entity.Squad`) and
`Gorm.GetMatchDetailsByMatchID`/`Gorm.SaveMatchDetails` are now written.

Initially this ordered reads by `timestamp` alone, which turned out to be
unreliable: `EventID` doesn't sort chronologically, and the Qatar Final data
has same-timestamp ties where it matters (a `Penalty` award and the
`GoalFromPenalty` it produces share an instant, and `timestamp`-only
ordering swapped their effect/cause order on read-back). Fixed by adding
`football.MatchEvent.Order` — the event's 0-based position in FIFA's
reported `Event` array, set once in `internal/fifa/details.go` at fetch
time (the only place the original order is directly available) and
persisted as `MatchEvent.Order` (column `sequence`, since `order` is a SQL
reserved word). `GetMatchDetailsByMatchID` now orders by `sequence`, so
read-back order is exact rather than a best-effort approximation.
