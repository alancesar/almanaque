package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// GroupClient fetches a season's groups from the FIFA API.
	GroupClient interface {
		GetGroupsBySeasonID(ctx context.Context, seasonID uint) ([]football.Group, error)
	}

	// GroupRepository saves groups.
	GroupRepository interface {
		SaveGroups(ctx context.Context, groups []football.Group) error
	}

	// GroupEventPublisher announces that a season's groups have been fetched.
	GroupEventPublisher interface {
		PublishGroupsFetched(ctx context.Context, season football.Season) error
	}

	// FetchGroups saves the groups of a season and announces that it is done.
	FetchGroups struct {
		c GroupClient
		r GroupRepository
		p GroupEventPublisher
	}
)

// NewFetchGroups wires a FetchGroups from its client, repository and publisher.
func NewFetchGroups(c GroupClient, r GroupRepository, p GroupEventPublisher) *FetchGroups {
	return &FetchGroups{
		c: c,
		r: r,
		p: p,
	}
}

// Execute saves the groups of the season in bulk, then publishes the
// groups-fetched event.
func (uc FetchGroups) Execute(ctx context.Context, season football.Season) error {
	groups, err := uc.c.GetGroupsBySeasonID(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	if err := uc.r.SaveGroups(ctx, groups); err != nil {
		return err
	}

	return uc.p.PublishGroupsFetched(ctx, season)
}
