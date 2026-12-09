package entity

import (
	"fifa-dataset/pkg/football"
)

type (
	// CompetitionSummary is the row ListCompetitions reads: a competition
	// and its season, match and goal counts. It is a query result, not a
	// table of its own.
	CompetitionSummary struct {
		CompetitionID uint   `db:"competition_id"`
		Name          string `db:"name"`
		Gender        string `db:"gender"`
		AgeType       string `db:"age_type"`
		SeasonCount   uint   `db:"season_count"`
		MatchCount    uint   `db:"match_count"`
		GoalCount     uint   `db:"goal_count"`
	}
)

// ToDomain maps the row to its domain entity.
func (c CompetitionSummary) ToDomain() football.CompetitionSummary {
	return football.CompetitionSummary{
		Competition: football.Competition{
			CompetitionID: c.CompetitionID,
			Name:          c.Name,
			Gender:        football.ParseGender(c.Gender),
			AgeType:       football.ParseAgeType(c.AgeType),
		},
		Seasons: c.SeasonCount,
		Matches: c.MatchCount,
		Goals:   c.GoalCount,
	}
}
