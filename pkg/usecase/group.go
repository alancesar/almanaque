package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	GroupClient interface {
		GetGroupsBySeasonID(seasonID uint) ([]football.Group, error)
	}

	GroupRepository interface {
		SaveGroup(ctx context.Context, group football.Group) error
		GetGroupByID(ctx context.Context, groupID uint) (football.Group, error)
	}

	GroupEventPublisher interface {
		PublishGroupsFetched(ctx context.Context, season football.Season) error
	}

	FetchGroups struct {
		c GroupClient
		r GroupRepository
		p GroupEventPublisher
	}
)

func NewFetchGroups(c GroupClient, r GroupRepository, p GroupEventPublisher) *FetchGroups {
	return &FetchGroups{
		c: c,
		r: r,
		p: p,
	}
}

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
