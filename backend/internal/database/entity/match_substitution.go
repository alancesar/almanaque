package entity

import (
	"almanaque/pkg/football"
)

type (
	// MatchSubstitution is the database row of the match substitution table.
	MatchSubstitution struct {
		MatchDetailsKey
		// Order is the substitution's 0-based position in FIFA's per-team
		// Substitutions array. It's part of the primary key because FIFA
		// gives substitutions no ID.
		Order              uint   `db:"sequence"`
		PlayerOffID        uint   `db:"player_off_id"`
		PlayerOnID         uint   `db:"player_on_id"`
		Minute             string `db:"minute"`
		Period             string `db:"period"`
		Reason             string `db:"reason"`
		SubstitutePosition string `db:"substitute_position"`
	}
)

// NewMatchSubstitution maps a complete domain match substitution to its
// database row; one missing a player goes through NewMatchSubstitutionReview.
func NewMatchSubstitution(key MatchDetailsKey, s football.MatchSubstitutionDetails) MatchSubstitution {
	return MatchSubstitution{
		MatchDetailsKey:    key,
		Order:              s.Order,
		PlayerOffID:        uintVal(nullUintPtr(s.PlayerOffID)),
		PlayerOnID:         uintVal(nullUintPtr(s.PlayerOnID)),
		Minute:             s.Minute,
		Period:             s.Period.String(),
		Reason:             s.Reason.String(),
		SubstitutePosition: s.SubstitutePosition.String(),
	}
}

// ToDomain maps the database row back to its domain entity.
func (ms MatchSubstitution) ToDomain() football.MatchSubstitutionDetails {
	return football.MatchSubstitutionDetails{
		MatchEvent: football.MatchEvent{
			TeamID: ms.TeamID,
			Order:  ms.Order,
			Minute: ms.Minute,
			Period: football.ParseMatchPeriod(ms.Period),
		},
		PlayerOffID:        &ms.PlayerOffID,
		PlayerOnID:         &ms.PlayerOnID,
		Reason:             football.ParseSubstitutionReason(ms.Reason),
		SubstitutePosition: football.ParsePlayerPosition(ms.SubstitutePosition),
	}
}
