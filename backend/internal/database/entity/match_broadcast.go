package entity

import (
	"time"

	"almanaque/pkg/football"
)

type (
	// MatchBroadcast is the database row of a channel that shows a match in a
	// country.
	MatchBroadcast struct {
		MatchID     uint      `db:"match_id"`
		CountryCode string    `db:"country_code"`
		ChannelID   uint      `db:"channel_id"`
		Name        string    `db:"name"`
		LogoURL     string    `db:"logo_url"`
		URL         string    `db:"url"`
		CreatedAt   time.Time `db:"created_at"`
		UpdatedAt   time.Time `db:"updated_at"`
	}
)

// NewMatchBroadcast maps a domain broadcast to its database row.
func NewMatchBroadcast(b football.Broadcast) MatchBroadcast {
	return MatchBroadcast{
		MatchID:     b.MatchID,
		CountryCode: b.CountryCode,
		ChannelID:   b.ChannelID,
		Name:        b.Name,
		LogoURL:     b.LogoURL,
		URL:         b.URL,
	}
}

// ToDomain maps the database row back to its domain entity.
func (b MatchBroadcast) ToDomain() football.Broadcast {
	return football.Broadcast{
		MatchID:     b.MatchID,
		CountryCode: b.CountryCode,
		ChannelID:   b.ChannelID,
		Name:        b.Name,
		LogoURL:     b.LogoURL,
		URL:         b.URL,
	}
}
