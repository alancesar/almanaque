package entity

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// TeamRanking is the database row of the team ranking table.
	TeamRanking struct {
		TeamID       uint      `db:"team_id"`
		PublishedAt  time.Time `db:"published_at"`
		CountryCode  string    `db:"country_code"`
		Gender       uint      `db:"gender"`
		Rank         uint      `db:"rank"`
		Points       float64   `db:"points"`
		RatedMatches uint      `db:"rated_matches"`
	}
)

// NewTeamRanking maps the domain team ranking to its database row.
func NewTeamRanking(r football.TeamRanking) TeamRanking {
	return TeamRanking{
		TeamID:       r.TeamID,
		PublishedAt:  r.PublishedAt,
		CountryCode:  r.CountryCode,
		Gender:       uint(r.Gender),
		Rank:         r.Rank,
		Points:       r.Points,
		RatedMatches: r.RatedMatches,
	}
}
