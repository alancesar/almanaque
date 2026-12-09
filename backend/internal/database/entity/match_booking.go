package entity

import (
	"database/sql"

	"fifa-dataset/pkg/football"
)

type (
	// MatchBooking is the database row of the match booking table.
	MatchBooking struct {
		MatchDetailsKey
		// Order is the booking's 0-based position in FIFA's per-team
		// Bookings array. It's part of the primary key because FIFA gives
		// bookings no ID and a player can be booked more than once.
		Order    uint          `db:"sequence"`
		PlayerID sql.NullInt64 `db:"player_id"`
		Card     string        `db:"card"`
		Minute   string        `db:"minute"`
		Period   string        `db:"period"`
	}
)

// NewMatchBooking maps the domain match booking to its database row.
func NewMatchBooking(key MatchDetailsKey, b football.MatchBookingDetails) MatchBooking {
	return MatchBooking{
		MatchDetailsKey: key,
		Order:           b.Order,
		PlayerID:        nullUintPtr(b.PlayerID),
		Card:            b.Card.String(),
		Minute:          b.Minute,
		Period:          b.Period.String(),
	}
}

// ToDomain maps the database row back to its domain entity.
func (mb MatchBooking) ToDomain() football.MatchBookingDetails {
	return football.MatchBookingDetails{
		MatchEvent: football.MatchEvent{
			TeamID: mb.TeamID,
			Order:  mb.Order,
			Minute: mb.Minute,
			Period: football.ParseMatchPeriod(mb.Period),
		},
		PlayerID: uintPtr(mb.PlayerID),
		CoachID:  nil,
		StaffID:  nil,
		Card:     football.ParseCardType(mb.Card),
	}
}
