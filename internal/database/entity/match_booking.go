package entity

import "fifa-dataset/pkg/football"

type (
	// MatchBooking is the database row of the match booking table.
	MatchBooking struct {
		MatchDetailsKey
		// Order is the booking's 0-based position in FIFA's per-team
		// Bookings array. It's part of the primary key because FIFA gives
		// bookings no ID and a player can be booked more than once.
		Order    uint   `db:"sequence"`
		PlayerID *uint  `db:"player_id"`
		Card     string `db:"card"`
		Minute   string `db:"minute"`
		Period   string `db:"period"`
	}
)

// NewMatchBooking maps the domain match booking to its database row.
func NewMatchBooking(key MatchDetailsKey, b football.MatchBookingDetails) MatchBooking {
	booking := MatchBooking{
		MatchDetailsKey: key,
		Order:           b.Order,
		Card:            b.Card.String(),
		Minute:          b.Minute,
		Period:          b.Period.String(),
	}

	if b.PlayerID != nil {
		booking.PlayerID = b.PlayerID
	}

	return booking
}

// ToDomain maps the database row back to its domain entity.
func (mb MatchBooking) ToDomain() football.MatchBookingDetails {
	return football.MatchBookingDetails{
		TeamID:   mb.TeamID,
		PlayerID: mb.PlayerID,
		Order:    mb.Order,
		CoachID:  nil,
		StaffID:  nil,
		Card:     football.ParseCardType(mb.Card),
		Minute:   mb.Minute,
		Period:   football.ParseMatchPeriod(mb.Period),
	}
}

// TableName returns the name of the table the row is stored in.
func (mb MatchBooking) TableName() string {
	return "match_booking"
}
