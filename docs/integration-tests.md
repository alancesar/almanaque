# Integration tests for `internal/fifa`

> **Status:** ✓ Complete. All 14 integration tests green; zero network access.

## Context

`internal/fifa` has 15 public `Client.Get*` methods, 14 of which have a dedicated integration test (`GetCountries`, the list variant, predates this plan and has no test of its own — `GetCountry`, the single-object variant, does). Each one chains four steps that can independently break:

```
URL construction → HTTP → JSON decode into a *Response type → ToDomain() → pkg/football entity
```

Nothing currently guards any of it. The mapping layer is exactly the kind of code that rots silently — a renamed field or a wrong tag produces a zero value, not an error.

The plan is integration tests that drive each method end-to-end against an `httptest` server serving **real, unedited FIFA JSON** checked into `testdata/`. Two payoffs: a regression suite, and a committed set of real samples to consult when implementing new endpoints.

All figures below were measured against the live API (`https://api.fifa.com/api/v3`) during planning, using the reference IDs: competition 17, season 285023, season 255711 (referees), team 1903518, match 400128145 (timelines — see item 14, added when `GetMatchTimeline` was built).

## Reference

- **`swagger_v1.json`** — FIFA API OpenAPI/Swagger specification. Consult this for endpoint shapes and field names, then verify against the live API (swagger and reality sometimes diverge, especially around nullable fields).

## Decisions

| Decision         | Choice                                                                                                                                                                       |
|------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Fixture trimming | Cap top-level `Results` at 10; squads use 3 teams × 10 players; cap confederations' unmapped `Organisation` at 3. Everything else byte-for-byte as returned. Total ≈ 105 KB. |
| Dependencies     | **None.** stdlib `reflect.DeepEqual`, no `go-cmp`.                                                                                                                           |
| List assertions  | Slice length + full deep-compare of the first element + targeted null checks.                                                                                                |

## Why the squads trim is 3×10 and not 10×3

Squads nest (48 teams × 26 players), so a flat cap of 10 multiplies out to 226 KB. Measured alternatives:

| variant                  | size        | `Position` values covered  |
|--------------------------|-------------|----------------------------|
| 10 teams × 3 players     | 96.0 KB     | `[0,1,2]` — no Forward     |
| **3 teams × 10 players** | **65.8 KB** | **`[0,1,2,3]` — all four** |

3×10 is smaller *and* strictly better: only the deeper player list reaches a Forward, so it is the only variant that exercises the whole `Position` enum. Everywhere else the flat cap of 10 is cheap (all ≤ 8 KB).

Note that a `for i, x := range xs` loop behaves identically at 3 or 10 — extra elements buy *data variety*, not code coverage. The cap is about sampling realistic nulls, not about hitting branches.

## Step 1 — Capture fixtures into `internal/fifa/testdata/`

Fetch from `https://api.fifa.com/api/v3` and trim with `jq`. One file per endpoint, pretty-printed so diffs are reviewable.

| fixture               | endpoint                             | trim                                                           | size    |
|-----------------------|--------------------------------------|----------------------------------------------------------------|---------|
| `competition.json`    | `/competitions/17`                   | none                                                           | 0.3 KB  |
| `season.json`         | `/seasons/285023`                    | none                                                           | 1.0 KB  |
| `team.json`           | `/teams/1903518`                     | none                                                           | 0.8 KB  |
| `country.json`        | `/countries/MEX`                     | none                                                           | 0.2 KB  |
| `city.json`           | `/cities/id/400256355`               | none                                                           | 0.2 KB  |
| `stages.json`         | `/stages?idSeason=285023`            | none (7 ≤ 10)                                                  | 4.0 KB  |
| `groups.json`         | `/competitiongroups?idSeason=285023` | `Results[:10]`                                                 | 6.9 KB  |
| `stadiums.json`       | `/stadiums/season/285023`            | `Results[:10]`                                                 | 7.9 KB  |
| `referees.json`       | `/seasonreferees/season/255711`      | `Results[:10]`                                                 | 6.2 KB  |
| `confederations.json` | `/confederations`                    | `Organisation[:3]`                                             | 11.3 KB |
| `squads.json`         | `/teams/squads/all/17/285023`        | `Results[:3]`, `Players[:10]`                                  | 65.8 KB |
| `matches.json`        | `/calendar/matches?idSeason=285023`  | First 7 group-stage `Results` + 3 hand-picked knockout results | 45.5 KB |
| `stats.json`          | `/competitionstatistics/competition/17` | `SeasonStats[:10]`                                           | 6.1 KB  |
| `timelines.json`      | `/timelines/400128145` (Qatar 2022 Final) | 19 hand-picked `Event` entries out of 322 — see below       | 15.7 KB |

