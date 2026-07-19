package model

import "fifa-dataset/pkg/football"

type (
	MatchDetailsKey struct {
		MatchID       uint  `gorm:"primarykey"`
		Match         Match `gorm:"foreignKey:MatchID;references:MatchID"`
		CompetitionID uint
		Competition   Competition `gorm:"foreignKey:CompetitionID;references:CompetitionID"`
		SeasonID      uint
		Season        Season `gorm:"foreignKey:SeasonID;references:SeasonID"`
		StageID       uint
		Stage         Stage `gorm:"foreignKey:StageID;references:StageID"`
		GroupID       *uint
		Group         *Group `gorm:"foreignKey:GroupID;references:GroupID"`
		TeamID        uint   `gorm:"primarykey"`
		Team          Team   `gorm:"foreignKey:TeamID;references:TeamID"`
	}

	MatchPlayer struct {
		MatchDetailsKey
		// Order is the player's 0-based position in FIFA's per-team Players
		// array. It's part of the primary key because FIFA gives players no ID
		// within a match.
		Order       uint   `gorm:"primarykey;column:sequence"`
		PlayerID    uint   `gorm:"primarykey"`
		Player      Player `gorm:"foreignKey:PlayerID;references:PlayerID"`
		ShirtNumber uint
		Status      uint
		Captain     bool
		Position    uint
		FieldStatus uint
	}

	MatchGoal struct {
		MatchDetailsKey
		// Order is the goal's 0-based position in FIFA's per-team Goals
		// array. It's part of the primary key because FIFA gives goals no ID
		// and a player can score more than once.
		Order    uint `gorm:"primarykey;column:sequence"`
		PlayerID uint
		Player   Player `gorm:"foreignKey:PlayerID;references:PlayerID"`
		// PlayerTeamID is the scoring player's own team. It matches
		// MatchDetailsKey.TeamID for a normal goal, but differs from it for
		// an own goal (Type Own): TeamID stays the credited team (whichever
		// team's Goals array FIFA nested the entry under), while
		// PlayerTeamID names the team the player who put the ball in the
		// net actually plays for.
		PlayerTeamID   uint
		PlayerTeam     Team `gorm:"foreignKey:PlayerTeamID;references:TeamID"`
		Type           uint
		AssistPlayerID *uint
		AssistPlayer   *Player
		Minute         string
		Period         uint
	}

	MatchBooking struct {
		MatchDetailsKey
		// Order is the booking's 0-based position in FIFA's per-team
		// Bookings array. It's part of the primary key because FIFA gives
		// bookings no ID and a player can be booked more than once.
		Order    uint `gorm:"primarykey;column:sequence"`
		PlayerID *uint
		Player   *Player `gorm:"foreignKey:PlayerID;references:PlayerID"`
		Card     uint
		Minute   string
		Period   uint
	}

	MatchSubstitution struct {
		MatchDetailsKey
		// Order is the substitution's 0-based position in FIFA's per-team
		// Substitutions array. It's part of the primary key because FIFA
		// gives substitutions no ID.
		Order              uint `gorm:"primarykey;column:sequence"`
		PlayerOffID        uint
		PlayerOff          Player `gorm:"foreignKey:PlayerOffID;references:PlayerID"`
		PlayerOnID         uint
		PlayerOn           Player `gorm:"foreignKey:PlayerOnID;references:PlayerID"`
		Minute             string
		Period             uint
		Reason             uint
		SubstitutePosition uint
	}
)

func NewMatchDetailsKey(mk football.MatchKey, teamID uint) MatchDetailsKey {
	key := MatchDetailsKey{
		MatchID:       mk.MatchID,
		Match:         Match{MatchID: mk.MatchID},
		CompetitionID: mk.CompetitionID,
		Competition:   Competition{CompetitionID: mk.CompetitionID},
		SeasonID:      mk.SeasonID,
		Season:        Season{SeasonID: mk.SeasonID},
		StageID:       mk.StageID,
		Stage:         Stage{StageID: mk.StageID},
		TeamID:        teamID,
		Team:          Team{TeamID: teamID},
	}

	if mk.GroupID != nil {
		key.GroupID = mk.GroupID
		key.Group = &Group{
			GroupID: *mk.GroupID,
		}
	}

	return key
}

