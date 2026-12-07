package usecase

import (
	"context"
	"errors"

	"fifa-dataset/pkg/football"
)

type (
	// MatchClient fetches a season's matches from the FIFA API.
	MatchClient interface {
		GetMatchesBySeasonID(seasonID uint) ([]football.Match, error)
	}

	// MatchRepository saves and looks up matches.
	MatchRepository interface {
		SaveMatch(ctx context.Context, match football.Match) error
		GetMatchByID(ctx context.Context, matchID uint) (football.Match, error)
	}

	// MatchEventPublisher announces that a match has been saved, and that all
	// of a season's matches are.
	MatchEventPublisher interface {
		PublishMatchSaved(ctx context.Context, match football.Match) error
		PublishMatchesFetched(ctx context.Context, season football.Season) error
	}

	// MatchLister lists a season's stored matches.
	MatchLister interface {
		ListMatches(ctx context.Context, filter football.MatchFilter) ([]football.MatchEntry, error)
	}

	// MatchReader reads a stored match.
	MatchReader interface {
		GetMatchByID(ctx context.Context, matchID uint) (football.Match, error)
	}

	// FetchMatches saves the matches of a season and announces each one.
	FetchMatches struct {
		c MatchClient
		r MatchRepository
		p MatchEventPublisher
	}

	// GetMatch reads a stored match.
	GetMatch struct {
		r MatchReader
	}

	// ListMatches lists a season's matches in kickoff order, each with its
	// teams, stadium, stage and group.
	ListMatches struct {
		r MatchLister
	}
)

// NewFetchMatches wires a FetchMatches from its client, repository and publisher.
func NewFetchMatches(c MatchClient, r MatchRepository, p MatchEventPublisher) *FetchMatches {
	return &FetchMatches{
		c: c,
		r: r,
		p: p,
	}
}

// NewGetMatch wires a GetMatch from its repository.
func NewGetMatch(r MatchReader) *GetMatch {
	return &GetMatch{
		r: r,
	}
}

// NewListMatches wires a ListMatches from its repository.
func NewListMatches(r MatchLister) *ListMatches {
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

// Execute saves the matches of the season that are not stored yet and publishes a
// match-saved event for every one of them, then a matches-fetched event for the
// season: whatever needs the season's teams and matches stored waits on it.
func (uc FetchMatches) Execute(ctx context.Context, season football.Season) error {
	matches, err := uc.c.GetMatchesBySeasonID(season.SeasonID)
	if err != nil {
		return err
	}

	for _, m := range matches {
		if _, err := uc.r.GetMatchByID(ctx, m.MatchID); errors.Is(err, football.ErrRecordNotFound) {
			if err := uc.r.SaveMatch(ctx, m); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		// Published even when the match already existed, so a pipeline re-run
		// re-drives the details consumer (which is idempotent).
		if err := uc.p.PublishMatchSaved(ctx, m); err != nil {
			return err
		}
	}

	return uc.p.PublishMatchesFetched(ctx, season)
}
