package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// StageRepository saves stages.
	StageRepository interface {
		SaveStages(ctx context.Context, stages []football.Stage) error
	}

	// StageClient fetches a season's stages from the FIFA API.
	StageClient interface {
		GetStagesBySeasonID(ctx context.Context, seasonID uint) ([]football.Stage, error)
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

// Execute saves the stages of the season in bulk, then publishes the
// stages-fetched event.
func (uc FetchStages) Execute(ctx context.Context, season football.Season) error {
	stages, err := uc.c.GetStagesBySeasonID(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	if err := uc.r.SaveStages(ctx, stages); err != nil {
		return err
	}

	return uc.p.PublishStagesFetched(ctx, season)
}
