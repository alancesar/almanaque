package match

import (
	"context"
	"errors"
	"testing"
	"time"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
	"almanaque/pkg/job"
)

type (
	fakeBroadcastClient struct {
		byCountry map[string][]football.Broadcast
		errs      map[string]error
		asked     []string
	}

	fakeBroadcastRepository struct {
		countries []job.BroadcastCountry
		saved     map[string][]football.Broadcast
		saveErr   error
	}
)

func (f *fakeBroadcastClient) GetBroadcasts(_ context.Context, _ uint, countryCode string) ([]football.Broadcast, error) {
	f.asked = append(f.asked, countryCode)

	return f.byCountry[countryCode], f.errs[countryCode]
}

func (f *fakeBroadcastRepository) ListBroadcastCountries(_ context.Context, _ uint) ([]job.BroadcastCountry, error) {
	return f.countries, nil
}

func (f *fakeBroadcastRepository) SaveSeasonBroadcasts(_ context.Context, _ uint, countryCode string, broadcasts []football.Broadcast) error {
	if f.saveErr != nil {
		return f.saveErr
	}

	if f.saved == nil {
		f.saved = map[string][]football.Broadcast{}
	}

	f.saved[countryCode] = broadcasts

	return nil
}

func TestFetchBroadcasts_Execute(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	running := football.Season{SeasonID: 285023, EndDate: now.AddDate(0, 1, 0)}

	t.Run("replaces each configured country's broadcasts", func(t *testing.T) {
		t.Parallel()

		c := &fakeBroadcastClient{byCountry: map[string][]football.Broadcast{
			"BRA": {{MatchID: 1, ChannelID: 30}},
			"POR": {{MatchID: 1, ChannelID: 7}, {MatchID: 2, ChannelID: 7}},
		}}
		r := &fakeBroadcastRepository{countries: brazilAndPortugal()}
		uc := FetchBroadcasts{c: c, r: r, now: func() time.Time { return now }}

		if err := uc.Execute(t.Context(), running); err != nil {
			t.Fatal(err)
		}

		if len(r.saved["BRA"]) != 1 || len(r.saved["POR"]) != 2 {
			t.Errorf("saved = %+v, want 1 for BRA and 2 for POR", r.saved)
		}
	})

	t.Run("an ended season is not fetched", func(t *testing.T) {
		t.Parallel()

		c := &fakeBroadcastClient{}
		uc := FetchBroadcasts{c: c, r: &fakeBroadcastRepository{countries: brazilAndPortugal()}, now: func() time.Time { return now }}

		if err := uc.Execute(t.Context(), football.Season{SeasonID: 255711, EndDate: now.AddDate(-4, 0, 0)}); err != nil {
			t.Fatal(err)
		}

		if len(c.asked) != 0 {
			t.Errorf("asked FIFA for %v, want nothing", c.asked)
		}
	})

	t.Run("a country FIFA fails on does not stop the others, but fails the step", func(t *testing.T) {
		t.Parallel()

		boom := errors.New("boom")
		c := &fakeBroadcastClient{
			byCountry: map[string][]football.Broadcast{"POR": {{MatchID: 1, ChannelID: 7}}},
			errs:      map[string]error{"BRA": boom},
		}
		r := &fakeBroadcastRepository{countries: brazilAndPortugal()}
		uc := FetchBroadcasts{c: c, r: r, now: func() time.Time { return now }}

		if err := uc.Execute(t.Context(), running); !errors.Is(err, boom) {
			t.Errorf("err = %v, want %v", err, boom)
		}

		if _, ok := r.saved["BRA"]; ok || len(r.saved["POR"]) != 1 {
			t.Errorf("saved = %+v, want only POR", r.saved)
		}
	})
}

func TestNormalizeCountryCode(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ in, want string }{{"bra", "BRA"}, {" por ", "POR"}, {"ARG", "ARG"}} {
		if got, err := NormalizeCountryCode(tt.in); err != nil || got != tt.want {
			t.Errorf("NormalizeCountryCode(%q) = %q, %v, want %q", tt.in, got, err, tt.want)
		}
	}

	for _, in := range []string{"", "BR", "BRAZ", "B1A"} {
		if _, err := NormalizeCountryCode(in); !errors.Is(err, apperr.ErrInvalidInput) {
			t.Errorf("NormalizeCountryCode(%q) err = %v, want ErrInvalidInput", in, err)
		}
	}
}

func brazilAndPortugal() []job.BroadcastCountry {
	return []job.BroadcastCountry{{CountryCode: "BRA"}, {CountryCode: "POR"}}
}
