package entity

import (
	"database/sql"
	"time"

	"almanaque/pkg/football"
)

type (
	// MatchSubstitutionReview is the database row of the match substitution
	// review table: a substitution FIFA sent without one of its players. The
	// side FIFA did send is filled, the other is NULL.
	MatchSubstitutionReview struct {
		MatchDetailsKey
		Order              uint          `db:"sequence"`
		PlayerOffID        sql.NullInt64 `db:"player_off_id"`
		PlayerOnID         sql.NullInt64 `db:"player_on_id"`
		Minute             string        `db:"minute"`
		Period             string        `db:"period"`
		Reason             string        `db:"reason"`
		SubstitutePosition string        `db:"substitute_position"`
		CreatedAt          time.Time     `db:"created_at"`
		UpdatedAt          time.Time     `db:"updated_at"`
	}
)

// NewMatchSubstitutionReview maps an incomplete domain match substitution to
// its review row.
func NewMatchSubstitutionReview(key MatchDetailsKey, s football.MatchSubstitutionDetails) MatchSubstitutionReview {
	return MatchSubstitutionReview{
		MatchDetailsKey:    key,
		Order:              s.Order,
		PlayerOffID:        nullUintPtr(s.PlayerOffID),
		PlayerOnID:         nullUintPtr(s.PlayerOnID),
		Minute:             s.Minute,
		Period:             s.Period.String(),
		Reason:             s.Reason.String(),
		SubstitutePosition: s.SubstitutePosition.String(),
	}
}
