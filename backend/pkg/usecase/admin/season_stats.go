package admin

import (
	"context"
	"errors"

	"almanaque/pkg/event"
	"almanaque/pkg/football"
	"almanaque/pkg/usecase/season"
)

type (
	// SeasonStatsStatusLister is what ListSeasonStatsStatus reads.
	SeasonStatsStatusLister interface {
		ListSeasonStatsStatus(ctx context.Context) ([]football.SeasonStatsStatus, error)
	}

	// SeasonStatsRunRecorder is what RequestSeasonStatsRecompute needs to
	// validate a season and record the queued run.
	SeasonStatsRunRecorder interface {
		GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error)
		ListSeasonIDs(ctx context.Context) ([]uint, error)
		CreateSeasonStatsRun(ctx context.Context, seasonID uint, force bool) (football.JobRun, error)
		FinishSeasonStatsRun(ctx context.Context, runID uint, result football.SeasonRecompute, failure string) error
	}

	// SeasonStatsRecomputePublisher publishes commands requesting the recompute
	// of a season's statistics.
	SeasonStatsRecomputePublisher interface {
		PublishSeasonStatsRecomputeRequested(ctx context.Context, runID, seasonID uint, force bool) error
	}

	// SeasonStatsRunStore is what RunSeasonStatsRecompute needs to report on a
	// run besides the recompute itself.
	SeasonStatsRunStore interface {
		season.StatsRecomputer
		StartJobRun(ctx context.Context, runID uint) (football.JobStatus, error)
		FinishSeasonStatsRun(ctx context.Context, runID uint, result football.SeasonRecompute, failure string) error
	}

	// ListSeasonStatsStatus lists every season with the state of its
	// statistics and its last recompute run.
	ListSeasonStatsStatus struct {
		r SeasonStatsStatusLister
	}

	// RequestSeasonStatsRecompute queues the recompute of one season's
	// statistics for the worker.
	RequestSeasonStatsRecompute struct {
		r SeasonStatsRunRecorder
		p SeasonStatsRecomputePublisher
	}

	// RequestAllSeasonStatsRecompute queues one recompute run per stored season.
	RequestAllSeasonStatsRecompute struct {
		one *RequestSeasonStatsRecompute
		r   SeasonStatsRunRecorder
	}

	// RunSeasonStatsRecompute is the worker side: it recomputes the statistics
	// of a queued run's season and records the outcome on the run.
	RunSeasonStatsRecompute struct {
		r SeasonStatsRunStore
	}
)

// NewListSeasonStatsStatus wires a ListSeasonStatsStatus from its repository.
func NewListSeasonStatsStatus(r SeasonStatsStatusLister) *ListSeasonStatsStatus {
	return &ListSeasonStatsStatus{r: r}
}

// NewRequestSeasonStatsRecompute wires a RequestSeasonStatsRecompute from its
// repository and command publisher.
func NewRequestSeasonStatsRecompute(r SeasonStatsRunRecorder, p SeasonStatsRecomputePublisher) *RequestSeasonStatsRecompute {
	return &RequestSeasonStatsRecompute{r: r, p: p}
}

// NewRequestAllSeasonStatsRecompute wires a RequestAllSeasonStatsRecompute from
// the single-season usecase and its repository.
func NewRequestAllSeasonStatsRecompute(one *RequestSeasonStatsRecompute, r SeasonStatsRunRecorder) *RequestAllSeasonStatsRecompute {
	return &RequestAllSeasonStatsRecompute{one: one, r: r}
}

// NewRunSeasonStatsRecompute wires a RunSeasonStatsRecompute from its
// repository.
func NewRunSeasonStatsRecompute(r SeasonStatsRunStore) *RunSeasonStatsRecompute {
	return &RunSeasonStatsRecompute{r: r}
}

// Execute lists the seasons with their statistics state and last run.
func (uc ListSeasonStatsStatus) Execute(ctx context.Context) ([]football.SeasonStatsStatus, error) {
	return uc.r.ListSeasonStatsStatus(ctx)
}

// Execute records a queued run for seasonID and publishes the command for the
// worker. An unknown season returns an error wrapping football.ErrRecordNotFound
// and a season with a run still active one wrapping football.ErrConflict. When
// the command cannot be published the run is marked as failed.
func (uc RequestSeasonStatsRecompute) Execute(ctx context.Context, seasonID uint, force bool) (football.JobRun, error) {
	if _, err := uc.r.GetSeasonByID(ctx, seasonID); err != nil {
		return football.JobRun{}, err
	}

	run, err := uc.r.CreateSeasonStatsRun(ctx, seasonID, force)
	if err != nil {
		return football.JobRun{}, err
	}

	if err := uc.p.PublishSeasonStatsRecomputeRequested(ctx, run.RunID, seasonID, force); err != nil {
		// The detached context lets the run be closed even when ctx is the reason
		// the publish failed; otherwise the unique index would block the season.
		finishErr := uc.r.FinishSeasonStatsRun(context.WithoutCancel(ctx), run.RunID, football.SeasonRecompute{}, "publish command: "+err.Error())

		return football.JobRun{}, errors.Join(err, finishErr)
	}

	return run, nil
}

// Execute queues a recompute run for every stored season. A season that
// already has an active run is skipped and counted, not an error.
func (uc RequestAllSeasonStatsRecompute) Execute(ctx context.Context, force bool) (football.SeasonStatsRequest, error) {
	ids, err := uc.r.ListSeasonIDs(ctx)
	if err != nil {
		return football.SeasonStatsRequest{}, err
	}

	var request football.SeasonStatsRequest

	for _, id := range ids {
		_, err := uc.one.Execute(ctx, id, force)

		switch {
		case err == nil:
			request.Queued++
		case errors.Is(err, football.ErrConflict):
			request.Skipped++
		default:
			return request, err
		}
	}

	return request, nil
}

// Execute recomputes the statistics of the run's season and records the
// outcome. A run already succeeded (a redelivered command) is left alone. A
// failure is recorded and returned so the worker retries it on the same run.
func (uc RunSeasonStatsRecompute) Execute(ctx context.Context, run event.SeasonStatsRecomputeRun) error {
	previous, err := uc.r.StartJobRun(ctx, run.RunID)
	if err != nil {
		return err
	}

	if previous == football.JobSucceeded {
		return nil
	}

	results, err := season.NewRecomputeSeasonStats(uc.r).Execute(ctx, run.SeasonID, run.Force)
	if err != nil {
		finishErr := uc.r.FinishSeasonStatsRun(context.WithoutCancel(ctx), run.RunID, football.SeasonRecompute{}, err.Error())

		return errors.Join(err, finishErr)
	}

	return uc.r.FinishSeasonStatsRun(ctx, run.RunID, results[0], "")
}
