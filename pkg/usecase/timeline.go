package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// MatchTimelineClient fetches a match's penalties and assists from the FIFA API.
	MatchTimelineClient interface {
		GetMatchTimeline(matchID uint) (football.MatchTimeline, error)
	}

	// MatchTimelineRepository saves a match's penalties and assists.
	MatchTimelineRepository interface {
		SaveMatchTimeline(ctx context.Context, timeline football.MatchTimeline) error
	}

	// FetchMatchTimeline saves a match's penalties and assists.
	FetchMatchTimeline struct {
		c MatchTimelineClient
		r MatchTimelineRepository
	}
)

// NewFetchMatchTimeline wires a FetchMatchTimeline from its client and repository.
func NewFetchMatchTimeline(c MatchTimelineClient, r MatchTimelineRepository) *FetchMatchTimeline {
	return &FetchMatchTimeline{
		c: c,
		r: r,
	}
}

// Execute fetches and saves the penalties and assists of a match. Unlike
// FetchMatchDetails it never skips: a match with neither leaves no row to
// tell it was already fetched, and saving is an upsert, so running it again
// is harmless.
func (uc FetchMatchTimeline) Execute(ctx context.Context, matchID uint) error {
	timeline, err := uc.c.GetMatchTimeline(matchID)
	if err != nil {
		return err
	}

	return uc.r.SaveMatchTimeline(ctx, timeline)
}
