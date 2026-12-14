package usecase

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// CoachClient fetches the coaches of a season, and the teams they work for,
	// from the FIFA API.
	CoachClient interface {
		TeamClient
		GetCoaches(ctx context.Context, seasonID uint) ([]football.Coach, error)
	}

	// CoachRepository saves coaches and the teams they reference.
	CoachRepository interface {
		TeamRepository
		SaveCoaches(ctx context.Context, coaches []football.Coach) error
	}

	// CoachLister lists a team's stored coaches in a season.
	CoachLister interface {
		ListCoachesByTeamAndSeasonID(ctx context.Context, teamID, seasonID uint) ([]football.Coach, error)
	}

	// FetchCoaches saves the coaches FIFA lists for a season, managers and
	// assistants.
	FetchCoaches struct {
		c CoachClient
		r CoachRepository
	}

	// ListTeamCoaches reads a team's stored coaches in a season.
	ListTeamCoaches struct {
		r CoachLister
	}
)

// NewFetchCoaches wires a FetchCoaches from its client and repository.
func NewFetchCoaches(c CoachClient, r CoachRepository) *FetchCoaches {
	return &FetchCoaches{
		c: c,
		r: r,
	}
}

// NewListTeamCoaches wires a ListTeamCoaches from its repository.
func NewListTeamCoaches(r CoachLister) *ListTeamCoaches {
	return &ListTeamCoaches{
		r: r,
	}
}

// Execute stores the season's coaches, fetching first the teams not stored yet
// (the squads step saved the participants, a coach may be listed for another).
// An edition FIFA lists none for stores nothing, and running it again updates
// what is stored.
func (uc FetchCoaches) Execute(ctx context.Context, season football.Season) error {
	coaches, err := uc.c.GetCoaches(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	seenTeams := make(map[uint]struct{}, len(coaches))

	for _, coach := range coaches {
		if _, seen := seenTeams[coach.TeamID]; seen {
			continue
		}

		seenTeams[coach.TeamID] = struct{}{}

		if err := ensureTeam(ctx, uc.c, uc.r, coach.TeamID); err != nil {
			return err
		}
	}

	return uc.r.SaveCoaches(ctx, coaches)
}

// Execute returns the team's coaches in the season, the manager first; an empty
// list when FIFA has none for it.
func (uc ListTeamCoaches) Execute(ctx context.Context, teamID, seasonID uint) ([]football.Coach, error) {
	return uc.r.ListCoachesByTeamAndSeasonID(ctx, teamID, seasonID)
}
