package entity

import "fifa-dataset/pkg/football"

type (
	// MatchAssist is the database row of the match assist table. EventID,
	// ScorerID, Minute and Period are the assisted goal's, which is how a row
	// lines up with its match_goal.
	MatchAssist struct {
		MatchDetailsKey
		EventID        uint   `db:"event_id"`
		ScorerID       uint   `db:"scorer_id"`
		AssistPlayerID uint   `db:"assist_player_id"`
		Minute         string `db:"minute"`
		Period         string `db:"period"`
	}
)

// NewMatchAssist maps the domain match assist to its database row.
func NewMatchAssist(mk football.MatchKey, a football.MatchAssist) MatchAssist {
	return MatchAssist{
		MatchDetailsKey: NewMatchDetailsKey(mk, a.TeamID),
		EventID:         a.EventID,
		ScorerID:        a.ScorerID,
		AssistPlayerID:  a.AssistPlayerID,
		Minute:          a.Minute,
		Period:          a.Period.String(),
	}
}

// ToDomain maps the database row back to its domain entity.
func (ma MatchAssist) ToDomain() football.MatchAssist {
	return football.MatchAssist{
		EventID:        ma.EventID,
		TeamID:         ma.TeamID,
		ScorerID:       ma.ScorerID,
		AssistPlayerID: ma.AssistPlayerID,
		Minute:         ma.Minute,
		Period:         football.ParseMatchPeriod(ma.Period),
	}
}

// TableName returns the name of the table the row is stored in.
func (ma MatchAssist) TableName() string {
	return "match_assist"
}
