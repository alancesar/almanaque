package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonPlayerRanking holds the key, rank and appearance columns shared by
	// every season_top_* player ranking entity.
	SeasonPlayerRanking struct {
		SeasonID      uint `db:"season_id"`
		PlayerID      uint `db:"player_id"`
		TeamID        uint `db:"team_id"`
		Rank          uint `db:"rank"`
		MatchesPlayed uint `db:"matches_played"`
		MinutesPlayed uint `db:"minutes_played"`
	}
)

// NewSeasonPlayerRanking maps the domain ranking header to its database columns.
func NewSeasonPlayerRanking(r football.PlayerRanking) SeasonPlayerRanking {
	return SeasonPlayerRanking{
		SeasonID:      r.SeasonID,
		PlayerID:      r.PlayerID,
		TeamID:        r.TeamID,
		Rank:          r.Rank,
		MatchesPlayed: r.MatchesPlayed,
		MinutesPlayed: r.MinutesPlayed,
	}
}

// ToDomain maps the database columns back to their domain ranking header.
func (r SeasonPlayerRanking) ToDomain() football.PlayerRanking {
	return football.PlayerRanking{
		SeasonID:      r.SeasonID,
		PlayerID:      r.PlayerID,
		TeamID:        r.TeamID,
		Rank:          r.Rank,
		MatchesPlayed: r.MatchesPlayed,
		MinutesPlayed: r.MinutesPlayed,
	}
}
