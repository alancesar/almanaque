package entity

import "fifa-dataset/pkg/football"

type (
	MatchGoal struct {
		MatchDetailsKey
		// Order is the goal's 0-based position in FIFA's per-team Goals
		// array. It's part of the primary key because FIFA gives goals no ID
		// and a player can score more than once.
		Order    uint `db:"sequence"`
		PlayerID uint `db:"player_id"`
		// PlayerTeamID is the scoring player's own team. It matches
		// MatchDetailsKey.TeamID for a normal goal, but differs from it for
		// an own goal (Type Own): TeamID stays the credited team (whichever
		// team's Goals array FIFA nested the entry under), while
		// PlayerTeamID names the team the player who put the ball in the
		// net actually plays for.
		PlayerTeamID   uint   `db:"player_team_id"`
		Type           string `db:"type"`
		AssistPlayerID *uint  `db:"assist_player_id"`
		Minute         string `db:"minute"`
		Period         string `db:"period"`
	}
)

func NewMatchGoal(key MatchDetailsKey, g football.MatchGoalDetails) MatchGoal {
	goal := MatchGoal{
		MatchDetailsKey: key,
		Order:           g.Order,
		PlayerID:        g.PlayerID,
		PlayerTeamID:    g.TeamID,
		Type:            g.Type.String(),
		Minute:          g.Minute,
		Period:          g.Period.String(),
	}

	if g.AssistPlayerID != nil {
		goal.AssistPlayerID = g.AssistPlayerID
	}

	return goal
}

func (mg MatchGoal) ToDomain() football.MatchGoalDetails {
	return football.MatchGoalDetails{
		TeamID:         mg.TeamID,
		PlayerID:       mg.PlayerID,
		Order:          mg.Order,
		Type:           football.ParseGoalType(mg.Type),
		AssistPlayerID: mg.AssistPlayerID,
		Minute:         mg.Minute,
		Period:         football.ParseMatchPeriod(mg.Period),
	}
}

func (mg MatchGoal) TableName() string {
	return "match_goal"
}
