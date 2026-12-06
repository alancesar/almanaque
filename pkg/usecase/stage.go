package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	StageRepository interface {
		SaveStage(ctx context.Context, stage football.Stage) error
		GetStageByID(ctx context.Context, stageID uint) (football.Stage, error)
	}

	StageClient interface {
		GetStagesBySeasonID(seasonID uint) ([]football.Stage, error)
	}

	StageEventPublisher interface {
		PublishStagesFetched(ctx context.Context, season football.Season) error
	}

	FetchStages struct {
		r StageRepository
		c StageClient
		p StageEventPublisher
	}
)

func NewFetchStages(c StageClient, r StageRepository, p StageEventPublisher) *FetchStages {
	return &FetchStages{
		r: r,
		c: c,
		p: p,
	}
}

func (uc FetchStages) Execute(ctx context.Context, season football.Season) error {
	stages, err := uc.c.GetStagesBySeasonID(season.SeasonID)
	if err != nil {
		return err
	}

	for _, stage := range stages {
		if _, err := uc.r.GetStageByID(ctx, stage.StageID); err == nil {
			continue
		} else if !errors.Is(err, football.ErrRecordNotFound) {
			return err
		}

		if err := uc.r.SaveStage(ctx, stage); err != nil {
			return err
		}
	}

	return uc.p.PublishStagesFetched(ctx, season)
}
