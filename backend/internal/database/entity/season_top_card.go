package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonTopCard is the database row of the season top card table.
	SeasonTopCard struct {
		SeasonPlayerRanking
		YellowCards       uint `db:"yellow_cards"`
		DoubleYellowCards uint `db:"double_yellow_cards"`
		RedCards          uint `db:"red_cards"`
		FoulsCommitted    uint `db:"fouls_committed"`
		FoulsSuffered     uint `db:"fouls_suffered"`
	}
)

// NewSeasonTopCard maps the domain top card to its database row.
func NewSeasonTopCard(c football.TopCard) SeasonTopCard {
	return SeasonTopCard{
		SeasonPlayerRanking: NewSeasonPlayerRanking(c.PlayerRanking),
		YellowCards:         c.YellowCards,
		DoubleYellowCards:   c.DoubleYellowCards,
		RedCards:            c.RedCards,
		FoulsCommitted:      c.FoulsCommitted,
		FoulsSuffered:       c.FoulsSuffered,
	}
}

// ToDomain maps the database row back to its domain entity.
func (c SeasonTopCard) ToDomain() football.TopCard {
	return football.TopCard{
		PlayerRanking:     c.SeasonPlayerRanking.ToDomain(),
		YellowCards:       c.YellowCards,
		DoubleYellowCards: c.DoubleYellowCards,
		RedCards:          c.RedCards,
		FoulsCommitted:    c.FoulsCommitted,
		FoulsSuffered:     c.FoulsSuffered,
	}
}
