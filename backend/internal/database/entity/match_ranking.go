package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// MatchRanking is an upcoming match with the latest ranking points of both
	// sides.
	MatchRanking struct {
		MatchID     uint      `db:"match_id"`
		HomeTeamID  uint      `db:"home_team_id"`
		AwayTeamID  uint      `db:"away_team_id"`
		HomePoints  float64   `db:"home_points"`
		AwayPoints  float64   `db:"away_points"`
		PublishedAt time.Time `db:"published_at"`
	}
)

// ToDomain maps the row to its domain entity; the probability is left for the
// usecase to compute from the points.
func (m MatchRanking) ToDomain() football.MatchProbability {
	return football.MatchProbability{
		MatchID:     m.MatchID,
		HomeTeamID:  m.HomeTeamID,
		AwayTeamID:  m.AwayTeamID,
		HomePoints:  m.HomePoints,
		AwayPoints:  m.AwayPoints,
		PublishedAt: m.PublishedAt,
	}
}
