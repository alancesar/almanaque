package entity

import "fifa-dataset/pkg/football"

type (
	MatchSubstitution struct {
		MatchDetailsKey
		// Order is the substitution's 0-based position in FIFA's per-team
		// Substitutions array. It's part of the primary key because FIFA
		// gives substitutions no ID.
		Order              uint   `db:"sequence"`
		PlayerOffID        uint   `db:"player_off_id"`
		PlayerOnID         *uint  `db:"player_on_id"`
		Minute             string `db:"minute"`
		Period             string `db:"period"`
		Reason             string `db:"reason"`
		SubstitutePosition string `db:"substitute_position"`
	}
)

func NewMatchSubstitution(key MatchDetailsKey, s football.MatchSubstitutionDetails) MatchSubstitution {
	substitution := MatchSubstitution{
		MatchDetailsKey:    key,
		Order:              s.Order,
		PlayerOffID:        s.PlayerOffID,
		Minute:             s.Minute,
		Period:             s.Period.String(),
		Reason:             s.Reason.String(),
		SubstitutePosition: s.SubstitutePosition.String(),
	}

	if s.PlayerOnID != nil {
		substitution.PlayerOnID = s.PlayerOnID
	}

	return substitution
}

func (ms MatchSubstitution) ToDomain() football.MatchSubstitutionDetails {
	return football.MatchSubstitutionDetails{
		TeamID:             ms.TeamID,
		PlayerOffID:        ms.PlayerOffID,
		PlayerOnID:         ms.PlayerOnID,
		Order:              ms.Order,
		Minute:             ms.Minute,
		Period:             football.ParseMatchPeriod(ms.Period),
		Reason:             football.ParseSubstitutionReason(ms.Reason),
		SubstitutePosition: football.ParsePlayerPosition(ms.SubstitutePosition),
	}
}

func (ms MatchSubstitution) TableName() string {
	return "match_substitution"
}
