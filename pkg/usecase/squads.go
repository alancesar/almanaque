package usecase

import (
	"context"
	"errors"
	"fifa-dataset/pkg/football"
)

type (
	PlayerRepository interface {
		SavePlayer(ctx context.Context, player football.Player) error
		GetPlayerByID(ctx context.Context, playerID uint) (football.Player, error)
	}

	TeamClient interface {
		GetTeam(teamID uint) (football.Team, error)
	}

	TeamRepository interface {
		SaveTeam(ctx context.Context, team football.Team) error
		GetTeamByID(ctx context.Context, teamID uint) (football.Team, error)
	}

	SquadClient interface {
		TeamClient
		GetSquads(competitionID, seasonID uint) ([]football.Squad, error)
	}

	SquadRepository interface {
		PlayerRepository
		TeamRepository
		SaveSquadPlayer(ctx context.Context, squadPlayer football.SquadPlayer) error
		GetSquadPlayer(ctx context.Context, teamID, playerID, seasonID uint) (football.SquadPlayer, error)
	}

	FetchSquads struct {
		c  SquadClient
		r  SquadRepository
		tc map[uint]bool
	}
)

func NewFetchSquads(c SquadClient, r SquadRepository) *FetchSquads {
	return &FetchSquads{
		c:  c,
		r:  r,
		tc: make(map[uint]bool),
	}
}

func (uc *FetchSquads) Execute(ctx context.Context, competitionID, seasonID uint) error {
	squads, err := uc.c.GetSquads(competitionID, seasonID)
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

	return nil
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
