package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	// GroupClient fetches a season's groups from the FIFA API.
	GroupClient interface {
		GetGroupsBySeasonID(seasonID uint) ([]football.Group, error)
	}

	// GroupRepository saves and looks up groups.
	GroupRepository interface {
		SaveGroup(ctx context.Context, group football.Group) error
		GetGroupByID(ctx context.Context, groupID uint) (football.Group, error)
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

// Execute saves the groups of the season that are not stored yet, then publishes
// the groups-fetched event.
func (uc FetchGroups) Execute(ctx context.Context, season football.Season) error {
	groups, err := uc.c.GetGroupsBySeasonID(season.SeasonID)
	if err != nil {
		return err
	}

	for _, group := range groups {
		if _, err := uc.r.GetGroupByID(ctx, group.GroupID); err == nil {
			continue
		} else if !errors.Is(err, football.ErrRecordNotFound) {
			return err
		}

		if err := uc.r.SaveGroup(ctx, group); err != nil {
			return err
		}
	}

	return uc.p.PublishGroupsFetched(ctx, season)
}
