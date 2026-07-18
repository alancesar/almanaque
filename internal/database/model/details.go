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
		TeamID        uint
		Team          Team `gorm:"foreignKey:TeamID;references:TeamID"`
	}

	MatchPlayer struct {
		MatchDetailsKey
		PlayerID    uint
		Player      Player `gorm:"foreignKey:PlayerID;references:PlayerID"`
		ShirtNumber uint
		Status      uint
		Captain     bool
		Position    uint
		FieldStatus uint
	}

	MatchGoal struct {
		MatchDetailsKey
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
		PlayerID *uint
		Player   *Player `gorm:"foreignKey:PlayerID;references:PlayerID"`
		Card     uint
		Minute   string
		Period   uint
	}

	MatchSubstitution struct {
		MatchDetailsKey
		PlayerOffID        uint
		PlayerOff          Player `gorm:"foreignKey:PlayerOffID;references:PlayerOffID"`
		PlayerOnID         uint
		PlayerOn           Player `gorm:"foreignKey:PlayerOnID;references:PlayerOnID"`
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
		PlayerID:        p.PlayerID,
		Player:          Player{PlayerID: p.PlayerID},
		ShirtNumber:     p.ShirtNumber,
		Status:          uint(p.Status),
		Captain:         p.Captain,
		Position:        uint(p.Position),
		FieldStatus:     uint(p.FieldStatus),
	}
}

func NewMatchGoal(key MatchDetailsKey, g football.MatchGoalDetails) MatchGoal {
	goal := MatchGoal{
		MatchDetailsKey: key,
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

func NewMatchBooking(key MatchDetailsKey, b football.MatchBookingDetails) MatchBooking {
	booking := MatchBooking{
		MatchDetailsKey: key,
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

func NewMatchSubstitution(key MatchDetailsKey, s football.MatchSubstitutionDetails) MatchSubstitution {
	return MatchSubstitution{
		MatchDetailsKey:    key,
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
