package fifa

import (
	"fifa-dataset/pkg/football"
	"testing"
)

func TestClient_GetMatchDetails(t *testing.T) {
	c := newTestClient(t, "/live/football/400128145", "match_details.json")

	got, err := c.GetMatchDetails(400128145)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("len = %d, want 1", len(got))
	}

	response := got[0]

	assertEqual(t, response.ToDomain().MatchKey, football.MatchKey{
		MatchID:       400128145,
		CompetitionID: 17,
		SeasonID:      255711,
		StageID:       285077,
	})

	homeTeam := response.HomeTeam.ToDomain()
	if homeTeam.TeamID != 43922 {
		t.Errorf("HomeTeam.TeamID = %d, want 43922", homeTeam.TeamID)
	}
	if homeTeam.TeamName != "Argentina" {
		t.Errorf("HomeTeam.TeamName = %q, want %q", homeTeam.TeamName, "Argentina")
	}

	// Coaches/Staffs used to be hardcoded to nil in ToDomain regardless of
	// what FIFA sent — assert they're actually mapped now.
	if len(homeTeam.Coaches) != 2 {
		t.Fatalf("len(HomeTeam.Coaches) = %d, want 2", len(homeTeam.Coaches))
	}
	assertEqual(t, homeTeam.Coaches[0], football.MatchCoachDetails{
		CoachID:     "153933",
		CountryCode: "ARG",
		Name:        "Roberto AYALA",
		Alias:       "AYALA",
		Role:        1,
	})

	if homeTeam.Staffs == nil {
		t.Error("HomeTeam.Staffs = nil, want non-nil empty slice")
	}
	if len(homeTeam.Staffs) != 0 {
		t.Errorf("len(HomeTeam.Staffs) = %d, want 0", len(homeTeam.Staffs))
	}

	if len(homeTeam.Players) != 2 {
		t.Fatalf("len(HomeTeam.Players) = %d, want 2", len(homeTeam.Players))
	}
	assertEqual(t, homeTeam.Players[0], football.MatchPlayerDetails{
		Player: football.Player{
			PlayerID:  308300,
			Name:      "Emiliano MARTINEZ",
			ShortName: "MARTINEZ E.",
		},
		ShirtNumber: 23,
		Status:      football.MatchPlayerStatusStart,
		Captain:     false,
		Position:    football.Goalkeeper,
		FieldStatus: football.PlayerFieldStatusIn,
	})

	if len(homeTeam.Goals) != 1 {
		t.Fatalf("len(HomeTeam.Goals) = %d, want 1", len(homeTeam.Goals))
	}
	assertEqual(t, homeTeam.Goals[0], football.MatchGoalDetails{
		TeamID:         43922,
		PlayerID:       229397,
		Type:           football.GoalTypePenalty,
		AssistPlayerID: new(uint(297105)),
		Minute:         "23'",
		Period:         football.FirstHalf,
	})

	if len(homeTeam.Bookings) != 1 {
		t.Fatalf("len(HomeTeam.Bookings) = %d, want 1", len(homeTeam.Bookings))
	}
	assertEqual(t, homeTeam.Bookings[0], football.MatchBookingDetails{
		TeamID:   43922,
		PlayerID: new(uint(448252)),
		Card:     football.CardTypeYellow,
		Minute:   "45'+7'",
		Period:   football.FirstHalf,
	})

	if len(homeTeam.Substitutions) != 1 {
		t.Fatalf("len(HomeTeam.Substitutions) = %d, want 1", len(homeTeam.Substitutions))
	}
	assertEqual(t, homeTeam.Substitutions[0], football.MatchSubstitutionDetails{
		TeamID:             43922,
		PlayerOffID:        266800,
		PlayerOnID:         401204,
		Minute:             "64'",
		Period:             football.SecondHalf,
		Reason:             football.SubstitutionReasonUnknown,
		SubstitutePosition: football.UnknownPosition,
	})

	awayTeam := response.AwayTeam.ToDomain()
	if awayTeam.TeamID != 43946 {
		t.Errorf("AwayTeam.TeamID = %d, want 43946", awayTeam.TeamID)
	}
	if len(awayTeam.Coaches) != 2 {
		t.Fatalf("len(AwayTeam.Coaches) = %d, want 2", len(awayTeam.Coaches))
	}
	assertEqual(t, awayTeam.Coaches[0], football.MatchCoachDetails{
		CoachID:     "48455",
		CountryCode: "FRA",
		Name:        "Didier Deschamps",
		Alias:       "D. Deschamps",
		Role:        0,
	})
}

// TestClient_GetMatchDetails_OwnGoal covers the FIFA API's own-goal quirk:
// Argentina beat Australia 2-1 in the Qatar 2022 Round of 16, and Australia's
// goal was an own goal by Argentina's Enzo Fernandez. FIFA nests that goal
// under AwayTeam (Australia, the team actually credited with it), but the
// entry's IdTeam field still names Argentina — the scoring player's own
// team, not the credited one.
func TestClient_GetMatchDetails_OwnGoal(t *testing.T) {
	c := newTestClient(t, "/live/football/400128131", "match_details_own_goal.json")

	got, err := c.GetMatchDetails(400128131)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("len = %d, want 1", len(got))
	}

	awayTeam := got[0].AwayTeam.ToDomain()
	if awayTeam.TeamID != 43976 {
		t.Errorf("AwayTeam.TeamID = %d, want 43976", awayTeam.TeamID)
	}

	if len(awayTeam.Goals) != 1 {
		t.Fatalf("len(AwayTeam.Goals) = %d, want 1", len(awayTeam.Goals))
	}
	assertEqual(t, awayTeam.Goals[0], football.MatchGoalDetails{
		TeamID:         43922,
		PlayerID:       448252,
		Type:           football.GoalTypeOwn,
		AssistPlayerID: new(uint(308300)),
		Minute:         "77'",
		Period:         football.SecondHalf,
	})
}
