package match

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// Client fetches a season's matches from the FIFA API.
	Client interface {
		GetMatchesBySeasonID(ctx context.Context, seasonID uint) ([]football.Match, error)
	}

	// Repository saves matches in bulk.
	Repository interface {
		SaveMatches(ctx context.Context, matches []football.Match) error
	}

	// EventPublisher announces that a match has been saved, and that all
	// of a season's matches are.
	EventPublisher interface {
		PublishMatchSaved(ctx context.Context, match football.Match) error
		PublishMatchesFetched(ctx context.Context, season football.Season) error
	}

	// Lister lists a season's stored matches.
	Lister interface {
		ListMatches(ctx context.Context, filter football.MatchFilter) ([]football.MatchEntry, error)
	}

	// Reader reads a stored match.
	Reader interface {
		GetMatchByID(ctx context.Context, matchID uint) (football.Match, error)
	}

	// FetchMatches saves the matches of a season and announces each one.
	FetchMatches struct {
		c Client
		r Repository
		p EventPublisher
	}

	// GetMatch reads a stored match.
	GetMatch struct {
		r Reader
	}

	// ListMatches lists a season's matches in kickoff order, each with its
	// teams, stadium, stage and group.
	ListMatches struct {
		r Lister
	}
)

// NewFetchMatches wires a FetchMatches from its client, repository and publisher.
func NewFetchMatches(c Client, r Repository, p EventPublisher) *FetchMatches {
	return &FetchMatches{
		c: c,
		r: r,
		p: p,
	}
}

// NewGetMatch wires a GetMatch from its repository.
func NewGetMatch(r Reader) *GetMatch {
	return &GetMatch{
		r: r,
	}
}

// NewListMatches wires a ListMatches from its repository.
func NewListMatches(r Lister) *ListMatches {
	return &ListMatches{
		r: r,
	}
}

// Execute returns the match, or an error wrapping football.ErrRecordNotFound
// when it is unknown.
func (uc GetMatch) Execute(ctx context.Context, matchID uint) (football.Match, error) {
	return uc.r.GetMatchByID(ctx, matchID)
}

// Execute returns the season's matches narrowed by the filter, or an error
// wrapping football.ErrRecordNotFound when the season is unknown.
func (uc ListMatches) Execute(ctx context.Context, filter football.MatchFilter) ([]football.MatchEntry, error) {
	return uc.r.ListMatches(ctx, filter)
}

// Execute saves the season's matches in bulk and publishes a match-saved event
// for every one that has details to fetch, then a matches-fetched event for the
// season: whatever needs the season's teams and matches stored waits on it.
//
// A match still ToBePlayed or Live is saved but not published: its team sheets,
// goals and timeline do not exist yet (or are partial), and a details fetch
// that stored them half-done would never be redone, since FetchMatchDetails
// skips matches that already have details. The next run publishes it once it
// has been played.
func (uc FetchMatches) Execute(ctx context.Context, season football.Season) error {
	matches, err := uc.c.GetMatchesBySeasonID(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	if err := uc.r.SaveMatches(ctx, matches); err != nil {
		return err
	}

	for _, m := range matches {
		if m.MatchStatus == football.MatchStatusToBePlayed || m.MatchStatus == football.MatchStatusLive {
			continue
		}

		// Published even when the match already existed, so a pipeline re-run
		// re-drives the details consumer (which is idempotent).
		if err := uc.p.PublishMatchSaved(ctx, m); err != nil {
			return err
		}
	}

	return uc.p.PublishMatchesFetched(ctx, season)
}
