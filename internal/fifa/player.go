package fifa

import (
	"fifa-dataset/pkg/football"
	"time"
)

type (
	PlayerSquadResponse struct {
		IdTeam     string          `json:"IdTeam"`
		IdPlayer   string          `json:"IdPlayer"`
		IdSeason   string          `json:"IdSeason"`
		PlayerName LocalizedString `json:"PlayerName"`
		ShortName  LocalizedString `json:"ShortName"`
		JerseyNum  *uint           `json:"JerseyNum"`
		Position   uint            `json:"Position"`
		BirthDate  time.Time       `json:"BirthDate"`
		Weight     float32         `json:"Weight"`
		Height     float32         `json:"Height"`
		IdCountry  string          `json:"IdCountry"`
	}
)

func (pr PlayerSquadResponse) ToDomain() football.SquadPlayer {
	sp := football.SquadPlayer{
		Player: football.Player{
			PlayerID:  stringToUint(pr.IdPlayer),
			Name:      pr.PlayerName.Value(),
			ShortName: pr.ShortName.Value(),
			BirthDate: pr.BirthDate,
			Weight:    pr.Weight,
			Height:    pr.Height,
		},
		TeamID:   stringToUint(pr.IdTeam),
		SeasonID: stringToUint(pr.IdSeason),
		Position: football.Position(pr.Position),
	}

	if pr.JerseyNum != nil && *pr.JerseyNum != 0 {
		sp.JerseyNum = pr.JerseyNum
	}

	return sp
}
