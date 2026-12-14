package fifa

import (
	"time"

	"almanaque/pkg/football"
)

type (
	// PlayerInfoResponse is FIFA's PlayerSimpleInfo block nested inside
	// seasonal player statistics responses.
	PlayerInfoResponse struct {
		IDPlayer string `json:"IdPlayer"`
		IDTeam   string `json:"IdTeam"`
	}

	// PlayerStatResponse holds the common header fields shared by FIFA's
	// seasonal player ranking entries (topscorers, topattempts, topcards,
	// topsaver).
	PlayerStatResponse struct {
		PlayerInfo          PlayerInfoResponse `json:"PlayerInfo"`
		Rank                uint               `json:"Rank"`
		MatchesPlayed       uint               `json:"MatchesPlayed"`
		ActualMinutesPlayed uint               `json:"ActualMinutesPlayed"`
	}

	// PlayerResponse is FIFA's payload for a single player, from
	// GET /players/{idPlayer}. Weight and Height come as 0.0 and the dates and
	// pictures as null for the old players it knows little about.
	PlayerResponse struct {
		IDPlayer  string          `json:"IdPlayer"`
		Name      LocalizedString `json:"Name"`
		Alias     LocalizedString `json:"Alias"`
		BirthDate time.Time       `json:"BirthDate"`
		Weight    float32         `json:"Weight"`
		Height    float32         `json:"Height"`
		IDCountry string          `json:"IdCountry"`
	}

	// PlayerSquadResponse is FIFA's player squad payload.
	PlayerSquadResponse struct {
		IDTeam     string          `json:"IdTeam"`
		IDPlayer   string          `json:"IdPlayer"`
		PlayerName LocalizedString `json:"PlayerName"`
		ShortName  LocalizedString `json:"ShortName"`
		JerseyNum  *uint           `json:"JerseyNum"`
		Position   uint            `json:"Position"`
		BirthDate  time.Time       `json:"BirthDate"`
		Weight     float32         `json:"Weight"`
		Height     float32         `json:"Height"`
		IDCountry  string          `json:"IdCountry"`
	}
)

// ToDomain maps the response to its domain entity.
func (pr PlayerResponse) ToDomain() football.Player {
	return football.Player{
		PlayerID:  stringToUint(pr.IDPlayer),
		Name:      pr.Name.Value(),
		ShortName: pr.Alias.Value(),
		BirthDate: pr.BirthDate,
		Weight:    pr.Weight,
		Height:    pr.Height,
	}
}

// ToDomain maps the response to its domain entity.
func (pr PlayerSquadResponse) ToDomain(seasonID uint) football.SquadPlayer {
	sp := football.SquadPlayer{
		Player: football.Player{
			PlayerID:  stringToUint(pr.IDPlayer),
			Name:      pr.PlayerName.Value(),
			ShortName: pr.ShortName.Value(),
			BirthDate: pr.BirthDate,
			Weight:    pr.Weight,
			Height:    pr.Height,
		},
		TeamID:   stringToUint(pr.IDTeam),
		SeasonID: seasonID,
		Position: football.PlayerPosition(pr.Position),
	}

	if pr.JerseyNum != nil && *pr.JerseyNum != 0 {
		sp.JerseyNum = pr.JerseyNum
	}

	return sp
}

func (ps PlayerStatResponse) toRanking(seasonID uint) football.PlayerRanking {
	return football.PlayerRanking{
		SeasonID:      seasonID,
		PlayerID:      stringToUint(ps.PlayerInfo.IDPlayer),
		TeamID:        stringToUint(ps.PlayerInfo.IDTeam),
		Rank:          ps.Rank,
		MatchesPlayed: ps.MatchesPlayed,
		MinutesPlayed: ps.ActualMinutesPlayed,
	}
}
