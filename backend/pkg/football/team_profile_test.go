package football_test

import (
	"testing"

	"almanaque/pkg/football"
)

func TestBuildTeamProfiles(t *testing.T) {
	t.Parallel()

	entry := func(teamID, matches uint, value float64) football.TeamStatRankingEntry {
		return football.TeamStatRankingEntry{Team: football.Team{TeamID: teamID}, MatchesPlayed: matches, Value: value}
	}

	got := football.BuildTeamProfiles(map[string][]football.TeamStatRankingEntry{
		"sprints":          {entry(9, 4, 400), entry(3, 2, 300)},
		"forced-turnovers": {entry(9, 4, 40), entry(3, 2, 0)},
		// Not a profile metric: must not show up.
		"goals-conceded": {entry(9, 4, 1)},
	})

	if len(got) != 2 || got[0].Team.TeamID != 3 || got[1].Team.TeamID != 9 {
		t.Fatalf("profiles = %+v, want teams 3 and 9 in id order", got)
	}

	// Team 3 sprints 150 a match against team 9's 100; its zero forced turnovers
	// are FIFA's "no data" and are left out, not ranked last.
	if len(got[0].Metrics) != 1 || got[0].Metrics[0].Key != "sprints" || got[0].Metrics[0].Rank != 1 || got[0].Metrics[0].Of != 2 {
		t.Errorf("team 3 metrics = %+v", got[0].Metrics)
	}

	if got[0].MatchesPlayed != 2 || got[1].MatchesPlayed != 4 {
		t.Errorf("matches played = %d and %d, want 2 and 4", got[0].MatchesPlayed, got[1].MatchesPlayed)
	}

	keys := make([]string, 0, len(got[1].Metrics))
	for _, m := range got[1].Metrics {
		keys = append(keys, m.Key)
	}

	// Display order: the threat group (forced turnovers) before the physical one (sprints).
	if len(keys) != 2 || keys[0] != "forced-turnovers" || keys[1] != "sprints" {
		t.Errorf("team 9 keys = %v, want forced-turnovers then sprints", keys)
	}

	if len(football.BuildTeamProfiles(nil)) != 0 {
		t.Error("nil input should build no profiles")
	}
}
