package football

type (
	// TopCard is a player's line in a season's disciplinary cards table.
	TopCard struct {
		PlayerRanking
		YellowCards       uint `json:"yellow_cards"`
		DoubleYellowCards uint `json:"double_yellow_cards"`
		RedCards          uint `json:"red_cards"`
		FoulsCommitted    uint `json:"fouls_committed"`
		FoulsSuffered     uint `json:"fouls_suffered"`
	}

	// TopCardEntry is a TopCard with the player and team it names, for
	// display.
	TopCardEntry struct {
		TopCard
		Player Player `json:"player"`
		Team   Team   `json:"team"`
	}
)
