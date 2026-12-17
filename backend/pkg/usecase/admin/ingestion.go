package admin

import (
	"context"
	"errors"
	"slices"
	"strings"

	"almanaque/pkg/event"
	"almanaque/pkg/football"
	"almanaque/pkg/usecase/competition"
)

type (
	// AvailableCompetitionClient fetches the catalog of FIFA competitions.
	AvailableCompetitionClient interface {
		GetCompetitions(ctx context.Context) ([]football.Competition, error)
	}

	// IngestionPublisher publishes commands requesting competition ingestion.
	IngestionPublisher interface {
		PublishIngestionRequested(ctx context.Context, runID, competitionID uint) error
	}

	// IngestionRunRecorder records the queued run of an ingestion and closes it
	// when the command cannot be published.
	IngestionRunRecorder interface {
		CreateIngestionRun(ctx context.Context, competitionID uint) (football.JobRun, error)
		FinishIngestionRun(ctx context.Context, runID uint, failure string) error
	}

	// IngestionRunLister reads the latest ingestion run of the competitions.
	IngestionRunLister interface {
		ListLastIngestionRuns(ctx context.Context) (map[uint]football.IngestionRun, error)
	}

	// IngestionRunGetter reads the latest ingestion run of a competition.
	IngestionRunGetter interface {
		GetLastIngestionRun(ctx context.Context, competitionID uint) (football.IngestionRun, error)
	}

	// IngestionRunStore is what RunIngestion needs to report on a run besides the
	// backfill itself.
	IngestionRunStore interface {
		StartJobRun(ctx context.Context, runID uint) (football.JobStatus, error)
		FinishIngestionRun(ctx context.Context, runID uint, failure string) error
		SettleIngestionRun(ctx context.Context, runID uint) error
	}

	// CompetitionBackfiller loads a competition and publishes its seasons.
	CompetitionBackfiller interface {
		Execute(ctx context.Context, competitionID uint) error
	}

	// ListAvailableCompetitions lists FIFA competitions available for
	// ingestion, annotated with their local storage status.
	ListAvailableCompetitions struct {
		c AvailableCompetitionClient
		r competition.Lister
		l IngestionRunLister
	}

	// RequestIngestion records a queued ingestion run and enqueues the backfill
	// command for the worker.
	RequestIngestion struct {
		r IngestionRunRecorder
		p IngestionPublisher
	}

	// RunIngestion is the worker side: it starts the run of a queued ingestion,
	// runs the backfill and, if that fails, records the failure. The seasons it
	// published close the run themselves, step by step.
	RunIngestion struct {
		r IngestionRunStore
		b CompetitionBackfiller
	}

	// GetIngestionRun returns the latest ingestion run of a competition with
	// every step of each season.
	GetIngestionRun struct {
		r IngestionRunGetter
	}
)

// NewListAvailableCompetitions wires a ListAvailableCompetitions from its FIFA
// client and local repository.
func NewListAvailableCompetitions(c AvailableCompetitionClient, r competition.Lister, l IngestionRunLister) *ListAvailableCompetitions {
	return &ListAvailableCompetitions{
		c: c,
		r: r,
		l: l,
	}
}

// NewRequestIngestion wires a RequestIngestion from its run recorder and command
// publisher.
func NewRequestIngestion(r IngestionRunRecorder, p IngestionPublisher) *RequestIngestion {
	return &RequestIngestion{
		r: r,
		p: p,
	}
}

// NewRunIngestion wires a RunIngestion from its run store and backfill.
func NewRunIngestion(r IngestionRunStore, b CompetitionBackfiller) *RunIngestion {
	return &RunIngestion{
		r: r,
		b: b,
	}
}

// NewGetIngestionRun wires a GetIngestionRun from its repository.
func NewGetIngestionRun(r IngestionRunGetter) *GetIngestionRun {
	return &GetIngestionRun{
		r: r,
	}
}

// Execute fetches FIFA's competition catalog, cross-references it against
// locally stored competitions, and returns the list sorted by name.
func (uc ListAvailableCompetitions) Execute(ctx context.Context) ([]football.AvailableCompetition, error) {
	catalog, err := uc.c.GetCompetitions(ctx)
	if err != nil {
		return nil, err
	}

	stored, err := uc.r.ListCompetitions(ctx)
	if err != nil {
		return nil, err
	}

	runs, err := uc.l.ListLastIngestionRuns(ctx)
	if err != nil {
		return nil, err
	}

	byID := make(map[uint]football.CompetitionSummary, len(stored))
	for _, s := range stored {
		byID[s.CompetitionID] = s
	}

	available := make([]football.AvailableCompetition, len(catalog))
	for i, c := range catalog {
		summary, ok := byID[c.CompetitionID]
		available[i] = football.AvailableCompetition{
			Competition: c,
			Ingested:    ok,
			Seasons:     summary.Seasons,
		}

		if run, ok := runs[c.CompetitionID]; ok {
			available[i].LastRun = &run
		}
	}

	slices.SortFunc(available, func(a, b football.AvailableCompetition) int {
		if cmp := strings.Compare(a.Name, b.Name); cmp != 0 {
			return cmp
		}

		if a.CompetitionID < b.CompetitionID {
			return -1
		}
		if a.CompetitionID > b.CompetitionID {
			return 1
		}

		return 0
	})

	return available, nil
}

// Execute records a queued run for competitionID and publishes the command for
// the worker. A competition with a run still active returns an error wrapping
// football.ErrConflict. When the command cannot be published the run is marked
// as failed.
func (uc RequestIngestion) Execute(ctx context.Context, competitionID uint) (football.JobRun, error) {
	run, err := uc.r.CreateIngestionRun(ctx, competitionID)
	if err != nil {
		return football.JobRun{}, err
	}

	if err := uc.p.PublishIngestionRequested(ctx, run.RunID, competitionID); err != nil {
		// The detached context lets the run be closed even when ctx is the reason
		// the publish failed; otherwise the unique index would block the competition.
		finishErr := uc.r.FinishIngestionRun(context.WithoutCancel(ctx), run.RunID, "publish command: "+err.Error())

		return football.JobRun{}, errors.Join(err, finishErr)
	}

	return run, nil
}

// Execute starts the run and backfills its competition, handing the run to the
// context so the events it publishes belong to it. A run already succeeded (a
// redelivered command) is left alone. A failure is recorded and returned so the
// worker retries it on the same run; on success the run stays running until its
// steps finish, unless the competition has no season.
func (uc RunIngestion) Execute(ctx context.Context, cmd event.CompetitionIngestion) error {
	previous, err := uc.r.StartJobRun(ctx, cmd.RunID)
	if err != nil {
		return err
	}

	if previous == football.JobSucceeded {
		return nil
	}

	if err := uc.b.Execute(event.WithRunID(ctx, cmd.RunID), cmd.CompetitionID); err != nil {
		finishErr := uc.r.FinishIngestionRun(context.WithoutCancel(ctx), cmd.RunID, err.Error())

		return errors.Join(err, finishErr)
	}

	return uc.r.SettleIngestionRun(ctx, cmd.RunID)
}

// Execute returns the latest ingestion run of competitionID. A competition
// without a run returns an error wrapping football.ErrRecordNotFound.
func (uc GetIngestionRun) Execute(ctx context.Context, competitionID uint) (football.IngestionRun, error) {
	return uc.r.GetLastIngestionRun(ctx, competitionID)
}
