package entity

import "fifa-dataset/pkg/football"

type (
	// SeasonTopScorer is the database row of the season top scorer table.
	SeasonTopScorer struct {
		SeasonID         uint `db:"season_id"`
		PlayerID         uint `db:"player_id"`
		TeamID           uint `db:"team_id"`
		Rank             uint `db:"rank"`
		MatchesPlayed    uint `db:"matches_played"`
		MinutesPlayed    uint `db:"minutes_played"`
		Goals            uint `db:"goals"`
		Assists          uint `db:"assists"`
		PenaltyGoals     uint `db:"penalty_goals"`
		Attempts         uint `db:"attempts"`
		AttemptsOnTarget uint `db:"attempts_on_target"`
	}
)

// NewSeasonTopScorer maps the domain top scorer to its database row.
func NewSeasonTopScorer(t football.TopScorer) SeasonTopScorer {
	return SeasonTopScorer{
		SeasonID:         t.SeasonID,
		PlayerID:         t.PlayerID,
		TeamID:           t.TeamID,
		Rank:             t.Rank,
		MatchesPlayed:    t.MatchesPlayed,
		MinutesPlayed:    t.MinutesPlayed,
		Goals:            t.Goals,
		Assists:          t.Assists,
		PenaltyGoals:     t.PenaltyGoals,
		Attempts:         t.Attempts,
		AttemptsOnTarget: t.AttemptsOnTarget,
	}
}

// TableName returns the name of the table the row is stored in.
func (t SeasonTopScorer) TableName() string {
	return "season_top_scorer"
}

// ToDomain maps the database row back to its domain entity.
func (t SeasonTopScorer) ToDomain() football.TopScorer {
	return football.TopScorer{
		SeasonID:         t.SeasonID,
		PlayerID:         t.PlayerID,
		TeamID:           t.TeamID,
		Rank:             t.Rank,
		MatchesPlayed:    t.MatchesPlayed,
		MinutesPlayed:    t.MinutesPlayed,
		Goals:            t.Goals,
		Assists:          t.Assists,
		PenaltyGoals:     t.PenaltyGoals,
		Attempts:         t.Attempts,
		AttemptsOnTarget: t.AttemptsOnTarget,
	}
}
