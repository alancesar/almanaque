package fifa

import (
	"testing"

	"almanaque/pkg/football"
)

func TestClient_GetInternationalMatches(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t,
		"/internationalMatches/headtohead/43924/43922/matches?includeInheritance=true&language=pt",
		"head_to_head_international.json")

	got, err := c.GetInternationalMatches(t.Context(), 43924, 43922)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 3 {
		t.Fatalf("got %d matches, want 3", len(got))
	}

	assertEqual(t, got[0], football.InternationalMatch{
		MatchID:         new(uint(400019525)),
		Date:            "2025-03-26",
		CompetitionName: "Eliminatórias da Copa do Mundo da FIFA™",
		SeasonName:      got[0].SeasonName,
		StageName:       "1ª fase",
		StadiumName:     got[0].StadiumName,
		HomeTeam:        football.InternationalTeam{TeamID: 43922, CountryCode: "ARG", Name: "Argentina"},
		AwayTeam:        football.InternationalTeam{TeamID: 43924, CountryCode: "BRA", Name: "Brasil"},
		Score:           football.InternationalScore{Home: 4, Away: 1},
		ResultType:      football.ResultTypeNormalResult,
	})

	if got[0].SeasonName == "" || got[0].StadiumName == "" {
		t.Errorf("season = %q, stadium = %q, want both", got[0].SeasonName, got[0].StadiumName)
	}

	shootout := got[1]
	if shootout.PenaltyShootout == nil || *shootout.PenaltyShootout != (football.InternationalScore{Home: 2, Away: 4}) ||
		shootout.Score != (football.InternationalScore{Home: 2, Away: 2}) {
		t.Errorf("shootout = %+v (%+v), want 2-2 and 2-4 on penalties", shootout, shootout.PenaltyShootout)
	}

	if got[2].MatchID != nil {
		t.Errorf("match ID = %d, want nil when FIFA sends none", *got[2].MatchID)
	}
}
