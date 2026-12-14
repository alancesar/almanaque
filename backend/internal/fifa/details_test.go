package fifa

import (
	"testing"

	"almanaque/pkg/football"
)

func TestClient_GetMatchDetails(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/live/football/400128131", "details.json")

	got, err := c.GetMatchDetails(t.Context(), 400128131)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got.MatchKey, football.MatchKey{
		MatchID:       400128131,
		CompetitionID: 17,
		SeasonID:      255711,
		StageID:       285073,
	})

	assertEqual(t, got.Officials, []football.MatchOfficial{
		{OfficialID: 327975, Type: football.OfficialTypeMain, Name: "Szymon MARCINIAK", ShortName: "S. Marciniak", CountryCode: "POL"},
		{OfficialID: 314292, Type: football.OfficialTypeLineman1, Name: "Pawel SOKOLNICKI", ShortName: "P. Sokolnicki", CountryCode: "POL"},
	})

	homeTeam := got.HomeTeam
	if homeTeam.TeamID != 43922 {
		t.Errorf("HomeTeam.TeamID = %d, want 43922", homeTeam.TeamID)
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
		Order:       0,
		PlayerID:    308300,
		ShirtNumber: 23,
		Status:      football.MatchPlayerStatusStart,
		Captain:     false,
		Position:    football.Goalkeeper,
		FieldStatus: football.PlayerFieldStatusIn,
		LineupX:     10,
		LineupY:     1,
	})

	if len(homeTeam.Goals) != 2 {
		t.Fatalf("len(HomeTeam.Goals) = %d, want 2", len(homeTeam.Goals))
	}
	assertEqual(t, homeTeam.Goals[0], football.MatchGoalDetails{
		MatchEvent: football.MatchEvent{
			TeamID: 43922,
			Order:  0,
			Minute: "35'",
			Period: football.FirstHalf,
		},
		PlayerID:             229397,
		Type:                 football.GoalTypeGoal,
		ConcededGoalkeeperID: new(uint(339117)),
	})
	assertEqual(t, homeTeam.Goals[1].Order, uint(1))

	if homeTeam.Bookings == nil {
		t.Error("HomeTeam.Bookings = nil, want non-nil empty slice")
	}
	if len(homeTeam.Bookings) != 0 {
		t.Errorf("len(HomeTeam.Bookings) = %d, want 0", len(homeTeam.Bookings))
	}

	if len(homeTeam.Substitutions) != 1 {
		t.Fatalf("len(HomeTeam.Substitutions) = %d, want 1", len(homeTeam.Substitutions))
	}
	assertEqual(t, homeTeam.Substitutions[0], football.MatchSubstitutionDetails{
		MatchEvent: football.MatchEvent{
			TeamID: 43922,
			Order:  0,
			Minute: "50'",
			Period: football.SecondHalf,
		},
		PlayerOffID:        new(uint(228537)),
		PlayerOnID:         new(uint(402921)),
		Reason:             football.SubstitutionReasonUnknown,
		SubstitutePosition: football.UnknownPosition,
	})

	awayTeam := got.AwayTeam
	if awayTeam.TeamID != 43976 {
		t.Errorf("AwayTeam.TeamID = %d, want 43976", awayTeam.TeamID)
	}
	if len(awayTeam.Coaches) != 2 {
		t.Fatalf("len(AwayTeam.Coaches) = %d, want 2", len(awayTeam.Coaches))
	}
	assertEqual(t, awayTeam.Coaches[0], football.MatchCoachDetails{
		CoachID:     "94505",
		CountryCode: "AUS",
		Name:        "Tony VIDMAR",
		Alias:       "Tony VIDMAR",
		Role:        1,
	})

	if len(awayTeam.Bookings) != 2 {
		t.Fatalf("len(AwayTeam.Bookings) = %d, want 2", len(awayTeam.Bookings))
	}
	assertEqual(t, awayTeam.Bookings[0], football.MatchBookingDetails{
		MatchEvent: football.MatchEvent{
			TeamID: 43976,
			Order:  0,
			Minute: "15'",
			Period: football.FirstHalf,
		},
		PlayerID: new(uint(355775)),
		Card:     football.CardTypeYellow,
	})
	assertEqual(t, awayTeam.Bookings[1].Order, uint(1))
}

