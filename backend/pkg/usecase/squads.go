package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	// PlayerRepository saves players in bulk.
	PlayerRepository interface {
		SavePlayers(ctx context.Context, players []football.Player) error
	}

	// TeamClient fetches teams from the FIFA API.
	TeamClient interface {
		GetTeam(ctx context.Context, teamID uint) (football.Team, error)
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
		GetSquads(ctx context.Context, competitionID, seasonID uint) ([]football.Squad, error)
	}

	// SquadRepository saves squad players and the players and teams they
	// reference.
	SquadRepository interface {
		PlayerRepository
		TeamRepository
		SaveSquadPlayers(ctx context.Context, squadPlayers []football.SquadPlayer) error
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
		c SquadClient
		r SquadRepository
		p SquadEventPublisher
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
		c: c,
		r: r,
		p: p,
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

// Execute ensures every participating team is stored (checking the repository
// before calling FIFA), saves all players and squad entries of the season in
// bulk, then publishes the squads-fetched event.
func (uc FetchSquads) Execute(ctx context.Context, season football.Season) error {
	squads, err := uc.c.GetSquads(ctx, season.CompetitionID, season.SeasonID)
	if err != nil {
		return err
	}

	seenTeams := make(map[uint]struct{}, len(squads))
	seenPlayers := make(map[uint]struct{})

	var (
		players      []football.Player
		squadPlayers []football.SquadPlayer
	)

	for _, squad := range squads {
		if _, seen := seenTeams[squad.TeamID]; !seen {
			seenTeams[squad.TeamID] = struct{}{}

			if err := uc.fetchAndSaveTeam(ctx, squad.TeamID); err != nil {
				return err
			}
		}

		for _, sp := range squad.Players {
			if _, seen := seenPlayers[sp.PlayerID]; !seen {
				seenPlayers[sp.PlayerID] = struct{}{}
				players = append(players, sp.Player)
			}

			squadPlayers = append(squadPlayers, sp)
		}
	}

	if err := uc.r.SavePlayers(ctx, players); err != nil {
		return err
	}

	if err := uc.r.SaveSquadPlayers(ctx, squadPlayers); err != nil {
		return err
	}

	return uc.p.PublishSquadsFetched(ctx, season)
}

func (uc FetchSquads) fetchAndSaveTeam(ctx context.Context, teamID uint) error {
	if _, err := uc.r.GetTeamByID(ctx, teamID); err == nil {
		return nil
	} else if !errors.Is(err, football.ErrRecordNotFound) {
		return err
	}

	team, err := uc.c.GetTeam(ctx, teamID)
	if err != nil {
		return err
	}

	return uc.r.SaveTeam(ctx, team)
}
