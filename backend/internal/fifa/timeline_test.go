package fifa

import (
	"encoding/json"
	"testing"

	"fifa-dataset/pkg/football"
)

func TestClient_GetMatchTimeline(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/timelines/400128145", "timeline_final_2022.json")

	got, err := c.GetMatchTimeline(t.Context(), 400128145)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, got.MatchKey, football.MatchKey{
		MatchID:       400128145,
		CompetitionID: 17,
		SeasonID:      255711,
		StageID:       285077,
	})

	// Three penalties in play (Messi 23', Mbappé 80' and 118'), then the
	// shootout in kick order, with Coman saved and Tchouaméni off target.
	type kick struct {
		playerID uint
		outcome  football.PenaltyOutcome
		period   football.MatchPeriod
		score    football.Score
	}
	want := []kick{
		{229397, football.PenaltyOutcomeScored, football.FirstHalf, football.Score{}},
		{389867, football.PenaltyOutcomeScored, football.SecondHalf, football.Score{}},
		{389867, football.PenaltyOutcomeScored, football.ExtraSecondHalf, football.Score{}},
		{389867, football.PenaltyOutcomeScored, football.PenaltyShootout, football.Score{Home: 0, Away: 1}},
		{229397, football.PenaltyOutcomeScored, football.PenaltyShootout, football.Score{Home: 1, Away: 1}},
		{401460, football.PenaltyOutcomeSaved, football.PenaltyShootout, football.Score{Home: 1, Away: 1}},
		{392905, football.PenaltyOutcomeScored, football.PenaltyShootout, football.Score{Home: 2, Away: 1}},
		{405893, football.PenaltyOutcomeOffTarget, football.PenaltyShootout, football.Score{Home: 2, Away: 1}},
		{332847, football.PenaltyOutcomeScored, football.PenaltyShootout, football.Score{Home: 3, Away: 1}},
		{430696, football.PenaltyOutcomeScored, football.PenaltyShootout, football.Score{Home: 3, Away: 2}},
		{402926, football.PenaltyOutcomeScored, football.PenaltyShootout, football.Score{Home: 4, Away: 2}},
	}

	if len(got.Penalties) != len(want) {
		t.Fatalf("len(Penalties) = %d, want %d", len(got.Penalties), len(want))
	}

	for i, w := range want {
		p := got.Penalties[i]
		assertEqual(t, kick{p.PlayerID, p.Outcome, p.Period, p.ShootoutScore}, w)
		assertEqual(t, p.Order, uint(i))
	}

	assertEqual(t, got.Penalties[0], football.MatchPenalty{
		MatchEvent: football.MatchEvent{
			TeamID: 43922,
			Order:  0,
			Minute: "23'",
			Period: football.FirstHalf,
		},
		EventID:      18191500000354,
		PlayerID:     229397,
		GoalkeeperID: new(uint(297105)),
		Outcome:      football.PenaltyOutcomeScored,
	})

	// 2022 shape: the assist event's IDSubPlayer is the scorer, and the goal
	// right after it names the beaten goalkeeper. Messi's 108' goal has no
	// assist event, so it has no assist.
	assertEqual(t, got.Assists, []football.MatchAssist{
		{
			EventID:        18191500000535,
			TeamID:         43922,
			ScorerID:       266800,
			AssistPlayerID: 430628,
			Minute:         "36'",
			Period:         football.FirstHalf,
		},
		{
			EventID:        18191500001353,
			TeamID:         43946,
			ScorerID:       389867,
			AssistPlayerID: 403109,
			Minute:         "81'",
			Period:         football.SecondHalf,
		},
	})
}

func TestMatchTimelineResponse_ToDomain(t *testing.T) {
	t.Parallel()

	t.Run("2026 assist names no scorer and a shot sits before the goal", func(t *testing.T) {
		t.Parallel()

		got := readTimelineFixture(t, "timeline_2026.json")

		assertEqual(t, got.Penalties, []football.MatchPenalty{})
		assertEqual(t, got.Assists, []football.MatchAssist{{
			EventID:        567795778,
			TeamID:         43969,
			ScorerID:       405545,
			AssistPlayerID: 447855,
			Minute:         "106'",
			Period:         football.ExtraSecondHalf,
		}})
	})

	t.Run("shootout kick off the post", func(t *testing.T) {
		t.Parallel()

		got := readTimelineFixture(t, "timeline_post.json")

		outcomes := make([]football.PenaltyOutcome, len(got.Penalties))
		for i, p := range got.Penalties {
			outcomes[i] = p.Outcome
		}

		assertEqual(t, outcomes, []football.PenaltyOutcome{
			football.PenaltyOutcomeSaved,
			football.PenaltyOutcomeScored,
			football.PenaltyOutcomeSaved,
			football.PenaltyOutcomeScored,
			football.PenaltyOutcomeScored,
			football.PenaltyOutcomeHitPost,
			football.PenaltyOutcomeSaved,
			football.PenaltyOutcomeScored,
		})
		assertEqual(t, len(got.Assists), 2)
	})

	t.Run("own goal gets no assist", func(t *testing.T) {
		t.Parallel()

		got := readTimelineFixture(t, "timeline_own_goal.json")

		assertEqual(t, got.GroupID, new(uint(285070)))
		assertEqual(t, got.Assists, []football.MatchAssist{{
			EventID:        18188600000359,
			TeamID:         43872,
			ScorerID:       401885,
			AssistPlayerID: 400721,
			Minute:         "23'",
			Period:         football.FirstHalf,
		}})
	})

	t.Run("1990 penalties have no goalkeeper", func(t *testing.T) {
		t.Parallel()

		got := readTimelineFixture(t, "timeline_1990.json")

		if len(got.Penalties) != 3 {
			t.Fatalf("len(Penalties) = %d, want 3", len(got.Penalties))
		}

		for i, p := range got.Penalties {
			if p.GoalkeeperID != nil {
				t.Errorf("Penalties[%d].GoalkeeperID = %d, want nil", i, *p.GoalkeeperID)
			}
		}

		assertEqual(t, got.Assists, []football.MatchAssist{})
	})
}

func readTimelineFixture(t *testing.T, fixture string) football.MatchTimeline {
	t.Helper()

	body, err := fixtures.ReadFile("testdata/" + fixture)
	if err != nil {
		t.Fatal(err)
	}

	var response MatchTimelineResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatal(err)
	}

	return response.ToDomain()
}
