package season

import (
	"context"
	"errors"
	"fmt"

	"almanaque/pkg/football"
)

type (
	// RunningReader lists the stored seasons being played.
	RunningReader interface {
		ListRunningSeasons(ctx context.Context) ([]football.Season, error)
	}

	// RefreshPublisher announces that the squads of a season are stored, which is
	// what starts the fetch of its matches.
	RefreshPublisher interface {
		PublishSquadsFetched(ctx context.Context, season football.Season) error
	}

	// RefreshRunning fetches the matches of the running seasons again, and with
	// them everything that waits on the matches: standings, rankings, statistics.
	RefreshRunning struct {
		r RunningReader
		p RefreshPublisher
	}
)

// NewRefreshRunning wires a RefreshRunning from its repository and publisher.
func NewRefreshRunning(r RunningReader, p RefreshPublisher) *RefreshRunning {
	return &RefreshRunning{
		r: r,
		p: p,
	}
}

// Execute republishes the squads-fetched event of every running season and
// returns how many it published. It enters the ingestion chain there because the
// steps before it (stages, groups, stadiums, squads) hardly change once a season
// has started. The events belong to no ingestion run, so no admin run reports
// them. A season that fails to publish does not stop the others.
func (uc RefreshRunning) Execute(ctx context.Context) (int, error) {
	seasons, err := uc.r.ListRunningSeasons(ctx)
	if err != nil {
		return 0, err
	}

	var errs []error

	for _, season := range seasons {
		if err := uc.p.PublishSquadsFetched(ctx, season); err != nil {
			errs = append(errs, fmt.Errorf("season %d: %w", season.SeasonID, err))
		}
	}

	return len(seasons) - len(errs), errors.Join(errs...)
}
