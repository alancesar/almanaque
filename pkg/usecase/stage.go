package usecase

import (
	"context"
	"fifa-dataset/pkg/football"
)

type (
	StageRepository interface {
		SaveStage(ctx context.Context, stage football.Stage) error
	}

	StageClient interface {
		GetStagesBySeasonID(seasonID uint) ([]football.Stage, error)
	}

	FetchStages struct {
		g *FetchGroups
		r StageRepository
		c StageClient
	}
)

func NewStageClient(c StageClient, r StageRepository) *FetchStages {
	return &FetchStages{
		r: r,
		c: c,
	}
}

func (uc FetchStages) Execute(ctx context.Context, seasonID uint) error {
	stages, err := uc.c.GetStagesBySeasonID(seasonID)
	if err != nil {
		return err
	}

	for _, stage := range stages {
		if err := uc.r.SaveStage(ctx, stage); err != nil {
			return err
		}
	}

	return nil
}
