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
		PlayerID       uint
		Player         Player `gorm:"foreignKey:PlayerID;references:PlayerID"`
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

func newMatchDetailsKey(details football.MatchDetails, teamID uint) MatchDetailsKey {
	key := MatchDetailsKey{
		MatchID: details.MatchID,
		Match: Match{
			MatchID: details.MatchID,
		},
		CompetitionID: details.CompetitionID,
		Competition: Competition{
			CompetitionID: details.CompetitionID,
		},
		SeasonID: details.SeasonID,
		Season: Season{
			SeasonID: details.SeasonID,
		},
		StageID: details.StageID,
		Stage: Stage{
			StageID: details.StageID,
		},
		TeamID: teamID,
		Team: Team{
			TeamID: teamID,
		},
	}

	if details.GroupID != nil {
		key.GroupID = details.GroupID
		key.Group = &Group{
			GroupID: *details.GroupID,
		}
	}

	return key
}

func NewMatchPlayer(details football.MatchDetails, teamID uint, p football.MatchPlayerDetails) MatchPlayer {
	return MatchPlayer{
		MatchDetailsKey: newMatchDetailsKey(details, teamID),
		PlayerID:        p.PlayerID,
		Player:          Player{PlayerID: p.PlayerID},
		ShirtNumber:     p.ShirtNumber,
		Status:          uint(p.Status),
		Captain:         p.Captain,
		Position:        uint(p.Position),
		FieldStatus:     uint(p.FieldStatus),
	}
}

func NewMatchGoal(details football.MatchDetails, g football.MatchGoalDetails) MatchGoal {
	goal := MatchGoal{
		MatchDetailsKey: newMatchDetailsKey(details, g.TeamID),
		PlayerID:        g.PlayerID,
		Player:          Player{PlayerID: g.PlayerID},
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

func NewMatchBooking(details football.MatchDetails, b football.MatchBookingDetails) MatchBooking {
	booking := MatchBooking{
		MatchDetailsKey: newMatchDetailsKey(details, b.TeamID),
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

func NewMatchSubstitution(details football.MatchDetails, s football.MatchSubstitutionDetails) MatchSubstitution {
	return MatchSubstitution{
		MatchDetailsKey:    newMatchDetailsKey(details, s.TeamID),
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
