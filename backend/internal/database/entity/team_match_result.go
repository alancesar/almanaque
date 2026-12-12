package entity

import "fifa-dataset/pkg/football"

type (
	// TeamMatchResult is the query result ListTeamMatchResults scans: a team
	// row with one played match seen from that team's side. It is a query
	// result, not a table of its own.
	TeamMatchResult struct {
		Team
		SeasonID     uint   `db:"season_id"`
		StageName    string `db:"stage_name"`
		StageOrder   uint   `db:"stage_order"`
		GoalsFor     uint   `db:"goals_for"`
		GoalsAgainst uint   `db:"goals_against"`
		ShootoutWon  bool   `db:"shootout_won"`
	}
)

// ToDomain maps the row to its domain entity.
func (r TeamMatchResult) ToDomain() football.TeamMatchResult {
	return football.TeamMatchResult{
		Team:         r.Team.ToDomain(),
		SeasonID:     r.SeasonID,
		StageName:    r.StageName,
		StageOrder:   r.StageOrder,
		GoalsFor:     r.GoalsFor,
		GoalsAgainst: r.GoalsAgainst,
		ShootoutWon:  r.ShootoutWon,
	}
}
