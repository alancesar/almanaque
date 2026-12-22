package match_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"almanaque/internal/database"
	"almanaque/internal/fifa"
	"almanaque/internal/testdb"
	"almanaque/pkg/football"
	"almanaque/pkg/usecase/match"
	"almanaque/pkg/usecase/player"
)

const (
	matchDetailsFixtureID = 400128131
)

var (
	// matchDetailsFixturePlayerIDs are every player ID details.json's home/away
	// Players, Goals, Bookings, and Substitutions entries reference. Real FK
	// constraints mean each needs a row in player before the fixture's
	// match_player/match_goal/match_booking/match_substitution rows can save —
	// in production these come from FetchSquads running first; this test skips
	// straight to match details, so it seeds them directly.
	matchDetailsFixturePlayerIDs = []uint{
		228537, 229397, 308300, 331149, 339117, 355775, 401204, 402921, 404319, 416081, 430446, 448252,
	}
)

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestFetchMatchDetails_Execute(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	srv, hits := newMatchDetailsStub(t)
	db := testdb.Open(t)

	client := fifa.NewClient(srv.URL, nil)
	repository := database.NewPostgres(db)

	// Real FK constraints mean the match's competition/season/stage/teams, and
	// every player the fixture's details reference, must already exist.
	testdb.Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	testdb.Exec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES (255711, 17, 'Qatar 2022')`)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES (285073, 255711, 17, 'Final')`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES (43922, 'BRA', 'CONMEBOL', 'Team A')`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES (43976, 'BRA', 'CONMEBOL', 'Team B')`)
	for _, playerID := range matchDetailsFixturePlayerIDs {
		testdb.Exec(t, db, `INSERT INTO player (player_id, name) VALUES ($1, 'Player')`, playerID)
	}

	m := football.Match{
		MatchKey: football.MatchKey{
			MatchID:       matchDetailsFixtureID,
			CompetitionID: 17,
			SeasonID:      255711,
			StageID:       285073,
		},
		HomeTeam: football.MatchTeam{TeamID: 43922},
		AwayTeam: football.MatchTeam{TeamID: 43976},
	}
	if err := repository.SaveMatch(t.Context(), m); err != nil {
		t.Fatal(err)
	}

	uc := match.NewFetchMatchDetails(client, repository)
	if err := uc.Execute(t.Context(), matchDetailsFixtureID); err != nil {
		t.Fatal(err)
	}

	testdb.AssertCount(t, db, "match_player", 4)
	testdb.AssertCount(t, db, "match_goal", 3)
	testdb.AssertCount(t, db, "match_booking", 2)
	testdb.AssertCount(t, db, "match_substitution", 2)
	testdb.AssertCount(t, db, "match_official", 2)

	stored, err := repository.GetMatchDetails(t.Context(), matchDetailsFixtureID)
	if err != nil {
		t.Fatal(err)
	}

	wantOfficials := []football.MatchOfficial{
		{OfficialID: 327975, Type: football.OfficialTypeMain, Name: "Szymon MARCINIAK", ShortName: "S. Marciniak", CountryCode: "POL"},
		{OfficialID: 314292, Type: football.OfficialTypeLineman1, Name: "Pawel SOKOLNICKI", ShortName: "P. Sokolnicki", CountryCode: "POL"},
	}
	if len(stored.Officials) != len(wantOfficials) {
		t.Fatalf("len(Officials) = %d, want %d", len(stored.Officials), len(wantOfficials))
	}

	for i, want := range wantOfficials {
		if stored.Officials[i] != want {
			t.Errorf("Officials[%d] = %+v, want %+v", i, stored.Officials[i], want)
		}
	}

	// Details are already saved, so a second Execute must be a no-op rather
	// than re-fetching and re-saving (or erroring).
	if err := uc.Execute(t.Context(), matchDetailsFixtureID); err != nil {
		t.Fatal(err)
	}

	if got := hits.Load(); got != 1 {
		t.Errorf("FIFA API hits = %d, want 1", got)
	}

	testdb.AssertCount(t, db, "match_player", 4)
	testdb.AssertCount(t, db, "match_goal", 3)
	testdb.AssertCount(t, db, "match_booking", 2)
	testdb.AssertCount(t, db, "match_substitution", 2)
	testdb.AssertCount(t, db, "match_official", 2)
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSaveMatchDetails_RollbackOnFailure(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	repository := database.NewPostgres(db)

	testdb.Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	testdb.Exec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES (255711, 17, 'Qatar 2022')`)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES (285073, 255711, 17, 'Final')`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES (43922, 'BRA', 'CONMEBOL', 'Team A')`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES (43976, 'BRA', 'CONMEBOL', 'Team B')`)
	testdb.Exec(t, db, `INSERT INTO player (player_id, name) VALUES (1, 'Valid Player')`)

	matchKey := football.MatchKey{
		MatchID:       matchDetailsFixtureID,
		CompetitionID: 17,
		SeasonID:      255711,
		StageID:       285073,
	}
	if err := repository.SaveMatch(t.Context(), football.Match{
		MatchKey: matchKey,
		HomeTeam: football.MatchTeam{TeamID: 43922},
		AwayTeam: football.MatchTeam{TeamID: 43976},
	}); err != nil {
		t.Fatal(err)
	}

	// Goal references non-existent player 999999 so FK fails AFTER match_player
	// is inserted inside the transaction — match_player must be rolled back.
	details := football.MatchDetails{
		MatchKey: matchKey,
		HomeTeam: football.TeamSheet{
			TeamID:  43922,
			Players: []football.MatchPlayerDetails{{PlayerID: 1, Order: 0}},
			Goals:   []football.MatchGoalDetails{{MatchEvent: football.MatchEvent{TeamID: 43922, Order: 0}, PlayerID: 999999}},
		},
		AwayTeam: football.TeamSheet{TeamID: 43976},
	}

	if err := repository.SaveMatchDetails(t.Context(), details); err == nil {
		t.Fatal("SaveMatchDetails() = nil, want FK error")
	}

	testdb.AssertCount(t, db, "match_player", 0)

	exists, err := repository.HasMatchDetails(t.Context(), matchDetailsFixtureID)
	if err != nil || exists {
		t.Errorf("HasMatchDetails() = (%v, %v), want (false, nil) after rollback", exists, err)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestSaveMatchDetails_KeepsStoredOfficialsOnConflict(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	db := testdb.Open(t)
	repository := database.NewPostgres(db)

	testdb.SeedRecomputeSeason(t, db)

	// Without players HasMatchDetails stays false, so the same match can be
	// saved again and its officials conflict with the stored ones.
	stored := football.MatchOfficial{OfficialID: 327975, Type: football.OfficialTypeMain, Name: "Szymon MARCINIAK", ShortName: "S. Marciniak", CountryCode: "POL"}
	details := football.MatchDetails{
		MatchKey:  football.MatchKey{MatchID: 1, CompetitionID: 17, SeasonID: testdb.RecomputeSeasonID, StageID: 285073},
		HomeTeam:  football.TeamSheet{TeamID: testdb.RecomputeHomeID},
		AwayTeam:  football.TeamSheet{TeamID: testdb.RecomputeAwayID},
		Officials: []football.MatchOfficial{stored},
	}

	if err := repository.SaveMatchDetails(t.Context(), details); err != nil {
		t.Fatal(err)
	}

	changed := stored
	changed.Name = "Changed"
	added := football.MatchOfficial{OfficialID: 314292, Type: football.OfficialTypeLineman1, Name: "Pawel SOKOLNICKI"}
	details.Officials = []football.MatchOfficial{changed, added}

	if err := repository.SaveMatchDetails(t.Context(), details); err != nil {
		t.Fatalf("second SaveMatchDetails() = %v, want nil", err)
	}

	testdb.AssertCount(t, db, "match_official", 2)

	var name string
	if err := db.GetContext(t.Context(), &name, `SELECT name FROM match_official WHERE match_id = 1 AND official_id = $1`, stored.OfficialID); err != nil {
		t.Fatal(err)
	}

	if name != stored.Name {
		t.Errorf("name = %q after a conflict, want the stored %q", name, stored.Name)
	}
}

//nolint:paralleltest // shares the fifa_test database, which every test truncates on start
func TestFetchMatchDetails_Execute_FetchesPlayersTheSquadsOmitted(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	var playerHits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if id, ok := strings.CutPrefix(r.URL.Path, "/players/"); ok {
			playerHits.Add(1)

			name := []map[string]string{{"Locale": "en-GB", "Description": "Player " + id}}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"IdPlayer": id, "Name": name, "Alias": name, "BirthDate": nil,
				"Weight": 0.0, "Height": 0.0, "IdCountry": "BRA",
			})

			return
		}

		body, err := os.ReadFile(filepath.Join("testdata", "details.json"))
		if err != nil {
			t.Errorf("read fixture: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)

			return
		}

		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	db := testdb.Open(t)
	client := fifa.NewClient(srv.URL, nil)
	repository := database.NewPostgres(db)

	testdb.Exec(t, db, `INSERT INTO country (country_code, name) VALUES ('BRA', 'Brazil')`)
	testdb.Exec(t, db, `INSERT INTO confederation (confederation_code, name, country_code) VALUES ('CONMEBOL', 'CONMEBOL', 'BRA')`)
	testdb.Exec(t, db, `INSERT INTO stadium (stadium_id, name) VALUES (0, 'Test Stadium')`)
	testdb.Exec(t, db, `INSERT INTO competition (competition_id, name) VALUES (17, 'FIFA World Cup')`)
	testdb.Exec(t, db, `INSERT INTO season (season_id, competition_id, name) VALUES (255711, 17, 'Qatar 2022')`)
	testdb.Exec(t, db, `INSERT INTO stage (stage_id, season_id, competition_id, name) VALUES (285073, 255711, 17, 'Final')`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES (43922, 'BRA', 'CONMEBOL', 'Team A')`)
	testdb.Exec(t, db, `INSERT INTO team (team_id, country_code, confederation_code, name) VALUES (43976, 'BRA', 'CONMEBOL', 'Team B')`)

	// Only some of the players exist, as when the squads omit the rest.
	for _, playerID := range matchDetailsFixturePlayerIDs[:4] {
		testdb.Exec(t, db, `INSERT INTO player (player_id, name) VALUES ($1, 'Player')`, playerID)
	}

	m := football.Match{
		MatchKey: football.MatchKey{MatchID: matchDetailsFixtureID, CompetitionID: 17, SeasonID: 255711, StageID: 285073},
		HomeTeam: football.MatchTeam{TeamID: 43922},
		AwayTeam: football.MatchTeam{TeamID: 43976},
	}
	if err := repository.SaveMatch(t.Context(), m); err != nil {
		t.Fatal(err)
	}

	uc := match.NewFetchMatchDetails(client, repository).WithPlayerFallback(player.NewEnsurePlayers(client, repository))
	if err := uc.Execute(t.Context(), matchDetailsFixtureID); err != nil {
		t.Fatal(err)
	}

	// The 8 players that were missing are fetched and stored, the 4 present ones are not.
	testdb.AssertCount(t, db, "player", len(matchDetailsFixturePlayerIDs))
	testdb.AssertCount(t, db, "match_player", 4)
	testdb.AssertCount(t, db, "match_goal", 3)

	if got, want := int(playerHits.Load()), len(matchDetailsFixturePlayerIDs)-4; got != want {
		t.Errorf("player fetches = %d, want %d", got, want)
	}
}

func newMatchDetailsStub(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()

	var hits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)

		if r.URL.Path != "/live/football/400128131" {
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}

		body, err := os.ReadFile(filepath.Join("testdata", "details.json"))
		if err != nil {
			t.Errorf("read fixture: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	return srv, &hits
}
