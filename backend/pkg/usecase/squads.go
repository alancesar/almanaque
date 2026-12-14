package usecase

import (
	"context"
	"errors"
	"fmt"

	"almanaque/pkg/football"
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

	// TeamLister lists stored teams narrowed by filter.
	TeamLister interface {
		ListTeams(ctx context.Context, filter football.TeamFilter) ([]football.Team, error)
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

	// ListStoredTeams returns stored teams narrowed by optional gender, type
	// and age type filters.
	ListStoredTeams struct {
		r TeamLister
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

// NewListStoredTeams wires a ListStoredTeams from its repository.
func NewListStoredTeams(r TeamLister) *ListStoredTeams {
	return &ListStoredTeams{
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

// Execute validates the optional gender, type and age type filters and returns
// the matching stored teams ordered by name.
func (uc ListStoredTeams) Execute(ctx context.Context, filter football.TeamFilter) ([]football.Team, error) {
	if filter.Gender != nil && *filter.Gender != football.Male && *filter.Gender != football.Female {
		return nil, fmt.Errorf("%w: gender must be Male (%d) or Female (%d)",
			football.ErrInvalidInput, football.Male, football.Female)
	}

	if filter.Type != nil && *filter.Type > football.Other {
		return nil, fmt.Errorf("%w: unknown team type %d", football.ErrInvalidInput, *filter.Type)
	}

	if filter.AgeType != nil && !filter.AgeType.IsKnown() {
		return nil, fmt.Errorf("%w: unknown age type %d", football.ErrInvalidInput, *filter.AgeType)
	}

	return uc.r.ListTeams(ctx, filter)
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
	return ensureTeam(ctx, uc.c, uc.r, teamID)
}

// ensureTeam stores a team unless it already is, checking the repository
// before calling FIFA.
func ensureTeam(ctx context.Context, c TeamClient, r TeamRepository, teamID uint) error {
	if _, err := r.GetTeamByID(ctx, teamID); err == nil {
		return nil
	} else if !errors.Is(err, football.ErrRecordNotFound) {
		return err
	}

	team, err := c.GetTeam(ctx, teamID)
	if err != nil {
		return err
	}

	return r.SaveTeam(ctx, team)
}