func NewMatchPlayer(key MatchDetailsKey, p football.MatchPlayerDetails) MatchPlayer {
	return MatchPlayer{
		MatchDetailsKey: key,
		Order:           p.Order,
		PlayerID:        p.PlayerID,
		Player:          Player{PlayerID: p.PlayerID},
		ShirtNumber:     p.ShirtNumber,
		Status:          uint(p.Status),
		Captain:         p.Captain,
		Position:        uint(p.Position),
		FieldStatus:     uint(p.FieldStatus),
	}
}

func (mp MatchPlayer) ToDomain() football.MatchPlayerDetails {
	return football.MatchPlayerDetails{
		Order:       mp.Order,
		PlayerID:    mp.PlayerID,
		ShirtNumber: mp.ShirtNumber,
		Status:      football.MatchPlayerStatus(mp.Status),
		Captain:     mp.Captain,
		Position:    football.PlayerPosition(mp.Position),
		FieldStatus: football.PlayerFieldStatus(mp.FieldStatus),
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
		Player:          Player{PlayerID: g.PlayerID},
		PlayerTeamID:    g.TeamID,
		PlayerTeam:      Team{TeamID: g.TeamID},
		Type:            uint(g.Type),
		Minute:          g.Minute,
		Period:          uint(g.Period),
	}

	if g.AssistPlayerID != nil {
		goal.AssistPlayerID = g.AssistPlayerID
		goal.AssistPlayer = &Player{PlayerID: *g.AssistPlayerID}
	}

	return goal
}

func (mg MatchGoal) ToDomain() football.MatchGoalDetails {
	return football.MatchGoalDetails{
		TeamID:         mg.TeamID,
		PlayerID:       mg.PlayerID,
		Order:          mg.Order,
		Type:           football.GoalType(mg.Type),
		AssistPlayerID: mg.AssistPlayerID,
		Minute:         mg.Minute,
		Period:         football.MatchPeriod(mg.Period),
	}
}

func (mg MatchGoal) TableName() string {
	return "match_goal"
}

func NewMatchBooking(key MatchDetailsKey, b football.MatchBookingDetails) MatchBooking {
	booking := MatchBooking{
		MatchDetailsKey: key,
		Order:           b.Order,
		Card:            uint(b.Card),
		Minute:          b.Minute,
		Period:          uint(b.Period),
	}

	if b.PlayerID != nil {
		booking.PlayerID = b.PlayerID
		booking.Player = &Player{PlayerID: *b.PlayerID}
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
		Card:     football.CardType(mb.Card),
		Minute:   mb.Minute,
		Period:   football.MatchPeriod(mb.Period),
	}
}

func (mb MatchBooking) TableName() string {
	return "match_booking"
}

func NewMatchSubstitution(key MatchDetailsKey, s football.MatchSubstitutionDetails) MatchSubstitution {
	return MatchSubstitution{
		MatchDetailsKey:    key,
		Order:              s.Order,
		PlayerOffID:        s.PlayerOffID,
		PlayerOff:          Player{PlayerID: s.PlayerOffID},
		PlayerOnID:         s.PlayerOnID,
		PlayerOn:           Player{PlayerID: s.PlayerOnID},
		Minute:             s.Minute,
		Period:             uint(s.Period),
		Reason:             uint(s.Reason),
		SubstitutePosition: uint(s.SubstitutePosition),
	}
}

func (ms MatchSubstitution) ToDomain() football.MatchSubstitutionDetails {
	return football.MatchSubstitutionDetails{
		TeamID:             ms.TeamID,
		PlayerOffID:        ms.PlayerOffID,
		PlayerOnID:         ms.PlayerOnID,
		Order:              ms.Order,
		Minute:             ms.Minute,
		Period:             football.MatchPeriod(ms.Period),
		Reason:             football.SubstitutionReason(ms.Reason),
		SubstitutePosition: football.PlayerPosition(ms.SubstitutePosition),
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