`timelines.json` breaks the "everything else byte-for-byte" rule above: a
full match timeline is ~100-125 KB and mostly repetitive (throw-ins,
clearances, aerial duels), so it's a curated slice rather than a `jq[:N]`
prefix. Entries are hand-picked — one of each of `StartTime`, `Shot` (has
`PositionX/Y` + `GoalGatePositionY/Z`), `Penalty` (award), `GoalFromPenalty`,
`Assist`, `Goal`, `Substitution`, `YellowCard` — plus the *entire* penalty
shootout sequence (`Period 11`) through the closing `EndMatch`, so both the
extra-time and shootout paths get real coverage. All field values (IDs,
timestamps, descriptions) are real, just filtered down from the full match;
see `docs/match-details-open-questions.md` for the source analysis and
`docs/samples/timelines/qatar2022_400128145.json` for the untrimmed capture.

Trim recipes:

```sh
B="https://api.fifa.com/api/v3"

# flat list endpoints
curl -s "$B/seasonreferees/season/255711" | jq '.Results = .Results[:10]' > referees.json

# squads: 3 teams x 10 players
curl -s "$B/teams/squads/all/17/285023" \
  | jq '{ContinuationToken, Results: [.Results[:3][] | .Players = (.Players[:10])]}' > squads.json

# confederations: trim only the unmapped Organisation bloat (3.5 KB/entry)
curl -s "$B/confederations" \
  | jq '.Results = [.Results[] | .Organisation = (.Organisation[:3])]' > confederations.json
```

Do **not** strip unmapped fields (`PictureUrl`, `Properties`, `MediaContent`, …). They cost little and are the whole point of keeping real samples for future endpoint work.

Add `testdata/README.md` recording source URLs, the sample IDs, the trim rule, and the capture date — otherwise nobody can tell later whether a fixture is real or hand-edited.

> **Referees use season 255711 (Qatar 2022), not 285023.** The 2026 season returns an empty referee list because officials aren't assigned yet. That's correct API behavior, not a bug.

## Step 2 — Shared helpers in `internal/fifa/client_test.go`

```go
// Serves the fixture, and asserts the client built the URL we expect.
func newTestClient(t *testing.T, wantURI, fixture string) *Client {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.RequestURI(); got != wantURI {
			t.Errorf("request URI = %q, want %q", got, wantURI)
			http.NotFound(w, r)
			return
		}

		body, err := os.ReadFile(filepath.Join("testdata", fixture))
		if err != nil {
			t.Errorf("read fixture: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	return NewClient(srv.URL)
}

// reflect.DeepEqual, but failures render through JSON so pointer fields
// (Stadium.Turf, City.Location) print as values instead of addresses.
func assertEqual[T any](t *testing.T, got, want T) {
	t.Helper()
	if reflect.DeepEqual(got, want) {
		return
	}
	t.Errorf("mismatch\n got: %s\nwant: %s", toJSON(got), toJSON(want))
}

func toJSON(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf("%+v", v)
	}
	return string(b)
}
```

Asserting `RequestURI()` inside the handler is half the value here — it catches a broken path or a dropped query param, and it covers the two query-string endpoints (`/stages?idSeason=`, `/competitiongroups?idSeason=`).

The `toJSON` rendering is what makes stdlib-only comparison workable: `encoding/json` dereferences pointers, so a `Turf` mismatch shows `"turf": 1` rather than `0xc0000b4018`.

## Step 3 — One test file per entity

Mirror the source layout: `competition_test.go`, `season_test.go`, `team_test.go`, `squad_test.go`, `stage_test.go`, `group_test.go`, `stadium_test.go`, `referee_test.go`, `country_test.go`, `city_test.go`, `confederation_test.go`, `match_test.go`, `stats_test.go`, `details_test.go`.

Single-object endpoints deep-compare the whole entity:

```go
func TestClient_GetCountry(t *testing.T) {
	c := newTestClient(t, "/countries/MEX", "country.json")

	got, err := c.GetCountry("MEX")
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got, football.Country{
		CountryCode: "MEX",
		Name:        "Mexico",
		Alias:       "Mexico",
		ISO2Code:    "MX",
		ISO3Code:    "MEX",
	})
}
```

List endpoints assert length, deep-compare element 0, and pin the nulls:

```go
func TestClient_GetStadiums(t *testing.T) {
	c := newTestClient(t, "/stadiums/season/285023", "stadiums.json")

	got, err := c.GetStadiums(285023)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 10 {
		t.Fatalf("len = %d, want 10", len(got))
	}

	assertEqual(t, got[0], football.Stadium{
		StadiumID:   400098290,
		Name:        "Atlanta Stadium",
		CityID:      400256355,
		CityName:    "Atlanta",
		CountryCode: "USA",
		// Capacity/Built absent from the payload -> zero values.
	})

	// The API sends null Turf; 0 would wrongly read as Artificial.
	if got[0].Turf != nil {
		t.Errorf("Turf = %v, want nil", *got[0].Turf)
	}
}
```

