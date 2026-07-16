package usecase

import (
	"context"
	"fifa-dataset/pkg/football"
)

type (
	GroupClient interface {
		GetGroupsBySeasonID(seasonID uint) ([]football.Group, error)
	}

	GroupRepository interface {
		SaveGroup(ctx context.Context, group football.Group) error
	}

	FetchGroups struct {
		c GroupClient
		r GroupRepository
	}
)

func NewFetchGroups(c GroupClient, r GroupRepository) *FetchGroups {
	return &FetchGroups{
		c: c,
		r: r,
	}
}

func (uc FetchGroups) Execute(ctx context.Context, seasonID uint) error {
	groups, err := uc.c.GetGroupsBySeasonID(seasonID)
	if err != nil {
		return err
	}

	for _, group := range groups {
		if err := uc.r.SaveGroup(ctx, group); err != nil {
			return err
		}
	}

	return nil
}
