package match

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// TimelineClient fetches a match's penalties and assists from the FIFA API.
	TimelineClient interface {
		GetMatchTimeline(ctx context.Context, matchID uint) (football.MatchTimeline, error)
	}

	// TimelineRepository saves a match's penalties and assists.
	TimelineRepository interface {
		SaveMatchTimeline(ctx context.Context, timeline football.MatchTimeline) error
	}

	// TimelineReader reads a stored match's penalties and assists.
	TimelineReader interface {
		GetMatchTimeline(ctx context.Context, matchID uint) (football.MatchTimeline, error)
	}

	// FetchMatchTimeline saves a match's penalties and assists.
	FetchMatchTimeline struct {
		c       TimelineClient
		r       TimelineRepository
		players PlayerEnsurer
	}

	// GetMatchTimeline reads a match's stored penalties, in kick order, and assists.
	GetMatchTimeline struct {
		r TimelineReader
	}
)

// NewFetchMatchTimeline wires a FetchMatchTimeline from its client and repository.
func NewFetchMatchTimeline(c TimelineClient, r TimelineRepository) *FetchMatchTimeline {
	return &FetchMatchTimeline{
		c: c,
		r: r,
	}
}

// NewGetMatchTimeline wires a GetMatchTimeline from its repository.
func NewGetMatchTimeline(r TimelineReader) *GetMatchTimeline {
	return &GetMatchTimeline{
		r: r,
	}
}

// WithPlayerFallback returns a FetchMatchTimeline that first saves, through ensure, the
// players its payload references that the squads left out.
func (uc FetchMatchTimeline) WithPlayerFallback(ensure PlayerEnsurer) *FetchMatchTimeline {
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

	if uc.players != nil {
		if err := uc.players.Ensure(ctx, matchTimelinePlayerIDs(timeline)); err != nil {
			return err
		}
	}

	return uc.r.SaveMatchTimeline(ctx, timeline)
}

// Execute returns the stored penalties and assists of a match.
func (uc GetMatchTimeline) Execute(ctx context.Context, matchID uint) (football.MatchTimeline, error) {
	return uc.r.GetMatchTimeline(ctx, matchID)
}

// matchTimelinePlayerIDs lists every player a match's penalties and assists
// point at.
func matchTimelinePlayerIDs(timeline football.MatchTimeline) []uint {
	var ids []uint

	for _, penalty := range timeline.Penalties {
		ids = append(ids, penalty.PlayerID)
		ids = appendOptionalID(ids, penalty.GoalkeeperID)
	}

	for _, assist := range timeline.Assists {
		ids = append(ids, assist.ScorerID, assist.AssistPlayerID)
	}

	return ids
}
