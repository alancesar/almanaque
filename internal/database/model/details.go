package model

type (
	MatchPlayer struct {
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
		PlayerID      uint
		Player        Player `gorm:"foreignKey:PlayerID;references:PlayerID"`
		ShirtNumber   uint
		Status        uint
		Captain       bool
		Position      uint
		FieldStatus   uint
	}

	MatchGoal struct {
		MatchID        uint  `gorm:"primarykey"`
		Match          Match `gorm:"foreignKey:MatchID;references:MatchID"`
		CompetitionID  uint
		Competition    Competition `gorm:"foreignKey:CompetitionID;references:CompetitionID"`
		SeasonID       uint
		Season         Season `gorm:"foreignKey:SeasonID;references:SeasonID"`
		StageID        uint
		Stage          Stage `gorm:"foreignKey:StageID;references:StageID"`
		GroupID        *uint
		Group          *Group `gorm:"foreignKey:GroupID;references:GroupID"`
		TeamID         uint
		Team           Team `gorm:"foreignKey:TeamID;references:TeamID"`
		PlayerID       uint
		Player         Player `gorm:"foreignKey:PlayerID;references:PlayerID"`
		Type           uint
		AssistPlayerID *uint
		AssistPlayer   *Player
		Minute         string
		Period         uint
	}

	MatchBooking struct {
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
		PlayerID      *uint
		Player        *Player `gorm:"foreignKey:PlayerID;references:PlayerID"`
		Card          uint
		Minute        string
		Period        uint
	}

	MatchSubstitution struct {
		MatchID            uint  `gorm:"primarykey"`
		Match              Match `gorm:"foreignKey:MatchID;references:MatchID"`
		CompetitionID      uint
		Competition        Competition `gorm:"foreignKey:CompetitionID;references:CompetitionID"`
		SeasonID           uint
		Season             Season `gorm:"foreignKey:SeasonID;references:SeasonID"`
		StageID            uint
		Stage              Stage `gorm:"foreignKey:StageID;references:StageID"`
		GroupID            *uint
		Group              *Group `gorm:"foreignKey:GroupID;references:GroupID"`
		TeamID             uint
		Team               Team `gorm:"foreignKey:TeamID;references:TeamID"`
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
