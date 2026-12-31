package entity

import (
	"database/sql"

	"almanaque/pkg/football"
)

type (
	// PlayerListing is a player row with the curated name player_metadata has
	// for it, NULL when it has none. It is a read model, not a table.
	PlayerListing struct {
		Player
		CuratedName      sql.NullString `db:"curated_name"`
		CuratedShortName sql.NullString `db:"curated_short_name"`
		FullName         sql.NullString `db:"full_name"`
	}
)

// ToDomain maps the row to its domain entity, the curated names over FIFA's.
func (p PlayerListing) ToDomain() football.Player {
	player := p.Player.ToDomain()

	if p.CuratedName.Valid {
		player.Name = p.CuratedName.String
	}

	if p.CuratedShortName.Valid {
		player.ShortName = p.CuratedShortName.String
	}

	player.FullName = p.FullName.String

	return player
}
