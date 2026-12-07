package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	// StageRepository saves and looks up stages.
	StageRepository interface {
		SaveStage(ctx context.Context, stage football.Stage) error
		GetStageByID(ctx context.Context, stageID uint) (football.Stage, error)
	}

	// StageClient fetches a season's stages from the FIFA API.
	StageClient interface {
		GetStagesBySeasonID(seasonID uint) ([]football.Stage, error)
	}

	// StageEventPublisher announces that a season's stages have been fetched.
	StageEventPublisher interface {
		PublishStagesFetched(ctx context.Context, season football.Season) error
	}

	// FetchStages saves the stages of a season and announces that it is done.
	FetchStages struct {
		r StageRepository
		c StageClient
		p StageEventPublisher
	}
)

// NewFetchStages wires a FetchStages from its client, repository and publisher.
func NewFetchStages(c StageClient, r StageRepository, p StageEventPublisher) *FetchStages {
	return &FetchStages{
		r: r,
		c: c,
		p: p,
	}
}

// Execute saves the stages of the season that are not stored yet, then publishes
// the stages-fetched event.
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
