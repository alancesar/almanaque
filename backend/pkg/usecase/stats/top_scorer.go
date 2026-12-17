package stats

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// PlayerEnsurer stores any player in ids that is not stored yet, so
	// leaderboard rows referencing those players satisfy foreign keys.
	PlayerEnsurer interface {
		Ensure(ctx context.Context, ids []uint) error
	}

	// TopScorerClient fetches a season's scoring table from the FIFA API.
	TopScorerClient interface {
		GetTopScorers(ctx context.Context, seasonID uint) ([]football.TopScorer, error)
	}

	// TopScorerRepository saves a season's scoring table.
	TopScorerRepository interface {
		SaveTopScorers(ctx context.Context, scorers []football.TopScorer) error
	}

	// TopScorerReader reads a season's stored scoring table.
	TopScorerReader interface {
		ListTopScorers(ctx context.Context, seasonID uint) ([]football.TopScorerEntry, error)
	}

	// FetchTopScorers saves the scoring table of a season.
	FetchTopScorers struct {
		c       TopScorerClient
		r       TopScorerRepository
		players PlayerEnsurer
	}

	// ListTopScorers reads a season's stored scoring table.
	ListTopScorers struct {
		r TopScorerReader
	}
)

// NewFetchTopScorers wires a FetchTopScorers from its client and repository.
func NewFetchTopScorers(c TopScorerClient, r TopScorerRepository) *FetchTopScorers {
	return &FetchTopScorers{
		c: c,
		r: r,
	}
}

// NewListTopScorers wires a ListTopScorers from its repository.
func NewListTopScorers(r TopScorerReader) *ListTopScorers {
	return &ListTopScorers{
		r: r,
	}
}

// WithPlayerFallback returns a FetchTopScorers that first saves, through ensure, the
// players its payload references that the squads left out.
func (uc FetchTopScorers) WithPlayerFallback(ensure PlayerEnsurer) *FetchTopScorers {
	uc.players = ensure

	return &uc
}

// Execute fetches and saves the scoring table of the season. FIFA lists every
// player of the tournament, 1295 for the 2026 World Cup, most of them without
// a goal, and some not yet registered as players here, so only players who
// scored are kept.
func (uc FetchTopScorers) Execute(ctx context.Context, season football.Season) error {
	players, err := uc.c.GetTopScorers(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	scorers := make([]football.TopScorer, 0, len(players))

	for _, player := range players {
		if player.Goals > 0 {
			scorers = append(scorers, player)
		}
	}

	ids := make([]uint, len(scorers))
	for i, scorer := range scorers {
		ids[i] = scorer.PlayerID
	}

	if uc.players != nil {
		if err := uc.players.Ensure(ctx, ids); err != nil {
			return err
		}
	}

	return uc.r.SaveTopScorers(ctx, scorers)
}

// Execute returns the stored scoring table of a season by FIFA's rank.
func (uc ListTopScorers) Execute(ctx context.Context, seasonID uint) ([]football.TopScorerEntry, error) {
	return uc.r.ListTopScorers(ctx, seasonID)
}
