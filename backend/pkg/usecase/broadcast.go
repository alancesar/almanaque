package usecase

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"almanaque/pkg/event"
	"almanaque/pkg/football"
)

const (
	// DefaultBroadcastCountry is the country the public broadcasts of a match
	// are read for when the request names none.
	DefaultBroadcastCountry = "BRA"
)

var (
	countryCodePattern = regexp.MustCompile(`^[A-Z]{3}$`)
)

type (
	// BroadcastClient fetches a season's broadcasts in a country from the FIFA
	// API.
	BroadcastClient interface {
		GetBroadcasts(ctx context.Context, seasonID uint, countryCode string) ([]football.Broadcast, error)
	}

	// BroadcastRepository is what fetching a season's broadcasts needs: the
	// countries to fetch and where to save them.
	BroadcastRepository interface {
		ListBroadcastCountries(ctx context.Context, seasonID uint) ([]football.BroadcastCountry, error)
		SaveSeasonBroadcasts(ctx context.Context, seasonID uint, countryCode string, broadcasts []football.Broadcast) error
	}

	// BroadcastCountryStore is the list of countries the broadcasts are fetched for.
	BroadcastCountryStore interface {
		ListBroadcastCountries(ctx context.Context, seasonID uint) ([]football.BroadcastCountry, error)
		AddBroadcastCountry(ctx context.Context, countryCode string) error
		RemoveBroadcastCountry(ctx context.Context, countryCode string) error
	}

	// BroadcastReader reads a match's stored broadcasts.
	BroadcastReader interface {
		HasBroadcastCountry(ctx context.Context, countryCode string) (bool, error)
		ListMatchBroadcasts(ctx context.Context, matchID uint, countryCode string) ([]football.Broadcast, error)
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
		BroadcastRepository
		StartJobRun(ctx context.Context, runID uint) (football.JobStatus, error)
		FinishBroadcastsRun(ctx context.Context, runID uint, result football.BroadcastsResult, failure string) error
	}

	// FetchBroadcasts is the ingestion step that stores where to watch the
	// matches of a season that has not ended, for the configured countries.
	FetchBroadcasts struct {
		c   BroadcastClient
		r   BroadcastRepository
		now func() time.Time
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

	// GetMatchBroadcasts reads the channels that show a match in a country.
	GetMatchBroadcasts struct {
		r BroadcastReader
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
		c BroadcastClient
		r BroadcastRunStore
	}
)

// NewFetchBroadcasts wires a FetchBroadcasts from its client and repository.
func NewFetchBroadcasts(c BroadcastClient, r BroadcastRepository) *FetchBroadcasts {
	return &FetchBroadcasts{c: c, r: r, now: time.Now}
}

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

// NewGetMatchBroadcasts wires a GetMatchBroadcasts from its repository.
func NewGetMatchBroadcasts(r BroadcastReader) *GetMatchBroadcasts {
	return &GetMatchBroadcasts{r: r}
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
func NewRunBroadcastsRefresh(c BroadcastClient, r BroadcastRunStore) *RunBroadcastsRefresh {
	return &RunBroadcastsRefresh{c: c, r: r}
}

// Execute stores the broadcasts of season for every configured country, each
// replacing what that country had. A season that has already ended is skipped:
// its schedule no longer changes, and the admin's refresh still fetches it. A
// country FIFA fails on does not stop the others; the errors come back joined.
func (uc FetchBroadcasts) Execute(ctx context.Context, season football.Season) error {
	if !season.EndDate.IsZero() && season.EndDate.Before(uc.now()) {
		return nil
	}

	countries, err := uc.r.ListBroadcastCountries(ctx, 0)
	if err != nil {
		return err
	}

	_, failures, err := fetchBroadcasts(ctx, uc.c, uc.r, season.SeasonID, countries)

	return errors.Join(failures, err)
}

// Execute lists the configured countries.
func (uc ListBroadcastCountries) Execute(ctx context.Context) ([]football.BroadcastCountry, error) {
	return uc.r.ListBroadcastCountries(ctx, 0)
}

// Execute adds a country, whose code is normalised; an invalid one returns an
// error wrapping football.ErrInvalidInput.
func (uc AddBroadcastCountry) Execute(ctx context.Context, code string) error {
	code, err := NormalizeCountryCode(code)
	if err != nil {
		return err
	}

	return uc.r.AddBroadcastCountry(ctx, code)
}

// Execute removes a country; one not on the list returns an error wrapping
// football.ErrRecordNotFound.
func (uc RemoveBroadcastCountry) Execute(ctx context.Context, code string) error {
	code, err := NormalizeCountryCode(code)
	if err != nil {
		return err
	}

	return uc.r.RemoveBroadcastCountry(ctx, code)
}

// Execute returns the channels that show matchID in countryCode, DefaultBroadcastCountry
// when it is empty. A country that is not configured returns an error wrapping
// football.ErrInvalidInput.
func (uc GetMatchBroadcasts) Execute(ctx context.Context, matchID uint, countryCode string) ([]football.Broadcast, error) {
	if countryCode == "" {
		countryCode = DefaultBroadcastCountry
	}

	countryCode, err := NormalizeCountryCode(countryCode)
	if err != nil {
		return nil, err
	}

	configured, err := uc.r.HasBroadcastCountry(ctx, countryCode)
	if err != nil {
		return nil, err
	}

	if !configured {
		return nil, fmt.Errorf("%w: broadcasts are not stored for %s", football.ErrInvalidInput, countryCode)
	}

	return uc.r.ListMatchBroadcasts(ctx, matchID, countryCode)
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

	result, _, err := fetchBroadcasts(ctx, uc.c, uc.r, seasonID, countries)

	return result, err
}

// NormalizeCountryCode upper-cases and trims a country code and checks it is
// three letters; anything else returns an error wrapping football.ErrInvalidInput.
func NormalizeCountryCode(code string) (string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if !countryCodePattern.MatchString(code) {
		return "", fmt.Errorf("%w: country code %q is not three letters", football.ErrInvalidInput, code)
	}

	return code, nil
}

// fetchBroadcasts stores seasonID's broadcasts for each country and counts what
// it stored. FIFA failing on a country is counted and joined into failures, and
// the other countries still run; err is what stops the whole fetch (the
// database, a cancelled context).
func fetchBroadcasts(
	ctx context.Context,
	c BroadcastClient,
	r BroadcastRepository,
	seasonID uint,
	countries []football.BroadcastCountry,
) (result football.BroadcastsResult, failures, err error) {
	var errs []error

	for _, country := range countries {
		if err := ctx.Err(); err != nil {
			return result, nil, err
		}

		broadcasts, err := c.GetBroadcasts(ctx, seasonID, country.CountryCode)
		if err != nil {
			result.Failed++

			errs = append(errs, fmt.Errorf("fetch broadcasts of %s: %w", country.CountryCode, err))

			continue
		}

		if err := r.SaveSeasonBroadcasts(ctx, seasonID, country.CountryCode, broadcasts); err != nil {
			return result, nil, err
		}

		result.Countries++
		result.Channels += uint(len(broadcasts))
		result.Matches += distinctMatches(broadcasts)
	}

	return result, errors.Join(errs...), nil
}

func distinctMatches(broadcasts []football.Broadcast) uint {
	seen := make(map[uint]struct{}, len(broadcasts))
	for _, b := range broadcasts {
		seen[b.MatchID] = struct{}{}
	}

	return uint(len(seen))
}
