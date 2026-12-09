package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonTopAssist is the computed row of a season's assists ranking.
	SeasonTopAssist struct {
		SeasonPlayerRanking
		Goals   uint `db:"goals"`
		Assists uint `db:"assists"`
	}
)

// ToDomain maps the query row to its domain entity.
func (a SeasonTopAssist) ToDomain() football.TopAssist {
	return football.TopAssist{
		PlayerRanking: a.SeasonPlayerRanking.ToDomain(),
		Goals:         a.Goals,
		Assists:       a.Assists,
	}
}