### Verified expected values

Captured live during planning — use these directly rather than re-deriving:

| endpoint                 | expected                                                                                                                                 |
|--------------------------|------------------------------------------------------------------------------------------------------------------------------------------|
| `GetCompetition(17)`     | `{17, "FIFA World Cup™", Male}` — note the ™                                                                                             |
| `GetSeason(285023)`      | `SeasonID 285023`, `CompetitionID 17`, `"FIFA World Cup 2026™"`, abbrev `"FWC 2026"`, `HostTeams [43921, 43899, 43911]`, 48 member codes |
| `GetTeam(1903518)`       | `"América"`, display `"CFA"`, short `"Club América"`, `MEX`/`MEX`/`CONCACAF`, `Male`, `Club`                                             |
| `GetCity(400256355)`     | `"ATLANTA"`, alias `"Atlanta"`, `USA`, `State ""`, TZ `"Eastern Standard Time"`, **`Location` nil**                                      |
| `GetStadiums(285023)[0]` | `400098290`, `"Atlanta Stadium"`, city `400256355`/`"Atlanta"`, `USA`, **`Turf` and `Location` both nil**                                |
| `GetReferees(255711)[0]` | `221377`, `"Juan SOTO"`, `VEN`/`VEN`, born 1977-10-14 UTC, `MainReferee`, 183/79                                                         |
| `GetConfederations()[0]` | `"CAF"`, `"Confédération Africaine de Football"`, acronym `"CAF"`, `EGY`, 54 associations, order 1                                       |
| `GetSquads(17, 285023)`  | 3 teams; team 0 has 10 players, first is `"Matt TURNER"` (`448217`, jersey 1, `Goalkeeper`, born 1994-06-24, 79/190)                     |
| `GetMatches(285023)[0]`  | `400021443`, MEX (`43911`) 2 x 0 RSA (`43883`), `GroupID 289275`, `Winner 43911`, Mexico City Stadium, **`PenaltyShootoutScore` nil**     |
| `GetMatches(285023)[7]`  | Round of 32, `400021513`, GER (`43948`) 1(3) x 1(4) PAR (`43928`), **`GroupID` nil**, `ResultType PenaltyShootout`, `PenaltyShootoutScore {3,4}`, `Winner 43928` |
| `GetMatches(285023)[8]`  | Quarter-final, `400021539`, NOR 1 x 2 ENG after extra time, `ResultType ExtraTime`, **`PenaltyShootoutScore` nil**                        |
| `GetMatches(285023)[9]`  | Semi-final, `400021540`, ENG vs ARG, **`MatchStatus ToBePlayed`**, `RegularScore {0,0}`, `Attendance 0`, `Winner` nil — not yet played     |
| `GetMatchTimeline(400128145)` | Qatar 2022 Final, `MatchID 400128145`, 19 events; `[0]` `StartTime` with **`TeamID`/`PlayerID` nil**; `[1]` `Shot` with `Position`/`GoalPosition` both non-nil; `[3]` `GoalFromPenalty` — Messi (`229397`) for team `43922`, `SecondaryTeamID 43946`, timestamp `2022-12-18T15:22:29.083Z`; last event `EndMatch`, `Period FullTime`, `Score {3,3}`, `PenaltyScore {4,2}` |

The two null-pointer assertions carry real weight (`Stadium.Turf`, `City.Location`). They are the reason those fields are pointers, and a passing build proves nothing about them.

## Verification

`go test ./... -v` — all 14 tested methods green, no network access (everything served from `testdata/`).

Then confirm the tests actually bite, rather than passing vacuously:

1. `go test ./... -count=1` from a clean state.
2. Temporarily break one mapping (e.g. swap `AssociationCode` and `ConfederationCode` in `internal/fifa/team.go`) and confirm `TestClient_GetTeam` fails with a readable JSON diff. Revert.
3. Temporarily break one URL (e.g. `/stadiums/%d` instead of `/stadiums/season/%d`) and confirm the handler's `RequestURI` assertion fires. Revert.
4. `go vet ./...` and `gofmt -l .` clean.

Step 2 also double-checks that the stdlib-only diff output is genuinely readable — if it isn't, that's the moment to reconsider `go-cmp`.

## Known gap — `doGet` ignores HTTP status

`doGet` in `internal/fifa/client.go` never checks `resp.StatusCode`. A 404 or 500 is treated as success and whatever body comes back is fed to the JSON decoder — so a FIFA error response decodes into a zero-valued entity and returns a `nil` error. A bad season ID currently yields an empty struct rather than an error.

Worth fixing, and this test harness is the natural place to cover it (the `httptest` server can return any status on demand). Deliberately **out of scope** for this plan: it is a behavior change, not a test.
