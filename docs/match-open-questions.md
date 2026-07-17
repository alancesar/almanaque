# Open questions from adding `Match`

Filed while wiring `Client.GetMatches` and `internal/fifa/testdata/matches.json`.
Each item names what's `[VERIFIED]` against the live payload/swagger vs. what
still needs a product/domain call before `pkg/football/match.go` locks it in.

## 1. `MatchStatus` enum

`[VERIFIED]` — swagger `CompetitionMatch.MatchStatus` description:

```
0=Played. 1=ToBePlayed. 3=Live. 4=Abandoned. 7=Postponed. 8=Cancelled.
9=Forfeited. 10=Delayed. 11=Interruption. 12=LineUps. 13=Rescheduled. 99=Suspended
```

Note the gaps (no `2`, `5`, `6`) and that `99` is out of the low-number
sequence — a `default: "Unknown"` `String()` isn't enough on its own, since a
value like `2` would also print "Unknown" while looking like a valid code.

**Correction:** an earlier version of this doc claimed the 2026 season only
ever produces `MatchStatus: 0`. That was wrong — it was an artifact of
`matches_2.json` capturing just the first page (`count=50`, the API default)
of the season's 104 matches, which happened to land entirely inside the group
stage. Querying the live API for the full season (`count=500`) as of
2026-07-15 shows `MatchStatus: 1` (`ToBePlayed`) on the 3 matches not yet
played (bronze final, final, and the second semi-final). `internal/fifa/
testdata/matches.json` now includes one `ToBePlayed` sample (see item 6).

**Done.** The full `const` block and a `String()` covering all 12 members are
now in `pkg/football/match.go`. Only 2 of 12 values (`Played`, `ToBePlayed`)
have been observed live — the rest (`Live`, `Abandoned`, `Postponed`,
`Cancelled`, `Forfeited`, `Delayed`, `Interruption`, `LineUps`, `Rescheduled`,
`Suspended`) can't be sampled from a real payload until they occur, so
`pkg/football/match_test.go` pins the mapping with a table-driven test instead.

The members are prefixed (`MatchStatusPlayed`, not `Played`) because FIFA's
bare names collide inside `package football`: `Abandoned` is already a
`MatchPeriod` and `Postponed` an `EventType`.

## 2. `ResultType` enum

`[VERIFIED]` — swagger `CompetitionMatch.ResultType` description:

```
0=Unknow. 1=NormalResult. 2=PenaltyShootout. 3=ExtraTime. 4=Aggregated.
5=AggregatedExtraTime. 6=AwayGoal. 7=AwayGoalExtraTime. 8=GoldenGoal.
9=SilverGoal. 10=TossOfCoin. 11=Forfeit. 12=Awarded
```

**Correction:** same pagination artifact as item 1 — the knockout rounds
(Round of 32 through Semi-final) had already been played by 2026-07-15 and
do exercise `ResultType 0` (`Unknow`, on not-yet-played matches — see item 6),
`2` (`PenaltyShootout`), and `3` (`ExtraTime`). Full-season distribution
queried live: `{0: 3, 1: 93, 2: 4, 3: 4}` out of 104 matches. `internal/fifa/
testdata/matches.json` now includes one real `PenaltyShootout` sample
(Round of 32, GER 1(3)–1(4) PAR, `HomeTeamPenaltyScore: 3`,
`AwayTeamPenaltyScore: 4`) and one `ExtraTime` sample (Quarter-final, NOR
1–2 ENG after extra time, no penalties) — `match_test.go` now asserts both.

