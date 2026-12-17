package admin

import (
	"context"
	"errors"

	"almanaque/pkg/event"
	"almanaque/pkg/football"
	"almanaque/pkg/usecase/match"
)

type (
	// BroadcastCountryStore is the list of countries the broadcasts are fetched for.
	BroadcastCountryStore interface {
		ListBroadcastCountries(ctx context.Context, seasonID uint) ([]football.BroadcastCountry, error)
		AddBroadcastCountry(ctx context.Context, countryCode string) error
		RemoveBroadcastCountry(ctx context.Context, countryCode string) error
	}

	// BroadcastLister is what ListSeasonBroadcasts reads.
	BroadcastLister interface {
		GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error)
		ListBroadcastCountries(ctx context.Context, seasonID uint) ([]football.BroadcastCountry, error)
		GetLastBroadcastsRun(ctx context.Context, seasonID uint) (football.JobRun, error)
	}

	// BroadcastRunRecorder is what RequestBroadcastsRefresh needs to validate its
	// target and record the queued run.
	BroadcastRunRecorder interface {
		GetSeasonByID(ctx context.Context, seasonID uint) (football.Season, error)
		CreateBroadcastsRun(ctx context.Context, seasonID uint) (football.JobRun, error)
		FinishBroadcastsRun(ctx context.Context, runID uint, result football.BroadcastsResult, failure string) error
	}

	// BroadcastsRefreshPublisher publishes commands requesting the refresh of a
	// season's broadcasts.
	BroadcastsRefreshPublisher interface {
		PublishBroadcastsRefreshRequested(ctx context.Context, runID, seasonID uint) error
	}

	// BroadcastRunStore is what RunBroadcastsRefresh needs besides the client.
	BroadcastRunStore interface {
		match.BroadcastRepository
		StartJobRun(ctx context.Context, runID uint) (football.JobStatus, error)
		FinishBroadcastsRun(ctx context.Context, runID uint, result football.BroadcastsResult, failure string) error
	}

	// ListBroadcastCountries lists the countries the broadcasts are fetched for.
	ListBroadcastCountries struct {
		r BroadcastCountryStore
	}

	// AddBroadcastCountry adds a country to the list.
	AddBroadcastCountry struct {
		r BroadcastCountryStore
	}

	// RemoveBroadcastCountry takes a country off the list.
	RemoveBroadcastCountry struct {
		r BroadcastCountryStore
	}

	// ListSeasonBroadcasts lists what is stored of a season's broadcasts per
	// country and its last refresh run.
	ListSeasonBroadcasts struct {
		r BroadcastLister
	}

	// RequestBroadcastsRefresh queues the refresh of a season's broadcasts for
	// the worker.
	RequestBroadcastsRefresh struct {
		r BroadcastRunRecorder
		p BroadcastsRefreshPublisher
	}

	// RunBroadcastsRefresh is the worker side: it fetches the broadcasts of a
	// queued run and records the outcome on the run.
	RunBroadcastsRefresh struct {
		c match.BroadcastClient
		r BroadcastRunStore
	}
)

// NewListBroadcastCountries wires a ListBroadcastCountries from its repository.
func NewListBroadcastCountries(r BroadcastCountryStore) *ListBroadcastCountries {
	return &ListBroadcastCountries{r: r}
}

// NewAddBroadcastCountry wires an AddBroadcastCountry from its repository.
func NewAddBroadcastCountry(r BroadcastCountryStore) *AddBroadcastCountry {
	return &AddBroadcastCountry{r: r}
}

// NewRemoveBroadcastCountry wires a RemoveBroadcastCountry from its repository.
func NewRemoveBroadcastCountry(r BroadcastCountryStore) *RemoveBroadcastCountry {
	return &RemoveBroadcastCountry{r: r}
}

// NewListSeasonBroadcasts wires a ListSeasonBroadcasts from its repository.
func NewListSeasonBroadcasts(r BroadcastLister) *ListSeasonBroadcasts {
	return &ListSeasonBroadcasts{r: r}
}

// NewRequestBroadcastsRefresh wires a RequestBroadcastsRefresh from its
// repository and command publisher.
func NewRequestBroadcastsRefresh(r BroadcastRunRecorder, p BroadcastsRefreshPublisher) *RequestBroadcastsRefresh {
	return &RequestBroadcastsRefresh{r: r, p: p}
}

// NewRunBroadcastsRefresh wires a RunBroadcastsRefresh from its client and
// repository.
func NewRunBroadcastsRefresh(c match.BroadcastClient, r BroadcastRunStore) *RunBroadcastsRefresh {
	return &RunBroadcastsRefresh{c: c, r: r}
}

