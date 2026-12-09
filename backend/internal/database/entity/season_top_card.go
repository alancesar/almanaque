package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonTopCard is the database row of the season top card table.
	SeasonTopCard struct {
		SeasonID          uint `db:"season_id"`
		PlayerID          uint `db:"player_id"`
		TeamID            uint `db:"team_id"`
		Rank              uint `db:"rank"`
		MatchesPlayed     uint `db:"matches_played"`
		MinutesPlayed     uint `db:"minutes_played"`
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
		SeasonID:          c.SeasonID,
		PlayerID:          c.PlayerID,
		TeamID:            c.TeamID,
		Rank:              c.Rank,
		MatchesPlayed:     c.MatchesPlayed,
		MinutesPlayed:     c.MinutesPlayed,
		YellowCards:       c.YellowCards,
		DoubleYellowCards: c.DoubleYellowCards,
		RedCards:          c.RedCards,
		FoulsCommitted:    c.FoulsCommitted,
		FoulsSuffered:     c.FoulsSuffered,
	}
}

// ToDomain maps the database row back to its domain entity.
func (c SeasonTopCard) ToDomain() football.TopCard {
	return football.TopCard{
		SeasonID:          c.SeasonID,
		PlayerID:          c.PlayerID,
		TeamID:            c.TeamID,
		Rank:              c.Rank,
		MatchesPlayed:     c.MatchesPlayed,
		MinutesPlayed:     c.MinutesPlayed,
		YellowCards:       c.YellowCards,
		DoubleYellowCards: c.DoubleYellowCards,
		RedCards:          c.RedCards,
		FoulsCommitted:    c.FoulsCommitted,
		FoulsSuffered:     c.FoulsSuffered,
	}
}
