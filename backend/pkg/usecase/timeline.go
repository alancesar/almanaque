package usecase

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// MatchTimelineClient fetches a match's penalties and assists from the FIFA API.
	MatchTimelineClient interface {
		GetMatchTimeline(ctx context.Context, matchID uint) (football.MatchTimeline, error)
	}

	// MatchTimelineRepository saves a match's penalties and assists.
	MatchTimelineRepository interface {
		SaveMatchTimeline(ctx context.Context, timeline football.MatchTimeline) error
	}

	// MatchTimelineReader reads a stored match's penalties and assists.
	MatchTimelineReader interface {
		GetMatchTimeline(ctx context.Context, matchID uint) (football.MatchTimeline, error)
	}

	// FetchMatchTimeline saves a match's penalties and assists.
	FetchMatchTimeline struct {
		c       MatchTimelineClient
		r       MatchTimelineRepository
		players *EnsurePlayers
	}

	// GetMatchTimeline reads a match's stored penalties, in kick order, and assists.
	GetMatchTimeline struct {
		r MatchTimelineReader
	}
)

// NewFetchMatchTimeline wires a FetchMatchTimeline from its client and repository.
func NewFetchMatchTimeline(c MatchTimelineClient, r MatchTimelineRepository) *FetchMatchTimeline {
	return &FetchMatchTimeline{
		c: c,
		r: r,
	}
}

// NewGetMatchTimeline wires a GetMatchTimeline from its repository.
func NewGetMatchTimeline(r MatchTimelineReader) *GetMatchTimeline {
	return &GetMatchTimeline{
		r: r,
	}
}

// WithPlayerFallback returns a FetchMatchTimeline that first saves, through ensure, the
// players its payload references that the squads left out.
func (uc FetchMatchTimeline) WithPlayerFallback(ensure *EnsurePlayers) *FetchMatchTimeline {
	uc.players = ensure

	return &uc
}

// Execute fetches and saves the penalties and assists of a match. Unlike
// FetchMatchDetails it never skips: a match with neither leaves no row to
// tell it was already fetched, and saving is an upsert, so running it again
// is harmless.
func (uc FetchMatchTimeline) Execute(ctx context.Context, matchID uint) error {
	timeline, err := uc.c.GetMatchTimeline(ctx, matchID)
	if err != nil {
		return err
	}

	if err := uc.players.Execute(ctx, matchTimelinePlayerIDs(timeline)); err != nil {
		return err
	}

	return uc.r.SaveMatchTimeline(ctx, timeline)
}

// Execute returns the stored penalties and assists of a match.
func (uc GetMatchTimeline) Execute(ctx context.Context, matchID uint) (football.MatchTimeline, error) {
	return uc.r.GetMatchTimeline(ctx, matchID)
}
