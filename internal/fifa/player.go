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
		JerseyNum  uint            `json:"JerseyNum"`
		Position   uint            `json:"Position"`
		BirthDate  time.Time       `json:"BirthDate"`
		Weight     float32         `json:"Weight"`
		Height     float32         `json:"Height"`
		IdCountry  string          `json:"IdCountry"`
	}
)

func (pr PlayerSquadResponse) ToDomain() football.PlayerSquad {
	return football.PlayerSquad{
		Player: football.Player{
			PlayerID:  stringToUint(pr.IdPlayer),
			Name:      pr.PlayerName.Value(),
			ShortName: pr.ShortName.Value(),
			BirthDate: pr.BirthDate,
			Weight:    pr.Weight,
			Height:    pr.Height,
		},
		JerseyNum: pr.JerseyNum,
		Position:  football.Position(pr.Position),
	}
}
