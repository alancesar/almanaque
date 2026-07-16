package usecase

import (
	"context"
	"fifa-dataset/pkg/football"
)

type (
	Repository interface {
		SaveConfederation(ctx context.Context, confederation football.Confederation) error
		SaveCountry(ctx context.Context, country football.Country) error
		SaveCompetition(ctx context.Context, competition football.Competition) error
		SaveSeason(ctx context.Context, season football.Season) error
		SavePlayer(ctx context.Context, player football.Player) error
		SaveSquadPlayer(ctx context.Context, squadPlayer football.SquadPlayer) error
		//SaveMatch(ctx context.Context, match football.Match) error
		GetTeamByID(ctx context.Context, teamID uint) (football.Team, bool, error)
		SaveTeam(ctx context.Context, team football.Team) error
		SaveCity(ctx context.Context, city football.City) error
		SaveStadium(ctx context.Context, stadium football.Stadium) error
		SaveGroup(ctx context.Context, group football.Group) error
		SaveStage(ctx context.Context, stage football.Stage) error
	}

	Client interface {
		GetStages(seasonID uint) ([]football.Stage, error)
		GetStadiums(seasonID uint) ([]football.Stadium, error)
		GetConfederations() ([]football.Confederation, error)
		GetSeason(seasonID uint) (football.Season, error)
		GetGroups(seasonID uint) ([]football.Group, error)
		GetCompetition(competitionID uint) (football.Competition, error)
		GetSquads(competitionID, seasonID uint) ([]football.Squad, error)
		//GetMatches(seasonID uint) ([]football.Match, error)
		GetTeam(teamID uint) (football.Team, error)
		GetCountries() ([]football.Country, error)
		GetCity(cityID uint) (football.City, error)
	}

	FetchSeason struct {
		c Client
		r Repository
	}
)

func NewFetchSeason(c Client, r Repository) FetchSeason {
	return FetchSeason{
		c: c,
		r: r,
	}
}

func (uc FetchSeason) Execute(ctx context.Context, seasonID uint) error {
	if err := uc.systemSetup(ctx); err != nil {
		return err
	}

	season, err := uc.c.GetSeason(seasonID)
	if err != nil {
		return err
	}

	competition, err := uc.c.GetCompetition(season.CompetitionID)
	if err != nil {
		return err
	}

	if err := uc.r.SaveCompetition(ctx, competition); err != nil {
		return err
	}

	if err := uc.r.SaveSeason(ctx, season); err != nil {
		return err
	}

	stages, err := uc.c.GetStages(seasonID)
	if err != nil {
		return err
	}

	for _, stage := range stages {
		if err := uc.r.SaveStage(ctx, stage); err != nil {
			return err
		}
	}

	groups, err := uc.c.GetGroups(seasonID)
	if err != nil {
		return err
	}

	for _, group := range groups {
		if err := uc.r.SaveGroup(ctx, group); err != nil {
			return err
		}
	}

	stadiums, err := uc.c.GetStadiums(seasonID)
	if err != nil {
		return err
	}

	cities := map[uint]football.City{}
	for _, stadium := range stadiums {
		if _, ok := cities[stadium.CityID]; !ok {
			city, err := uc.c.GetCity(stadium.CityID)
			if err != nil {
				return err
			}

			if err := uc.r.SaveCity(ctx, city); err != nil {
				return err
			}

			cities[stadium.CityID] = city
		}

		if err := uc.r.SaveStadium(ctx, stadium); err != nil {
			return err
		}
	}

	squads, err := uc.c.GetSquads(season.CompetitionID, seasonID)
	if err != nil {
		return err
	}

	for _, squad := range squads {
		if err := uc.fetchTeam(ctx, squad.TeamID); err != nil {
			return err
		}

		for _, squadPlayer := range squad.Players {
			if err := uc.r.SavePlayer(ctx, squadPlayer.Player); err != nil {
				return err
			}

			if err := uc.r.SaveSquadPlayer(ctx, squadPlayer); err != nil {
				return err
			}
		}
	}

	//matches, err := uc.c.GetMatches(seasonID)
	//if err != nil {
	//	return err
	//}

	//for _, m := range matches {
	//	if err := uc.r.SaveMatch(ctx, m); err != nil {
	//		return err
	//	}
	//}

	return nil
}

func (uc FetchSeason) systemSetup(ctx context.Context) error {
	countries, err := uc.c.GetCountries()
	if err != nil {
		return err
	}

	for _, country := range countries {
		if err := uc.r.SaveCountry(ctx, country); err != nil {
			return err
		}
	}

	confederations, err := uc.c.GetConfederations()
	if err != nil {
		return err
	}

	for _, confederation := range confederations {
		if err := uc.r.SaveConfederation(ctx, confederation); err != nil {
			return err
		}
	}

	return err
}

func seasonSetup() {

}

func (uc FetchSeason) fetchTeam(ctx context.Context, teamID uint) error {
	if _, exists, err := uc.r.GetTeamByID(ctx, teamID); err != nil {
		return err
	} else if !exists {
		teamFromClient, err := uc.c.GetTeam(teamID)
		if err != nil {
			return err
		}

		if err := uc.r.SaveTeam(ctx, teamFromClient); err != nil {
			return err
		}
	}

	return nil
}
