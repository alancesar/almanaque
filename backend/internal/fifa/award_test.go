package fifa

import (
	"fmt"
	"testing"

	"fifa-dataset/pkg/football"
)

func TestClient_GetSeasonAwards(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		seasonID uint
		fixture  string
		want     []football.SeasonAward
	}{
		{
			name:     "Qatar 2022 drops fair play and standings",
			seasonID: 255711,
			fixture:  "awards_255711.json",
			want: []football.SeasonAward{
				{SeasonID: 255711, Kind: football.GoldenBall, PlayerID: 229397, TeamID: 43922, Position: 1},
				{SeasonID: 255711, Kind: football.GoldenGlove, PlayerID: 308300, TeamID: 43922, Position: 1},
				{SeasonID: 255711, Kind: football.GoldenBoot, PlayerID: 389867, TeamID: 43946, Position: 1},
			},
		},
		{
			name:     "Chile 1962 keeps every shared Golden Boot and the young player",
			seasonID: 21,
			fixture:  "awards_21.json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := newClientTestClient(t, fmt.Sprintf("/award/season/%d?count=100", tt.seasonID), tt.fixture)

			got, err := c.GetSeasonAwards(t.Context(), tt.seasonID)
			if err != nil {
				t.Fatal(err)
			}

			if tt.want != nil {
				assertEqual(t, got, tt.want)
				return
			}

			boots, young := 0, 0

			for _, award := range got {
				switch award.Kind {
				case football.GoldenBoot:
					boots++
				case football.YoungPlayer:
					young++
				default:
					t.Errorf("unexpected award kind %v", award.Kind)
				}
			}

			if boots != 6 || young != 1 {
				t.Errorf("golden boots = %d, young players = %d, want 6 and 1", boots, young)
			}
		})
	}
}
