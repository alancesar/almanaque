package fifa

import (
	"testing"

	"fifa-dataset/pkg/football"
)

func TestClient_GetStandings(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/standings/season/255711/stage/285063?count=500", "standings.json")

	got, err := c.GetStandings(t.Context(), 255711, 285063)
	if err != nil {
		t.Fatal(err)
	}

	// Group C of Qatar 2022: Argentina first with 6 points, Mexico and Poland
	// level on 4.
	if len(got) != 4 {
		t.Fatalf("len(standings) = %d, want 4", len(got))
	}

	first := got[0]
	assertEqual(t, first.SeasonID, uint(255711))
	assertEqual(t, first.CompetitionID, uint(17))
	assertEqual(t, first.StageID, uint(285063))
	assertEqual(t, first.TeamID, uint(43922))
	assertEqual(t, first.Position, uint(1))
	assertEqual(t, first.Played, uint(3))
	assertEqual(t, first.Won, uint(2))
	assertEqual(t, first.Drawn, uint(0))
	assertEqual(t, first.Lost, uint(1))
	assertEqual(t, first.GoalsFor, uint(5))
	assertEqual(t, first.GoalsAgainst, uint(2))
	assertEqual(t, first.GoalDifference, 3)
	assertEqual(t, first.Points, uint(6))
	assertEqual(t, first.QualificationStatus, "ConfirmedQualified")
	assertEqual(t, first.FairPlayCoefficient, 2.0)
	assertEqual(t, first.TeamConductScore, -2)

	if first.GroupID == nil || *first.GroupID != 285067 {
		t.Errorf("GroupID = %v, want 285067", first.GroupID)
	}
}

func TestStandingResponse_ToDomain_NoGroup(t *testing.T) {
	t.Parallel()

	got := StandingResponse{IDSeason: "1", IDStage: "2", IDTeam: "3"}.ToDomain()

	if got.GroupID != nil {
		t.Errorf("GroupID = %v, want nil for a stage without groups", *got.GroupID)
	}
}

func TestClient_GetTopScorers(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/topseasonplayerstatistics/season/255711/topscorers", "top_scorers.json")

	got, err := c.GetTopScorers(t.Context(), 255711)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 3 {
		t.Fatalf("len(scorers) = %d, want 3", len(got))
	}

	// Mbappé, 8 goals and 2 assists: FIFA counts none of the shootout kicks.
	assertEqual(t, got[0], football.TopScorer{
		PlayerRanking: football.PlayerRanking{
			SeasonID:      255711,
			PlayerID:      389867,
			TeamID:        43946,
			Rank:          1,
			MatchesPlayed: 7,
			MinutesPlayed: 597,
		},
		Goals:            8,
		Assists:          2,
		PenaltyGoals:     2,
		Attempts:         31,
		AttemptsOnTarget: 13,
	})
}

func TestClient_GetSeasonChampionID(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/seasonbracket/season/255711", "season_bracket.json")

	got, err := c.GetSeasonChampionID(t.Context(), 255711)
	if err != nil {
		t.Fatal(err)
	}

	if got == nil || *got != 43922 {
		t.Errorf("champion = %v, want Argentina 43922", got)
	}
}

func TestClient_GetSeasonChampionID_NoWinner(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/seasonbracket/season/285023", "season_bracket_open.json")

	got, err := c.GetSeasonChampionID(t.Context(), 285023)
	if err != nil {
		t.Fatal(err)
	}

	if got != nil {
		t.Errorf("champion = %d, want nil for a season without a winner", *got)
	}
}

func TestClient_GetStandings_PlayoffPlaceholder(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/standings/season/289120/stage/289127?count=500", "standings_upcoming.json")

	got, err := c.GetStandings(t.Context(), 289120, 289127)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 4 {
		t.Fatalf("len(standings) = %d, want 4", len(got))
	}

	// FIFA lists a team still to be decided by a playoff under a label such
	// as "A4 - PO 1 (AUT/SLV)" instead of an ID, which maps to team 0.
	assertEqual(t, got[0].TeamID, uint(0))
	assertEqual(t, got[1].TeamID, uint(1882881))
}
