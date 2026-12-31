package football

// AwardKind values. FIFA identifies awards by a short code ("AGB" for the
// Golden Ball); these are this domain's own numbering, with 0 reserved for
// awards the dataset does not track (fair play, final standings).
const (
	UnknownAward AwardKind = 0
	GoldenBall   AwardKind = 1
	SilverBall   AwardKind = 2
	BronzeBall   AwardKind = 3
	GoldenBoot   AwardKind = 4
	SilverBoot   AwardKind = 5
	BronzeBoot   AwardKind = 6
	GoldenGlove  AwardKind = 7
	YoungPlayer  AwardKind = 8
)

var (
	awardKindNames = map[AwardKind]string{
		GoldenBall:  "GoldenBall",
		SilverBall:  "SilverBall",
		BronzeBall:  "BronzeBall",
		GoldenBoot:  "GoldenBoot",
		SilverBoot:  "SilverBoot",
		BronzeBoot:  "BronzeBoot",
		GoldenGlove: "GoldenGlove",
		YoungPlayer: "YoungPlayer",
	}
	awardKindByName = invert(awardKindNames)
)

type (
	// AwardKind is an individual tournament award given to a player.
	AwardKind uint

	// SeasonAward is one player's award in one season. Awards shared by
	// several players (the 1962 Golden Boot has six) are one row each.
	SeasonAward struct {
		SeasonID uint      `json:"season_id"`
		Kind     AwardKind `json:"kind"`
		PlayerID uint      `json:"player_id"`
		TeamID   uint      `json:"team_id"`
		// Position is FIFA's rank within the award: 1 for gold, 2 for silver.
		Position uint `json:"position"`
	}

	// AwardEntry is a SeasonAward with the player and team it names and the
	// competition and year of its season, for display.
	AwardEntry struct {
		SeasonAward
		CompetitionID uint   `json:"competition_id"`
		Year          uint   `json:"year"`
		Player        Player `json:"player"`
		Team          Team   `json:"team"`
	}

	// PlayerProfile is a player with every award won.
	PlayerProfile struct {
		Player Player       `json:"player"`
		Awards []AwardEntry `json:"awards"`
		// PhotoCredit is who to credit for the player's photo, nil when it is
		// FIFA's or there is none.
		PhotoCredit *PhotoCredit `json:"photo_credit,omitempty"`
	}
)

// String returns the award's name, or "Unknown" for a value it does not
// recognise.
func (k AwardKind) String() string {
	if name, ok := awardKindNames[k]; ok {
		return name
	}

	return "Unknown"
}

// ParseAwardKind is the inverse of String, returning UnknownAward for a name
// it does not recognise.
func ParseAwardKind(s string) AwardKind {
	if v, ok := awardKindByName[s]; ok {
		return v
	}

	return UnknownAward
}
