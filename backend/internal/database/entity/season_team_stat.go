package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonTeamStat is the database row of the season_team_stat table: one
	// metric of one team over a season.
	SeasonTeamStat struct {
		SeasonID uint    `db:"season_id"`
		TeamID   uint    `db:"team_id"`
		Name     string  `db:"name"`
		Value    float64 `db:"value"`
	}
)

// NewSeasonTeamStat maps one metric of a team over a season to its database row.
func NewSeasonTeamStat(seasonID, teamID uint, s football.Statistic) SeasonTeamStat {
	return SeasonTeamStat{SeasonID: seasonID, TeamID: teamID, Name: s.Name, Value: s.Value}
}
