package fifa

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"almanaque/pkg/football"
)

func TestClient_GetTopAttempts(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/topseasonplayerstatistics/season/255711/topattempts", "top_attempts.json")

	got, err := c.GetTopAttempts(t.Context(), 255711)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 {
		t.Fatalf("len(attempts) = %d, want 2", len(got))
	}

	assertEqual(t, got[0], football.TopAttempt{
		PlayerRanking: football.PlayerRanking{
			SeasonID:      255711,
			PlayerID:      229397,
			TeamID:        43922,
			Rank:          1,
			MatchesPlayed: 7,
			MinutesPlayed: 690,
		},
		Attempts:          32,
		AttemptsOnTarget:  19,
		AttemptsOffTarget: 10,
		AttemptsWoodwork:  0,
		AttemptsBlocked:   3,
	})
}

func TestClient_GetTopCards(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/topseasonplayerstatistics/season/255711/topcards", "top_cards.json")

	got, err := c.GetTopCards(t.Context(), 255711)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 {
		t.Fatalf("len(cards) = %d, want 2", len(got))
	}

	assertEqual(t, got[0], football.TopCard{
		PlayerRanking: football.PlayerRanking{
			SeasonID:      255711,
			PlayerID:      299601,
			TeamID:        43974,
			Rank:          1,
			MatchesPlayed: 2,
			MinutesPlayed: 180,
		},
		YellowCards:       0,
		DoubleYellowCards: 0,
		RedCards:          1,
		FoulsCommitted:    1,
		FoulsSuffered:     0,
	})
}

func TestClient_GetTopSavers(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/topseasonplayerstatistics/season/255711/topsaver", "top_savers.json")

	got, err := c.GetTopSavers(t.Context(), 255711)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 {
		t.Fatalf("len(savers) = %d, want 2", len(got))
	}

	assertEqual(t, got[0], football.TopSaver{
		PlayerRanking: football.PlayerRanking{
			SeasonID:      255711,
			PlayerID:      269746,
			TeamID:        43962,
			Rank:          1,
			MatchesPlayed: 4,
			MinutesPlayed: 360,
		},
		Saves:     25,
		SavesRate: 83.3,
	})
}

func TestClient_TopRankings_NullBody(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("null"))
	}))
	t.Cleanup(srv.Close)

	c := NewClient(srv.URL, nil)

	attempts, err := c.GetTopAttempts(t.Context(), 251164)
	if err != nil || len(attempts) != 0 {
		t.Errorf("GetTopAttempts(null) = %v, %v, want empty slice", attempts, err)
	}

	savers, err := c.GetTopSavers(t.Context(), 251164)
	if err != nil || len(savers) != 0 {
		t.Errorf("GetTopSavers(null) = %v, %v, want empty slice", savers, err)
	}
}
