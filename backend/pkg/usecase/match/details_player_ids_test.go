package match

import (
	"reflect"
	"testing"

	"almanaque/pkg/football"
)

func TestMatchDetailsPlayerIDs(t *testing.T) {
	t.Parallel()

	keeper, booked, on := uint(5), uint(6), uint(7)

	details := football.MatchDetails{
		HomeTeam: football.TeamSheet{
			Players:       []football.MatchPlayerDetails{{PlayerID: 1}},
			Goals:         []football.MatchGoalDetails{{PlayerID: 2, ConcededGoalkeeperID: &keeper}},
			Bookings:      []football.MatchBookingDetails{{PlayerID: &booked}, {}},
			Substitutions: []football.MatchSubstitutionDetails{{PlayerOffID: new(uint(3)), PlayerOnID: &on}, {PlayerOffID: new(uint(4))}},
		},
	}

	want := []uint{1, 2, 5, 6, 3, 7, 4}
	if got := matchDetailsPlayerIDs(details); !reflect.DeepEqual(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
}
