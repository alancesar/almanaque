package model

import "fifa-dataset/pkg/football"

type (
	MatchDetailsKey struct {
		MatchID       uint  `db:"match_id"`
		CompetitionID uint  `db:"competition_id"`
		SeasonID      uint  `db:"season_id"`
		StageID       uint  `db:"stage_id"`
		GroupID       *uint `db:"group_id"`
		TeamID        uint  `db:"team_id"`
	}

	MatchPlayer struct {
		MatchDetailsKey
		// Order is the player's 0-based position in FIFA's per-team Players
		// array. It's part of the primary key because FIFA gives players no ID
		// within a match.
		Order       uint   `db:"sequence"`
		PlayerID    uint   `db:"player_id"`
		ShirtNumber uint   `db:"shirt_number"`
		Status      string `db:"status"`
		Captain     bool   `db:"captain"`
		Position    string `db:"position"`
		FieldStatus string `db:"field_status"`
	}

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

func NewMatchDetailsKey(mk football.MatchKey, teamID uint) MatchDetailsKey {
	return MatchDetailsKey{
		MatchID:       mk.MatchID,
		CompetitionID: mk.CompetitionID,
		SeasonID:      mk.SeasonID,
		StageID:       mk.StageID,
		GroupID:       mk.GroupID,
		TeamID:        teamID,
	}
}

func NewMatchPlayer(key MatchDetailsKey, p football.MatchPlayerDetails) MatchPlayer {
	return MatchPlayer{
		MatchDetailsKey: key,
		Order:           p.Order,
		PlayerID:        p.PlayerID,
		ShirtNumber:     p.ShirtNumber,
		Status:          p.Status.String(),
		Captain:         p.Captain,
		Position:        p.Position.String(),
		FieldStatus:     p.FieldStatus.String(),
	}
}

func (mp MatchPlayer) ToDomain() football.MatchPlayerDetails {
	return football.MatchPlayerDetails{
		Order:       mp.Order,
		PlayerID:    mp.PlayerID,
		ShirtNumber: mp.ShirtNumber,
		Status:      football.ParseMatchPlayerStatus(mp.Status),
		Captain:     mp.Captain,
		Position:    football.ParsePlayerPosition(mp.Position),
		FieldStatus: football.ParsePlayerFieldStatus(mp.FieldStatus),
	}
}

func (mp MatchPlayer) TableName() string {
	return "match_player"
}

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

func (mb MatchBooking) TableName() string {
	return "match_booking"
}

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

func InitMatchTeamDetails(team football.MatchTeam) football.MatchTeamDetails {
	return football.MatchTeamDetails{
		TeamID:        team.GetTeamID(),
		Coaches:       make([]football.MatchCoachDetails, 0),
		Players:       make([]football.MatchPlayerDetails, 0),
		Staffs:        make([]football.MatchStaffDetails, 0),
		Goals:         make([]football.MatchGoalDetails, 0),
		Bookings:      make([]football.MatchBookingDetails, 0),
		Substitutions: make([]football.MatchSubstitutionDetails, 0),
	}
}
