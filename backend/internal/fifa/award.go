package fifa

import "fifa-dataset/pkg/football"

type (
	// AwardResponse is an award in FIFA's season awards payload, with the
	// winners of that season.
	AwardResponse struct {
		AwardCode string                `json:"AwardCode"`
		Winners   []AwardWinnerResponse `json:"Winners"`
	}

	// AwardWinnerResponse is one winner of an award. Team awards such as Fair
	// Play carry no IdPlayer.
	AwardWinnerResponse struct {
		IDSeason string  `json:"IdSeason"`
		IDTeam   string  `json:"IdTeam"`
		IDPlayer *string `json:"IdPlayer"`
		Position uint    `json:"Position"`
	}

	// AwardsResponse is FIFA's season awards payload.
	AwardsResponse []AwardResponse
)

// ToDomain maps the awards of a season to player awards, dropping team awards,
// final standings and the awards the dataset does not track.
func (ar AwardsResponse) ToDomain(seasonID uint) []football.SeasonAward {
	awards := make([]football.SeasonAward, 0, len(ar))

	for _, award := range ar {
		kind := awardKind(award.AwardCode)
		if kind == football.UnknownAward {
			continue
		}

		for _, winner := range award.Winners {
			playerID := stringPtrToUintPtr(winner.IDPlayer)
			if playerID == nil {
				continue
			}

			awards = append(awards, football.SeasonAward{
				SeasonID: seasonID,
				Kind:     kind,
				PlayerID: *playerID,
				TeamID:   stringToUint(winner.IDTeam),
				Position: winner.Position,
			})
		}
	}

	return awards
}

// awardKind maps FIFA's award code to the domain award. The Young Player award
// has two codes: BYP (1958–2018) and YBG (1994–2006).
func awardKind(code string) football.AwardKind {
	switch code {
	case "AGB":
		return football.GoldenBall
	case "ASB":
		return football.SilverBall
	case "ABB":
		return football.BronzeBall
	case "AGS":
		return football.GoldenBoot
	case "ASS":
		return football.SilverBoot
	case "ABS":
		return football.BronzeBoot
	case "GGA":
		return football.GoldenGlove
	case "BYP", "YBG":
		return football.YoungPlayer
	default:
		return football.UnknownAward
	}
}
