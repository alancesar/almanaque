package fifa

import (
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"almanaque/pkg/football"
)

const (
	floatTolerance = 1e-9
)

func newFDHClientFromFixture(t *testing.T, wantPath, fixture string) *FDHClient {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != wantPath {
			t.Errorf("request path = %q, want %q", got, wantPath)
			http.NotFound(w, r)

			return
		}

		body, err := fixtures.ReadFile("testdata/" + fixture)
		if err != nil {
			t.Errorf("read fixture: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)

			return
		}

		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	return NewFDHClient(srv.URL, nil)
}

func newFDHClientWithBody(t *testing.T, status int, body string) *FDHClient {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	return NewFDHClient(srv.URL, nil)
}

func TestNewFDHClient_Transport(t *testing.T) {
	t.Parallel()

	t.Run("nil defaults to http.DefaultTransport", func(t *testing.T) {
		t.Parallel()

		c := NewFDHClient("https://example.test", nil)
		if c.client.httpClient.Transport != http.DefaultTransport {
			t.Errorf("Transport = %T, want http.DefaultTransport", c.client.httpClient.Transport)
		}
	})

	t.Run("uses custom transport", func(t *testing.T) {
		t.Parallel()

		called := false
		transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			called = true

			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{}`)),
			}, nil
		})

		c := NewFDHClient("https://example.test", transport)
		if _, err := c.GetMatchTeamStatistics(t.Context(), 1); err != nil {
			t.Fatalf("GetMatchTeamStatistics() error = %v", err)
		}

		if !called {
			t.Error("custom transport was not called")
		}
	})
}

func TestFDHClient_GetMatchTeamStatistics_2022Final(t *testing.T) {
	t.Parallel()

	c := newFDHClientFromFixture(t, "/stats/match/128083/teams.json", "fdh_match_teams_2022.json")

	got, err := c.GetMatchTeamStatistics(t.Context(), 128083)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 3 {
		t.Fatalf("len = %d, want 3 (key -1 plus both teams)", len(got))
	}

	// Key -1 is not a team: it is team 0 and carries Possession only.
	if got[0].TeamID != 0 || len(got[0].Statistics) != 1 || got[0].Statistics[0].Name != "Possession" {
		t.Fatalf("no-owner entry = %+v, want team 0 with Possession only", got[0])
	}

	// 0.1288... as a fraction is 12.88...%.
	if want := 12.884788250260754; math.Abs(got[0].Statistics[0].Value-want) > floatTolerance {
		t.Errorf("Possession = %v, want %v", got[0].Statistics[0].Value, want)
	}

	// Teams come ordered by ID, each with the 110 metrics of 2022.
	if got[1].TeamID != 43922 || got[2].TeamID != 43946 {
		t.Errorf("team IDs = %d, %d, want 43922, 43946", got[1].TeamID, got[2].TeamID)
	}

	for _, team := range got[1:] {
		if len(team.Statistics) != 110 {
			t.Errorf("team %d has %d metrics, want 110", team.TeamID, len(team.Statistics))
		}
	}
}

func TestFDHClient_GetMatchTeamStatistics_2026Final(t *testing.T) {
	t.Parallel()

	c := newFDHClientFromFixture(t, "/stats/match/151710/teams.json", "fdh_match_teams_2026.json")

	got, err := c.GetMatchTeamStatistics(t.Context(), 151710)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}

	spain := got[1]
	if spain.TeamID != 43969 || len(spain.Statistics) != 141 {
		t.Fatalf("team = %d with %d metrics, want 43969 with 141", spain.TeamID, len(spain.Statistics))
	}

	for i := 1; i < len(spain.Statistics); i++ {
		if spain.Statistics[i-1].Name >= spain.Statistics[i].Name {
			t.Fatalf("metrics not ordered by name at %d: %q, %q", i, spain.Statistics[i-1].Name, spain.Statistics[i].Name)
		}
	}

	// FIFA sends Possession as 0.6016...; the domain holds the percentage.
	possession := statisticValue(t, spain.Statistics, "Possession")
	if want := 60.16786694526672; math.Abs(possession-want) > floatTolerance {
		t.Errorf("Possession = %v, want %v", possession, want)
	}
}

func TestFDHClient_GetMatchPlayerStatistics(t *testing.T) {
	t.Parallel()

	c := newFDHClientFromFixture(t, "/stats/match/151710/players.json", "fdh_match_players_2026.json")

	got, err := c.GetMatchPlayerStatistics(t.Context(), 151710)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}

	for i, player := range got {
		if player.PlayerID == 0 || len(player.Statistics) == 0 {
			t.Errorf("player[%d] = %+v, want an ID and metrics", i, player)
		}

		if i > 0 && got[i-1].PlayerID >= player.PlayerID {
			t.Errorf("players not ordered by ID: %d, %d", got[i-1].PlayerID, player.PlayerID)
		}
	}
}

func TestFDHClient_GetMatchPowerRanking(t *testing.T) {
	t.Parallel()

	c := newFDHClientFromFixture(t, "/powerranking/match/151710.json", "fdh_powerranking_match_2026.json")

	got, err := c.GetMatchPowerRanking(t.Context(), 151710)
	if err != nil {
		t.Fatal(err)
	}

	// Two outfield players on three categories and one goalkeeper on two.
	if len(got.Entries) != 8 {
		t.Fatalf("len = %d, want 8", len(got.Entries))
	}

	first := got.Entries[0]
	if first.PlayerID != 229397 || first.TeamID != 43922 || first.Category != "attacking" ||
		first.Rank != 4 || first.RankChange != nil || first.RankWithinTeam == nil || *first.RankWithinTeam != 1 {
		t.Errorf("first entry = %+v, want Messi's attacking rank 4, no change, 1st in team", first)
	}

	goalkeeper := got.Entries[len(got.Entries)-2]
	if goalkeeper.PlayerID != 308300 || goalkeeper.Category != "in_possession" || goalkeeper.Rank != 1 ||
		goalkeeper.RankWithinTeam != nil {
		t.Errorf("goalkeeper entry = %+v, want in_possession rank 1 with no within-team rank", goalkeeper)
	}
}

func TestFDHClient_NotFoundIsNoData(t *testing.T) {
	t.Parallel()

	c := newFDHClientWithBody(t, http.StatusNotFound, "Not found")

	teams, err := c.GetSeasonTeamStatistics(t.Context(), 1)
	if err != nil || len(teams) != 0 {
		t.Errorf("teams = %v, %v, want no data and no error", teams, err)
	}

	players, err := c.GetMatchPlayerStatistics(t.Context(), 1)
	if err != nil || len(players) != 0 {
		t.Errorf("players = %v, %v, want no data and no error", players, err)
	}

	ranking, err := c.GetSeasonPowerRanking(t.Context(), 1)
	if err != nil || len(ranking.Entries) != 0 {
		t.Errorf("ranking = %v, %v, want no data and no error", ranking, err)
	}
}

func TestFDHClient_ServerErrorFails(t *testing.T) {
	t.Parallel()

	c := newFDHClientWithBody(t, http.StatusInternalServerError, "boom")

	_, err := c.GetMatchTeamStatistics(t.Context(), 1)

	var statusErr *StatusError
	if !errors.As(err, &statusErr) || statusErr.StatusCode != http.StatusInternalServerError {
		t.Fatalf("err = %v, want a 500 StatusError", err)
	}
}

func TestFDHClient_DuplicatedNamesKeepTheLargestValue(t *testing.T) {
	t.Parallel()

	c := newFDHClientWithBody(t, http.StatusOK,
		`{"7":[["TotalDistance",100,true],["TotalDistance",250.5,true],["TotalDistance",90,true],["Goals",1,true]]}`)

	got, err := c.GetMatchPlayerStatistics(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].Statistics) != 2 {
		t.Fatalf("got = %+v, want one player with 2 metrics", got)
	}

	if value := statisticValue(t, got[0].Statistics, "TotalDistance"); value != 250.5 {
		t.Errorf("TotalDistance = %v, want 250.5", value)
	}
}

func TestFDHClient_UnknownNamesAndKeys(t *testing.T) {
	t.Parallel()

	// A metric the code has never seen is data; a key that is neither a number
	// nor -1 (FIFA's old three-letter codes) is skipped, and a value that is
	// not a number reads as 0.
	c := newFDHClientWithBody(t, http.StatusOK,
		`{"43922":[["BrandNewMetric",3.5,true],["Broken",null,false]],"ARG":[["Goals",1,true]]}`)

	got, err := c.GetSeasonTeamStatistics(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].TeamID != 43922 {
		t.Fatalf("got = %+v, want only team 43922", got)
	}

	if value := statisticValue(t, got[0].Statistics, "BrandNewMetric"); value != 3.5 {
		t.Errorf("BrandNewMetric = %v, want 3.5", value)
	}

	if value := statisticValue(t, got[0].Statistics, "Broken"); value != 0 {
		t.Errorf("Broken = %v, want 0", value)
	}
}

func statisticValue(t *testing.T, statistics []football.Statistic, name string) float64 {
	t.Helper()

	for _, statistic := range statistics {
		if statistic.Name == name {
			return statistic.Value
		}
	}

	t.Fatalf("statistic %q not found", name)

	return 0
}
