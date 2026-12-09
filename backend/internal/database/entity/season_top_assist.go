package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonTopAssist is the computed row of a season's assists ranking.
	SeasonTopAssist struct {
		SeasonID      uint `db:"season_id"`
		PlayerID      uint `db:"player_id"`
		TeamID        uint `db:"team_id"`
		Rank          uint `db:"rank"`
		MatchesPlayed uint `db:"matches_played"`
		MinutesPlayed uint `db:"minutes_played"`
		Goals         uint `db:"goals"`
		Assists       uint `db:"assists"`
	}
)

// ToDomain maps the query row to its domain entity.
func (a SeasonTopAssist) ToDomain() football.TopAssist {
	return football.TopAssist{
		SeasonID:      a.SeasonID,
		PlayerID:      a.PlayerID,
		TeamID:        a.TeamID,
		Rank:          a.Rank,
		MatchesPlayed: a.MatchesPlayed,
		MinutesPlayed: a.MinutesPlayed,
		Goals:         a.Goals,
		Assists:       a.Assists,
	}
}