// TestClient_GetMatchDetails_OwnGoal covers the FIFA API's own-goal quirk:
// Argentina beat Australia 2-1 in the Qatar 2022 Round of 16, and Australia's
// goal was an own goal by Argentina's Enzo Fernandez. FIFA nests that goal
// under AwayTeam (Australia, the team actually credited with it), but the
// entry's IDTeam field still names Argentina — the scoring player's own
// team, not the credited one.
func TestClient_GetMatchDetails_OwnGoal(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/live/football/400128131", "details.json")

	got, err := c.GetMatchDetails(t.Context(), 400128131)
	if err != nil {
		t.Fatal(err)
	}

	awayTeam := got.AwayTeam
	if awayTeam.TeamID != 43976 {
		t.Errorf("AwayTeam.TeamID = %d, want 43976", awayTeam.TeamID)
	}

	if len(awayTeam.Goals) != 1 {
		t.Fatalf("len(AwayTeam.Goals) = %d, want 1", len(awayTeam.Goals))
	}
	assertEqual(t, awayTeam.Goals[0], football.MatchGoalDetails{
		MatchEvent: football.MatchEvent{
			TeamID: 43922,
			Order:  0,
			Minute: "77'",
			Period: football.SecondHalf,
		},
		PlayerID:             448252,
		Type:                 football.GoalTypeOwn,
		ConcededGoalkeeperID: new(uint(308300)),
	})
}

// TestClient_GetMatchDetails_DoubleYellow covers another FIFA API quirk: a
// second yellow card that sends a player off is recorded as a plain Yellow
// booking rather than a DoubleYellow, with no accompanying Red entry. Brazil
// vs Côte d'Ivoire at the 2010 World Cup (match 300061488) is a real instance
// of this — Kaka's 87' booking is a second yellow, sent as Card: 1 (Yellow)
// by FIFA same as his 84' booking.
func TestClient_GetMatchDetails_DoubleYellow(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/live/football/300061488", "details_double_yellow.json")

	got, err := c.GetMatchDetails(t.Context(), 300061488)
	if err != nil {
		t.Fatal(err)
	}

	homeTeam := got.HomeTeam
	if len(homeTeam.Bookings) != 2 {
		t.Fatalf("len(HomeTeam.Bookings) = %d, want 2", len(homeTeam.Bookings))
	}
	assertEqual(t, homeTeam.Bookings[0], football.MatchBookingDetails{
		MatchEvent: football.MatchEvent{
			TeamID: 43924,
			Order:  0,
			Minute: "84'",
			Period: football.SecondHalf,
		},
		PlayerID: new(uint(184312)),
		Card:     football.CardTypeYellow,
	})
	assertEqual(t, homeTeam.Bookings[1], football.MatchBookingDetails{
		MatchEvent: football.MatchEvent{
			TeamID: 43924,
			Order:  1,
			Minute: "87'",
			Period: football.SecondHalf,
		},
		PlayerID: new(uint(184312)),
		Card:     football.CardTypeDoubleYellow,
	})

	// A different player's first yellow in the same match must stay Yellow.
	awayTeam := got.AwayTeam
	if len(awayTeam.Bookings) != 1 {
		t.Fatalf("len(AwayTeam.Bookings) = %d, want 1", len(awayTeam.Bookings))
	}
	assertEqual(t, awayTeam.Bookings[0].Card, football.CardTypeYellow)
}

func TestSubstitutionResponse_ToDomain_MissingPlayers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		off, on      string
		wantOff      *uint
		wantOn       *uint
		wantComplete bool
	}{
		{"both present", "10", "20", new(uint(10)), new(uint(20)), true},
		{"empty IdPlayerOn", "10", "", new(uint(10)), nil, false},
		{"empty IdPlayerOff", "", "20", nil, new(uint(20)), false},
		{"both empty", "", "", nil, nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := SubstitutionResponse{IDPlayerOff: tt.off, IDPlayerOn: tt.on}.ToDomain(3)

			assertEqual(t, got.PlayerOffID, tt.wantOff)
			assertEqual(t, got.PlayerOnID, tt.wantOn)

			if got.Complete() != tt.wantComplete {
				t.Errorf("Complete() = %v, want %v", got.Complete(), tt.wantComplete)
			}
		})
	}
}