**Done.** The full `const` block + `String()` are now in
`pkg/football/match.go`, prefixed for the same reason as item 1 (`ExtraTime`
and `PenaltyShootout` are both already `MatchPeriod` members). `Aggregated`,
`AggregatedExtraTime`, `AwayGoal`, `AwayGoalExtraTime`, `GoldenGoal`,
`SilverGoal`, `TossOfCoin`, `Forfeit`, `Awarded` remain unobserved in this
competition format (World Cup doesn't use two-legged ties or golden goal), so
those branches are covered by the table-driven `String()` test in
`pkg/football/match_test.go` rather than a fixture.

Note our `ResultTypeUnknown` fixes FIFA's spelling of `0` (`Unknow`), and
stringifies through the `default` branch as `"Unknown"`.

## 3. `OfficialityStatus` enum

`[VERIFIED]` — swagger `CompetitionMatch.OfficialityStatus` description:

```
0=Unconfirmed. 1=MainEvents. 2=Confirmed
```

`[VERIFIED]` — not currently mapped anywhere. `MatchResponse` doesn't have an
`OfficialityStatus` field, and `football.Match` has no corresponding field
either. It's present in every sampled payload (`matches_2.json`, all 50
`OfficialityStatus: 1`).

**To do:** decide whether this is worth surfacing on `football.Match` at all.
If yes: `uint`-based enum + pointer-vs-zero-value call per CLAUDE.md ("`0` is
`Unconfirmed`, a real, meaningful value — a null/absent field would need a
pointer, not a bare `OfficialityStatus`").

## 4. `Officials` vs. `Referees` — same IDs, different endpoint, different shape

`[VERIFIED]` — cross-referenced `OfficialId` values from `Officials[]` in
`matches_2.json` against `IdReferee` in `internal/fifa/testdata/referees.json`
(season `255711`, Qatar 2022) — **zero overlap** in the 50-match / 10-referee
samples, but that's a sampling artifact (different season), not evidence
they're different populations. The `MatchOfficial` swagger schema
(`internal/fifa` would call this `OfficialResponse`) and the existing
`RefereeResponse` schema are structurally different:

|              | `MatchOfficial` (embedded in a match)              | `RefereeResponse` (`/seasonreferees/season/{id}`)                     |
|--------------|----------------------------------------------------|-----------------------------------------------------------------------|
| ID field     | `OfficialId`                                       | `IdReferee`                                                           |
| Role field   | `OfficialType` (0–13, `MatchOfficial`-specific)    | `Role` (0–16, `RefereeRole`-specific — see `pkg/football/referee.go`) |
| Extra fields | `NameShort`, `TypeLocalized`                       | `Height`, `Weight`, `BirthDate`, `MotherTonge`, `InternationalSince`  |
| Scope        | per-match assignment (who officiated *this* match) | roster of all referees registered for a *season*                      |

**`OfficialType` (on `MatchOfficial`) enum** — `[VERIFIED]` from swagger:

```
0=Unknow. 1=Main. 2=Lineman1. 3=Lineman2. 4=FourthOfficial. 5=VideoAssistantReferee.
6=ReserveReferee. 7=OffsideVideoAssistantReferee. 8=AssistantVideoAssistantReferee.
9=SupportVideoAssistantReferee. 10=ReserveAssistantReferee. 11=SecondReferee.
12=ThirdReferee. 13=Timekeeper
```

This is a **different enum** from `football.RefereeRole` (`pkg/football/
referee.go`), which has 16 members numbered differently (e.g. `RefereeRole 1`
is `MainReferee`, matching `OfficialType 1 = Main` by coincidence of
numbering, but `RefereeRole 4 = ReserveReferee` vs. `OfficialType 4 =
FourthOfficial` — same number, different meaning). **Do not reuse
`football.RefereeRole` for `MatchOfficial.OfficialType`** — they need their
own enum.

Sampled `matches_2.json` (50 matches) only exercises 2 of 14 `OfficialType`
values: every match has exactly one `1` (`Main`), and 11/50 also carry a `4`
(`FourthOfficial`). No `Lineman1/2`, VAR roles, etc. appear.

**To do:**
- Add `football.MatchOfficial` (or similar name — TBD) as its own domain type
  with its own `OfficialType`-equivalent enum (do not conflate with
  `RefereeRole`).
- Confirm with product/domain: is a `MatchOfficial.OfficialId` expected to be
  join-able against `Referee.RefereeID` from `/seasonreferees`? If so, that's
  a cross-endpoint relationship worth documenting; if not (e.g. officials and
  referees are tracked in genuinely separate FIFA systems), say so explicitly
  so nobody tries to join them later.

## 5. `Stadium` fixtures are missing almost every optional field

`[VERIFIED]` — across all 10 entries in `internal/fifa/testdata/stadiums.json`
*and* all 50 `Stadium` objects embedded in `matches_2.json`, the only
non-null keys are: `IdStadium`, `Name`, `IdCity`, `CityName`, `IdCountry`,
`Roof`, `Properties`. Every other field the swagger `Stadium` schema defines
— `Capacity`, `WebAddress`, `Built`, `Turf`, `PostalCode`, `Street`, `Email`,
`Fax`, `Phone`, `AffiliationCountry`, `AffiliationRegion`, `Latitude`,
`Longitude`, `Length`, `Width` — is `null` in every sample captured so far.

This isn't necessarily a bug: 2026 World Cup venues may simply not have
`Capacity`/`Turf`/coordinates populated yet in FIFA's system pre-tournament.
But it means the two currently-pointer-typed fields (`Stadium.Turf`,
`Stadium.Location`) are *only* ever tested against their nil branch — there's
no real sample proving the non-nil mapping path (`turf := football.Turf(*sr.
Turf)`, `Location: &football.Location{...}`) actually works end-to-end.

**To do:** query `/stadiums/{idStadium}` (single-object endpoint, not the
`season`-scoped list) for individual well-known stadiums that are likely to
have complete data — e.g. established club stadiums rather than 2026 World
Cup venues under construction — and check whether `Capacity`/`Turf`/
`Latitude`/`Longitude` come back populated there. If so, add one such stadium
as a second fixture (or extend `stadiums.json`) so the non-nil pointer branch
gets real coverage instead of only the nil branch.

## 6. `ToBePlayed` matches send `null` for several non-pointer fields — silently indistinguishable from real zero values

`[VERIFIED]` — the live semi-final match not yet played (`IdMatch
400021540`, England vs Argentina, 2026-07-15) returns `null` for
`Attendance`, `Home.Score`/`Away.Score`, `HomeTeamScore`/`AwayTeamScore`,
`MatchTime`, and `Home.Tactics`/`Away.Tactics` — none of which are pointers
in `MatchResponse`. Confirmed by decoding this exact payload with the
current struct: Go's JSON decoder silently maps `null` to each field's zero
value (`Attendance: ""`, `HomeTeamScore: 0`, `MatchTime: ""`), no decode
error. Also confirmed: `Weather` is `null` (not an object with null members)
for this match, unlike every played match's `Weather` in the fixture.

This means `Match.Attendance == 0` and `Match.RegularScore == {0, 0}` are
each ambiguous between "an actual 0-0 scoreline drawn as a real result" and
"the match hasn't been played yet." `Match.MatchStatus` is the only reliable
signal to disambiguate — callers must check `MatchStatus == ToBePlayed`
before trusting `RegularScore`/`Attendance` as real values.

**To do:** decide whether this is worth a pointer (`*uint` for `Attendance`,
a `*Score` or per-side `*uint` for scores) per CLAUDE.md's "pointers only
where the zero value lies" rule — `0-0` is a real, common scoreline, so this
qualifies. If adopted, `internal/fifa/testdata/matches.json`'s `ToBePlayed`
sample (index 9, `IdMatch 400021540`) already covers the not-yet-played nil
path for testing the fix.

## 7. `PenaltyShootoutScore` / `ResultType` cross-field invariant is untested

`[VERIFIED]` — the Round of 32 penalty-shootout sample confirms
`ResultType: 2` (`PenaltyShootout`) whenever `HomeTeamPenaltyScore`/
`AwayTeamPenaltyScore` are non-null, in the one real sample available. That's
one data point, not a guarantee — nothing in `MatchResponse.ToDomain()`
enforces or asserts that `PenaltyShootoutScore != nil` always implies
`ResultType == PenaltyShootout`, or the reverse. Worth a note if a future
change relies on one implying the other.