// Execute lists the configured countries.
func (uc ListBroadcastCountries) Execute(ctx context.Context) ([]football.BroadcastCountry, error) {
	return uc.r.ListBroadcastCountries(ctx, 0)
}

// Execute adds a country, whose code is normalised; an invalid one returns an
// error wrapping football.ErrInvalidInput.
func (uc AddBroadcastCountry) Execute(ctx context.Context, code string) error {
	code, err := match.NormalizeCountryCode(code)
	if err != nil {
		return err
	}

	return uc.r.AddBroadcastCountry(ctx, code)
}

// Execute removes a country; one not on the list returns an error wrapping
// football.ErrRecordNotFound.
func (uc RemoveBroadcastCountry) Execute(ctx context.Context, code string) error {
	code, err := match.NormalizeCountryCode(code)
	if err != nil {
		return err
	}

	return uc.r.RemoveBroadcastCountry(ctx, code)
}

// Execute returns what is stored of seasonID's broadcasts per configured
// country and the last refresh run. An unknown season returns an error wrapping
// football.ErrRecordNotFound.
func (uc ListSeasonBroadcasts) Execute(ctx context.Context, seasonID uint) (football.SeasonBroadcasts, error) {
	if _, err := uc.r.GetSeasonByID(ctx, seasonID); err != nil {
		return football.SeasonBroadcasts{}, err
	}

	countries, err := uc.r.ListBroadcastCountries(ctx, seasonID)
	if err != nil {
		return football.SeasonBroadcasts{}, err
	}

	result := football.SeasonBroadcasts{SeasonID: seasonID, Countries: countries}

	run, err := uc.r.GetLastBroadcastsRun(ctx, seasonID)

	switch {
	case err == nil:
		result.LastRun = &run
	case !errors.Is(err, football.ErrRecordNotFound):
		return football.SeasonBroadcasts{}, err
	}

	return result, nil
}

// Execute records a queued run for seasonID and publishes the command for the
// worker. An unknown season returns an error wrapping football.ErrRecordNotFound
// and a run still active for it one wrapping football.ErrConflict. When the
// command cannot be published the run is marked as failed.
func (uc RequestBroadcastsRefresh) Execute(ctx context.Context, seasonID uint) (football.JobRun, error) {
	if _, err := uc.r.GetSeasonByID(ctx, seasonID); err != nil {
		return football.JobRun{}, err
	}

	run, err := uc.r.CreateBroadcastsRun(ctx, seasonID)
	if err != nil {
		return football.JobRun{}, err
	}

	if err := uc.p.PublishBroadcastsRefreshRequested(ctx, run.RunID, seasonID); err != nil {
		// The detached context lets the run be closed even when ctx is the reason
		// the publish failed; otherwise the unique index would block every run.
		finishErr := uc.r.FinishBroadcastsRun(context.WithoutCancel(ctx), run.RunID, football.BroadcastsResult{}, "publish command: "+err.Error())

		return football.JobRun{}, errors.Join(err, finishErr)
	}

	return run, nil
}

// Execute fetches the broadcasts of the run's season for every configured
// country, ended season or not, and records the outcome. A run already
// succeeded (a redelivered command) is left alone. A country FIFA fails on is
// counted in the result, not returned: only an error that stops the run (the
// database, a cancelled context) is recorded as the run's failure and returned,
// so the worker retries it on the same run.
func (uc RunBroadcastsRefresh) Execute(ctx context.Context, run event.BroadcastsRefreshRun) error {
	previous, err := uc.r.StartJobRun(ctx, run.RunID)
	if err != nil {
		return err
	}

	if previous == football.JobSucceeded {
		return nil
	}

	result, err := uc.fetch(ctx, run.SeasonID)
	if err != nil {
		finishErr := uc.r.FinishBroadcastsRun(context.WithoutCancel(ctx), run.RunID, football.BroadcastsResult{}, err.Error())

		return errors.Join(err, finishErr)
	}

	return uc.r.FinishBroadcastsRun(ctx, run.RunID, result, "")
}

func (uc RunBroadcastsRefresh) fetch(ctx context.Context, seasonID uint) (football.BroadcastsResult, error) {
	countries, err := uc.r.ListBroadcastCountries(ctx, 0)
	if err != nil {
		return football.BroadcastsResult{}, err
	}

	result, _, err := match.FetchSeasonBroadcasts(ctx, uc.c, uc.r, seasonID, countries)

	return result, err
}
