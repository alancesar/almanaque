package match

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
	"almanaque/pkg/job"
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
		ListBroadcastCountries(ctx context.Context, seasonID uint) ([]job.BroadcastCountry, error)
		SaveSeasonBroadcasts(ctx context.Context, seasonID uint, countryCode string, broadcasts []football.Broadcast) error
	}

	// BroadcastReader reads a match's stored broadcasts.
	BroadcastReader interface {
		HasBroadcastCountry(ctx context.Context, countryCode string) (bool, error)
		ListMatchBroadcasts(ctx context.Context, matchID uint, countryCode string) ([]football.Broadcast, error)
	}

	// FetchBroadcasts is the ingestion step that stores where to watch the
	// matches of a season that has not ended, for the configured countries.
	FetchBroadcasts struct {
		c   BroadcastClient
		r   BroadcastRepository
		now func() time.Time
	}

	// GetMatchBroadcasts reads the channels that show a match in a country.
	GetMatchBroadcasts struct {
		r BroadcastReader
	}
)

// NewFetchBroadcasts wires a FetchBroadcasts from its client and repository.
func NewFetchBroadcasts(c BroadcastClient, r BroadcastRepository) *FetchBroadcasts {
	return &FetchBroadcasts{c: c, r: r, now: time.Now}
}

// NewGetMatchBroadcasts wires a GetMatchBroadcasts from its repository.
func NewGetMatchBroadcasts(r BroadcastReader) *GetMatchBroadcasts {
	return &GetMatchBroadcasts{r: r}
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

	_, failures, err := FetchSeasonBroadcasts(ctx, uc.c, uc.r, season.SeasonID, countries)

	return errors.Join(failures, err)
}

// Execute returns the channels that show matchID in countryCode, DefaultBroadcastCountry
// when it is empty. A country that is not configured returns an error wrapping
// apperr.ErrInvalidInput.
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
		return nil, fmt.Errorf("%w: broadcasts are not stored for %s", apperr.ErrInvalidInput, countryCode)
	}

	return uc.r.ListMatchBroadcasts(ctx, matchID, countryCode)
}

// NormalizeCountryCode upper-cases and trims a country code and checks it is
// three letters; anything else returns an error wrapping apperr.ErrInvalidInput.
func NormalizeCountryCode(code string) (string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if !countryCodePattern.MatchString(code) {
		return "", fmt.Errorf("%w: country code %q is not three letters", apperr.ErrInvalidInput, code)
	}

	return code, nil
}

// FetchSeasonBroadcasts stores seasonID's broadcasts for each country and counts what
// it stored. FIFA failing on a country is counted and joined into failures, and
// the other countries still run; err is what stops the whole fetch (the
// database, a cancelled context).
func FetchSeasonBroadcasts(
	ctx context.Context,
	c BroadcastClient,
	r BroadcastRepository,
	seasonID uint,
	countries []job.BroadcastCountry,
) (result job.BroadcastsResult, failures, err error) {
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
