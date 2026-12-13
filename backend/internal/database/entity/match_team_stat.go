package entity

import "fifa-dataset/pkg/football"

type (
	// MatchTeamStat is the database row of the match_team_stat table: one metric
	// of one team in one match. TeamID 0 is the entry that belongs to no team.
	MatchTeamStat struct {
		MatchID uint    `db:"match_id"`
		TeamID  uint    `db:"team_id"`
		Name    string  `db:"name"`
		Value   float64 `db:"value"`
	}
)

// NewMatchTeamStat maps one metric of a team in a match to its database row.
func NewMatchTeamStat(matchID, teamID uint, s football.Statistic) MatchTeamStat {
	return MatchTeamStat{MatchID: matchID, TeamID: teamID, Name: s.Name, Value: s.Value}
}
