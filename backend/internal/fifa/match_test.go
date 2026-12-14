package fifa

import (
	"testing"
	"time"

	"almanaque/pkg/football"
)

func TestClient_GetMatches(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/calendar/matches?idSeason=285023&count=500", "matches.json")

	got, err := c.GetMatchesBySeasonID(t.Context(), 285023)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 10 {
		t.Fatalf("len = %d, want 10", len(got))
	}

	date, _ := time.Parse(time.RFC3339, "2026-06-11T19:00:00Z")
	localDate, _ := time.Parse(time.RFC3339, "2026-06-11T13:00:00Z")
	assertEqual(t, got[0], football.Match{
		MatchKey: football.MatchKey{
			MatchID:       400021443,
			CompetitionID: 17,
			SeasonID:      285023,
			StageID:       289273,
			GroupID:       new(uint(289275)),
		},
		Attendance: 80824,
		Date:       date,
		LocalDate:  localDate,
		HomeTeam: football.MatchTeam{
			TeamID:  43911,
			Tactics: new("4-1-2-3"),
		},
		AwayTeam: football.MatchTeam{
			TeamID:  43883,
			Tactics: new("5-3-2"),
		},
		RegularScore: football.Score{
			Home: 2,
			Away: 0,
		},
		Stadium: football.Stadium{
			StadiumID: 400222084,
			Name:      "Mexico City Stadium",
			CityID:    400222094,
		},
		MatchTime:       new("98'"),
		WinnerID:        new(uint(43911)),
		PlaceHolderHome: new("A1"),
		PlaceHolderAway: new("A2"),
		MatchStatus:     football.MatchStatus(0),
		ResultType:      football.ResultType(1),
		MatchNumber:     1,
		IFESID:          151600,
	})

	// The API sends null penalty scores for matches decided in regular time.
	if got[0].PenaltyShootoutScore != nil {
		t.Errorf("PenaltyShootoutScore = %v, want nil", got[0].PenaltyShootoutScore)
	}

	// The 2022 calendar sends 0/0 instead of null without a shootout; got[1]
	// mirrors that and must still read back as nil.
	if got[1].PenaltyShootoutScore != nil {
		t.Errorf("PenaltyShootoutScore = %v, want nil", got[1].PenaltyShootoutScore)
	}

	// Group A3 vs A4 (got[2]) ended in a draw: Winner is null.
	if got[2].WinnerID != nil {
		t.Errorf("Winner = %v, want nil", *got[2].WinnerID)
	}

	// Round of 32, GER 1(3)-1(4) PAR — decided on penalties.
	assertEqual(t, got[7].ResultType, football.ResultType(2))
	assertEqual(t, got[7].PenaltyShootoutScore, &football.Score{Home: 3, Away: 4})
	assertEqual(t, got[7].WinnerID, new(uint(43928)))

	// Knockout matches have no group: GroupID must be nil, not a zero-valued pointer.
	if got[7].GroupID != nil {
		t.Errorf("GroupID = %v, want nil", *got[7].GroupID)
	}

	// Quarter-final, NOR 1-2 ENG after extra time — no penalties.
	assertEqual(t, got[8].ResultType, football.ResultType(3))
	if got[8].PenaltyShootoutScore != nil {
		t.Errorf("PenaltyShootoutScore = %v, want nil", got[8].PenaltyShootoutScore)
	}

	// Semi-final ENG vs ARG hasn't been played: scores/attendance/winner are all null.
	assertEqual(t, got[9].MatchStatus, football.MatchStatus(1))
	assertEqual(t, got[9].RegularScore, football.Score{Home: 0, Away: 0})
	assertEqual(t, got[9].Attendance, uint(0))
	if got[9].WinnerID != nil {
		t.Errorf("Winner = %v, want nil", *got[9].WinnerID)
	}
}

func TestClient_GetMatches_Upcoming(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/calendar/matches?idSeason=289120&count=500", "matches_upcoming.json")

	got, err := c.GetMatchesBySeasonID(t.Context(), 289120)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 5 {
		t.Fatalf("len = %d, want 5", len(got))
	}

	for _, m := range got {
		assertEqual(t, m.MatchStatus, football.MatchStatusToBePlayed)
		assertEqual(t, m.Attendance, uint(0))
		assertEqual(t, m.RegularScore, football.Score{})
		assertEqual(t, m.WinnerID, (*uint)(nil))
		assertEqual(t, m.PenaltyShootoutScore, (*football.Score)(nil))
	}

	// Both sides known: Brazil v New Zealand, the Women's World Cup 2027 opener.
	assertEqual(t, got[0].HomeTeam.TeamID, uint(1882881))
	assertEqual(t, got[0].AwayTeam.TeamID, uint(1883725))

	// A playoff slot: Home is known, Away is null and only the placeholder says
	// who will play there.
	assertEqual(t, got[1].HomeTeam.TeamID, uint(1883726))
	assertEqual(t, got[1].AwayTeam.TeamID, uint(0))
	assertEqual(t, *got[1].PlaceHolderAway, "A4 - PO 1 (AUT/SLV)")

	// Knockout rounds have neither side yet.
	assertEqual(t, got[4].HomeTeam.TeamID, uint(0))
	assertEqual(t, got[4].AwayTeam.TeamID, uint(0))
	assertEqual(t, *got[4].PlaceHolderHome, "W61")
	assertEqual(t, *got[4].PlaceHolderAway, "W62")
}

func TestMatchResponse_ToDomain_BallPossession(t *testing.T) {
	t.Parallel()

	t.Run("sent", func(t *testing.T) {
		t.Parallel()

		got := MatchResponse{BallPossession: &BallPossessionResponse{OverallHome: 51.88, OverallAway: 48.12}}.ToDomain()

		if got.HomePossession == nil || *got.HomePossession != 51.88 {
			t.Errorf("HomePossession = %v, want 51.88", got.HomePossession)
		}

		if got.AwayPossession == nil || *got.AwayPossession != 48.12 {
			t.Errorf("AwayPossession = %v, want 48.12", got.AwayPossession)
		}
	})

	t.Run("null stays nil, not 0", func(t *testing.T) {
		t.Parallel()

		got := MatchResponse{}.ToDomain()

		if got.HomePossession != nil || got.AwayPossession != nil {
			t.Errorf("possession = %v / %v, want nil", got.HomePossession, got.AwayPossession)
		}
	})
}
