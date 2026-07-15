package fifa

import (
	"fifa-dataset/pkg/competition"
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

func (pr PlayerSquadResponse) ToDomain() competition.PlayerSquad {
	return competition.PlayerSquad{
		Player: competition.Player{
			PlayerID:  stringToUint(pr.IdPlayer),
			Name:      pr.PlayerName.Value(),
			ShortName: pr.ShortName.Value(),
			BirthDate: pr.BirthDate,
			Weight:    pr.Weight,
			Height:    pr.Height,
		},
		JerseyNum: pr.JerseyNum,
		Position:  competition.Position(pr.Position),
	}
}
