package entity

import "fifa-dataset/pkg/football"

type (
	// MatchPlayer is the database row of the match player table.
	MatchPlayer struct {
		MatchDetailsKey
		// Order is the player's 0-based position in FIFA's per-team Players
		// array. It's part of the primary key because FIFA gives players no ID
		// within a match.
		Order       uint    `db:"sequence"`
		PlayerID    uint    `db:"player_id"`
		ShirtNumber uint    `db:"shirt_number"`
		Status      string  `db:"status"`
		Captain     bool    `db:"captain"`
		Position    string  `db:"position"`
		FieldStatus string  `db:"field_status"`
		LineupX     float32 `db:"lineup_x"`
		LineupY     float32 `db:"lineup_y"`
	}
)

// NewMatchPlayer maps the domain match player to its database row.
func NewMatchPlayer(key MatchDetailsKey, p football.MatchPlayerDetails) MatchPlayer {
	return MatchPlayer{
		MatchDetailsKey: key,
		Order:           p.Order,
		PlayerID:        p.PlayerID,
		ShirtNumber:     p.ShirtNumber,
		Status:          p.Status.String(),
		Captain:         p.Captain,
		Position:        p.Position.String(),
		FieldStatus:     p.FieldStatus.String(),
		LineupX:         p.LineupX,
		LineupY:         p.LineupY,
	}
}

// ToDomain maps the database row back to its domain entity.
func (mp MatchPlayer) ToDomain() football.MatchPlayerDetails {
	return football.MatchPlayerDetails{
		Order:       mp.Order,
		PlayerID:    mp.PlayerID,
		ShirtNumber: mp.ShirtNumber,
		Status:      football.ParseMatchPlayerStatus(mp.Status),
		Captain:     mp.Captain,
		Position:    football.ParsePlayerPosition(mp.Position),
		FieldStatus: football.ParsePlayerFieldStatus(mp.FieldStatus),
		LineupX:     mp.LineupX,
		LineupY:     mp.LineupY,
	}
}

// TableName returns the name of the table the row is stored in.
func (mp MatchPlayer) TableName() string {
	return "match_player"
}

// InitTeamSheet returns an empty team sheet for team, with every list allocated
// so it marshals as [] rather than null.
func InitTeamSheet(team football.MatchTeam) football.TeamSheet {
	return football.TeamSheet{
		TeamID:        team.TeamID,
		Coaches:       make([]football.MatchCoachDetails, 0),
		Players:       make([]football.MatchPlayerDetails, 0),
		Staffs:        make([]football.MatchStaffDetails, 0),
		Goals:         make([]football.MatchGoalDetails, 0),
		Bookings:      make([]football.MatchBookingDetails, 0),
		Substitutions: make([]football.MatchSubstitutionDetails, 0),
	}
}
