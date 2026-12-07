package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	// PlayerRepository saves and looks up players.
	PlayerRepository interface {
		SavePlayer(ctx context.Context, player football.Player) error
		GetPlayerByID(ctx context.Context, playerID uint) (football.Player, error)
	}

	// TeamClient fetches teams from the FIFA API.
	TeamClient interface {
		GetTeam(teamID uint) (football.Team, error)
	}

	// TeamRepository saves and looks up teams.
	TeamRepository interface {
		SaveTeam(ctx context.Context, team football.Team) error
		GetTeamByID(ctx context.Context, teamID uint) (football.Team, error)
	}

	// SquadClient fetches the squads of a season, and the teams they belong to, from
	// the FIFA API.
	SquadClient interface {
		TeamClient
		GetSquads(competitionID, seasonID uint) ([]football.Squad, error)
	}

	// SquadRepository saves and looks up squad players and the players and teams they
	// reference.
	SquadRepository interface {
		PlayerRepository
		TeamRepository
		SaveSquadPlayer(ctx context.Context, squadPlayer football.SquadPlayer) error
		GetSquadPlayer(ctx context.Context, teamID, playerID, seasonID uint) (football.SquadPlayer, error)
	}

	// TeamReader reads a stored team.
	TeamReader interface {
		GetTeamByID(ctx context.Context, teamID uint) (football.Team, error)
	}

	// SquadReader reads a team's stored squad for a season.
	SquadReader interface {
		GetSquadByTeamAndSeasonID(ctx context.Context, teamID, seasonID uint) (football.Squad, error)
	}

	// SquadEventPublisher announces that a season's squads have been fetched.
	SquadEventPublisher interface {
		PublishSquadsFetched(ctx context.Context, season football.Season) error
	}

	// FetchSquads saves the squads of a season, with their teams and players, and
	// announces that it is done.
	FetchSquads struct {
		c  SquadClient
		r  SquadRepository
		p  SquadEventPublisher
		tc map[uint]bool
	}

	// GetTeam reads a stored team.
	GetTeam struct {
		r TeamReader
	}

	// GetSquad reads a team's stored squad for a season.
	GetSquad struct {
		r SquadReader
	}
)

// NewFetchSquads wires a FetchSquads from its client, repository and publisher.
func NewFetchSquads(c SquadClient, r SquadRepository, p SquadEventPublisher) *FetchSquads {
	return &FetchSquads{
		c:  c,
		r:  r,
		p:  p,
		tc: make(map[uint]bool),
	}
}

// NewGetTeam wires a GetTeam from its repository.
func NewGetTeam(r TeamReader) *GetTeam {
	return &GetTeam{
		r: r,
	}
}

// NewGetSquad wires a GetSquad from its repository.
func NewGetSquad(r SquadReader) *GetSquad {
	return &GetSquad{
		r: r,
	}
}

// Execute returns the team, or an error wrapping football.ErrRecordNotFound
// when it is unknown.
func (uc GetTeam) Execute(ctx context.Context, teamID uint) (football.Team, error) {
	return uc.r.GetTeamByID(ctx, teamID)
}

// Execute returns the team's squad for the season.
func (uc GetSquad) Execute(ctx context.Context, teamID, seasonID uint) (football.Squad, error) {
	return uc.r.GetSquadByTeamAndSeasonID(ctx, teamID, seasonID)
}

// Execute saves the teams, players and squad entries of the season that are not
// stored yet, then publishes the squads-fetched event.
func (uc *FetchSquads) Execute(ctx context.Context, season football.Season) error {
	squads, err := uc.c.GetSquads(season.CompetitionID, season.SeasonID)
	if err != nil {
		return err
	}

	for _, squad := range squads {
		if err := uc.fetchAndSaveTeam(ctx, squad.TeamID); err != nil {
			return err
		}

		for _, squadPlayer := range squad.Players {
			if _, err := uc.r.GetPlayerByID(ctx, squadPlayer.PlayerID); err != nil {
				if !errors.Is(err, football.ErrRecordNotFound) {
					return err
				}

				if err := uc.r.SavePlayer(ctx, squadPlayer.Player); err != nil {
					return err
				}
			}

			if _, err := uc.r.GetSquadPlayer(ctx, squadPlayer.TeamID, squadPlayer.PlayerID, squadPlayer.SeasonID); err == nil {
				continue
			} else if !errors.Is(err, football.ErrRecordNotFound) {
				return err
			}

			if err := uc.r.SaveSquadPlayer(ctx, squadPlayer); err != nil {
				return err
			}
		}
	}

	return uc.p.PublishSquadsFetched(ctx, season)
}

func (uc *FetchSquads) fetchAndSaveTeam(ctx context.Context, teamID uint) error {
	if _, ok := uc.tc[teamID]; ok {
		return nil
	}

	team, err := uc.c.GetTeam(teamID)
	if err != nil {
		return err
	}

	if _, err := uc.r.GetTeamByID(ctx, teamID); err == nil {
		uc.tc[teamID] = true
		return nil
	} else if !errors.Is(err, football.ErrRecordNotFound) {
		return err
	}

	if err := uc.r.SaveTeam(ctx, team); err != nil {
		return err
	}

	uc.tc[teamID] = true
	return nil
}
