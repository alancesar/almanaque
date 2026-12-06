package fifa

import (
	"testing"
	"time"

	"fifa-dataset/pkg/football"
)

func TestClient_GetMatchTimeline(t *testing.T) {
	t.Parallel()

	c := newClientTestClient(t, "/timelines/400128145", "timelines.json")

	got, err := c.GetMatchTimeline(400128145)
	if err != nil {
		t.Fatal(err)
	}

	if got.MatchID != 400128145 {
		t.Errorf("MatchID = %d, want 400128145", got.MatchID)
	}

	if len(got.Events) != 19 {
		t.Fatalf("len(Events) = %d, want 19", len(got.Events))
	}

	// Kickoff: no team/player attached to a StartTime event.
	start := got.Events[0]
	if start.Type != football.StartTime {
		t.Errorf("Events[0].Type = %v, want StartTime", start.Type)
	}
	if start.Team != nil {
		t.Errorf("Events[0].Team = %v, want nil", *start.Team)
	}

	// A shot carries pitch and goal-frame position data.
	shot := got.Events[1]
	if shot.Type != football.Shot {
		t.Errorf("Events[1].Type = %v, want Shot", shot.Type)
	}
	if shot.Position == nil {
		t.Fatal("Events[1].Position = nil, want non-nil")
	}
	if shot.GoalPosition == nil {
		t.Fatal("Events[1].GoalPosition = nil, want non-nil")
	}

	// The opening penalty: Messi scores for Argentina in the first half.
	goal := got.Events[3]
	assertEqual(t, goal.Type, football.GoalFromPenalty)
	assertEqual(t, goal.Period, football.FirstHalf)
	assertEqual(t, goal.Team, new(football.Team{TeamID: 43922}))
	assertEqual(t, goal.Player, new(football.Player{PlayerID: 229397}))
	assertEqual(t, goal.SecondaryTeam, new(football.Team{TeamID: 43946}))
	wantDesc := "MESSI (Argentina) successfully converts the penalty!"
	if goal.Description == nil || *goal.Description != wantDesc {
		t.Errorf("Events[3].Description = %v, want %q", goal.Description, wantDesc)
	}

	wantTimestamp, _ := time.Parse(time.RFC3339, "2022-12-18T15:22:29.083Z")
	assertEqual(t, goal.Timestamp, wantTimestamp)

	// Final whistle, after the shootout: penalty score is 4-2 to Argentina.
	end := got.Events[len(got.Events)-1]
	assertEqual(t, end.Type, football.EndMatch)
	assertEqual(t, end.Period, football.FullTime)
	assertEqual(t, end.Score, football.Score{Home: 3, Away: 3})
	assertEqual(t, end.PenaltyScore, football.Score{Home: 4, Away: 2})
}
