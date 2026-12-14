package entity

import (
	"time"

	"almanaque/pkg/football"
)

type (
	// BroadcastCountry is the database row of a country whose broadcasts the
	// ingestion stores, with how many it has stored.
	BroadcastCountry struct {
		CountryCode string    `db:"country_code"`
		CreatedAt   time.Time `db:"created_at"`
		Matches     uint      `db:"matches"`
		Channels    uint      `db:"channels"`
	}
)

// ToDomain maps the database row back to its domain entity.
func (c BroadcastCountry) ToDomain() football.BroadcastCountry {
	return football.BroadcastCountry{
		CountryCode: c.CountryCode,
		CreatedAt:   c.CreatedAt,
		Matches:     c.Matches,
		Channels:    c.Channels,
	}
}
