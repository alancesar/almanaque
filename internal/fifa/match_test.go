package fifa

import (
	"fifa-dataset/pkg/football"
	"testing"
	"time"
)

func TestClient_GetMatches(t *testing.T) {
	c := newTestClient(t, "/calendar/matches?idSeason=285023", "matches.json")

	got, err := c.GetMatches(285023)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 10 {
		t.Fatalf("len = %d, want 10", len(got))
	}

	date, _ := time.Parse(time.RFC3339, "2026-06-11T19:00:00Z")
	localDate, _ := time.Parse(time.RFC3339, "2026-06-11T13:00:00Z")
	groupID := uint(289275)
	winner := uint(43911)

	assertEqual(t, got[0], football.Match{
		MatchID:       400021443,
		CompetitionID: 17,
		SeasonID:      285023,
		StageID:       289273,
		GroupID:       &groupID,
		Attendance:    80824,
		Date:          date,
		LocalDate:     localDate,
		HomeTeam: football.MatchTeam{
			TeamID:  43911,
			Tactics: "4-1-2-3",
		},
		AwayTeam: football.MatchTeam{
			TeamID:  43883,
			Tactics: "5-3-2",
		},
		RegularScore: football.Score{
			Home: 2,
			Away: 0,
		},
		Stadium: football.Stadium{
			StadiumID:   400222084,
			Name:        "Mexico City Stadium",
			CityID:      400222094,
			CityName:    "Mexico City",
			CountryCode: "MEX",
		},
		MatchTime:       "98'",
		Winner:          &winner,
		PlaceHolderHome: "A1",
		PlaceHolderAway: "A2",
		MatchStatus:     football.MatchStatus(0),
		ResultType:      football.ResultType(1),
		MatchNumber:     1,
	})

	// The API sends null penalty scores for matches decided in regular time.
	if got[0].PenaltyShootoutScore != nil {
		t.Errorf("PenaltyShootoutScore = %v, want nil", got[0].PenaltyShootoutScore)
	}

	// Group A3 vs A4 (got[2]) ended in a draw: Winner is null.
	if got[2].Winner != nil {
		t.Errorf("Winner = %v, want nil", *got[2].Winner)
	}

	// Round of 32, GER 1(3)-1(4) PAR — decided on penalties.
	penaltyWinner := uint(43928)
	assertEqual(t, got[7].ResultType, football.ResultType(2))
	assertEqual(t, got[7].PenaltyShootoutScore, &football.Score{Home: 3, Away: 4})
	assertEqual(t, got[7].Winner, &penaltyWinner)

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
	if got[9].Winner != nil {
		t.Errorf("Winner = %v, want nil", *got[9].Winner)
	}
}
