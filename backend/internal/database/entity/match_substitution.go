package entity

import (
	"database/sql"

	"fifa-dataset/pkg/football"
)

type (
	// MatchSubstitution is the database row of the match substitution table.
	MatchSubstitution struct {
		MatchDetailsKey
		// Order is the substitution's 0-based position in FIFA's per-team
		// Substitutions array. It's part of the primary key because FIFA
		// gives substitutions no ID.
		Order              uint          `db:"sequence"`
		PlayerOffID        uint          `db:"player_off_id"`
		PlayerOnID         sql.NullInt64 `db:"player_on_id"`
		Minute             string        `db:"minute"`
		Period             string        `db:"period"`
		Reason             string        `db:"reason"`
		SubstitutePosition string        `db:"substitute_position"`
	}
)

// NewMatchSubstitution maps the domain match substitution to its database row.
func NewMatchSubstitution(key MatchDetailsKey, s football.MatchSubstitutionDetails) MatchSubstitution {
	return MatchSubstitution{
		MatchDetailsKey:    key,
		Order:              s.Order,
		PlayerOffID:        s.PlayerOffID,
		PlayerOnID:         nullUintPtr(s.PlayerOnID),
		Minute:             s.Minute,
		Period:             s.Period.String(),
		Reason:             s.Reason.String(),
		SubstitutePosition: s.SubstitutePosition.String(),
	}
}

// ToDomain maps the database row back to its domain entity.
func (ms MatchSubstitution) ToDomain() football.MatchSubstitutionDetails {
	return football.MatchSubstitutionDetails{
		TeamID:             ms.TeamID,
		PlayerOffID:        ms.PlayerOffID,
		PlayerOnID:         uintPtr(ms.PlayerOnID),
		Order:              ms.Order,
		Minute:             ms.Minute,
		Period:             football.ParseMatchPeriod(ms.Period),
		Reason:             football.ParseSubstitutionReason(ms.Reason),
		SubstitutePosition: football.ParsePlayerPosition(ms.SubstitutePosition),
	}
}
