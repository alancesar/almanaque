package season

import (
	"context"

	"almanaque/pkg/football"
)

// FlagShowUpcomingSeasons is the feature flag that lets the API show the next
// upcoming season of each competition.
const (
	FlagShowUpcomingSeasons = "show-upcoming-seasons"
)

type (
	// FeatureFlags tells whether a feature flag is on.
	FeatureFlags interface {
		Enabled(name string) bool
	}

	// UpcomingReader lists the stored seasons that have not started.
	UpcomingReader interface {
		ListUpcomingSeasons(ctx context.Context) ([]football.Season, error)
	}

	// Visibility decides which seasons the public API shows. A season
	// that has started is always shown. Of the upcoming ones only the next of
	// each competition is, and only while FlagShowUpcomingSeasons is on.
	Visibility struct {
		r     UpcomingReader
		flags FeatureFlags
	}
)

// NewVisibility wires a Visibility from its repository and flags.
func NewVisibility(r UpcomingReader, flags FeatureFlags) *Visibility {
	return &Visibility{
		r:     r,
		flags: flags,
	}
}

// Hidden returns the IDs of the seasons the public API must not show.
func (uc Visibility) Hidden(ctx context.Context) (map[uint]struct{}, error) {
	upcoming, err := uc.r.ListUpcomingSeasons(ctx)
	if err != nil {
		return nil, err
	}

	shown := make(map[uint]struct{})

	if uc.flags.Enabled(FlagShowUpcomingSeasons) {
		next := make(map[uint]football.Season)

		for _, s := range upcoming {
			if current, ok := next[s.CompetitionID]; !ok || startsBefore(s, current) {
				next[s.CompetitionID] = s
			}
		}

		for _, s := range next {
			shown[s.SeasonID] = struct{}{}
		}
	}

	hidden := make(map[uint]struct{}, len(upcoming))

	for _, s := range upcoming {
		if _, ok := shown[s.SeasonID]; !ok {
			hidden[s.SeasonID] = struct{}{}
		}
	}

	return hidden, nil
}

// Visible tells whether the public API shows the season. A season that is not
// stored is visible: reading it reports the missing record.
func (uc Visibility) Visible(ctx context.Context, seasonID uint) (bool, error) {
	hidden, err := uc.Hidden(ctx)
	if err != nil {
		return false, err
	}

	_, isHidden := hidden[seasonID]

	return !isHidden, nil
}

func startsBefore(a, b football.Season) bool {
	if c := a.StartDate.Compare(b.StartDate); c != 0 {
		return c < 0
	}

	return a.SeasonID < b.SeasonID
}
