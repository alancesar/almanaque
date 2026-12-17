package stats

import (
	"context"

	"almanaque/pkg/football"
)

type (
	// TopAttemptClient fetches a season's attempts table from the FIFA API.
	TopAttemptClient interface {
		GetTopAttempts(ctx context.Context, seasonID uint) ([]football.TopAttempt, error)
	}

	// TopAttemptRepository saves a season's attempts table.
	TopAttemptRepository interface {
		SaveTopAttempts(ctx context.Context, attempts []football.TopAttempt) error
	}

	// TopAttemptReader reads a season's stored attempts table.
	TopAttemptReader interface {
		ListTopAttempts(ctx context.Context, seasonID uint) ([]football.TopAttemptEntry, error)
	}

	// FetchTopAttempts saves the attempts table of a season.
	FetchTopAttempts struct {
		c       TopAttemptClient
		r       TopAttemptRepository
		players PlayerEnsurer
	}

	// ListTopAttempts reads a season's stored attempts table.
	ListTopAttempts struct {
		r TopAttemptReader
	}
)

// NewFetchTopAttempts wires a FetchTopAttempts from its client and repository.
func NewFetchTopAttempts(c TopAttemptClient, r TopAttemptRepository) *FetchTopAttempts {
	return &FetchTopAttempts{
		c: c,
		r: r,
	}
}

// NewListTopAttempts wires a ListTopAttempts from its repository.
func NewListTopAttempts(r TopAttemptReader) *ListTopAttempts {
	return &ListTopAttempts{
		r: r,
	}
}

// WithPlayerFallback returns a FetchTopAttempts that first saves, through ensure, the
// players its payload references that the squads left out.
func (uc FetchTopAttempts) WithPlayerFallback(ensure PlayerEnsurer) *FetchTopAttempts {
	uc.players = ensure

	return &uc
}

// Execute fetches and saves the attempts table of the season, keeping only
// players who recorded at least one attempt.
func (uc FetchTopAttempts) Execute(ctx context.Context, season football.Season) error {
	players, err := uc.c.GetTopAttempts(ctx, season.SeasonID)
	if err != nil {
		return err
	}

	attempts := make([]football.TopAttempt, 0, len(players))

	for _, player := range players {
		if player.Attempts > 0 {
			attempts = append(attempts, player)
		}
	}

	ids := make([]uint, len(attempts))
	for i, attempt := range attempts {
		ids[i] = attempt.PlayerID
	}

	if uc.players != nil {
		if err := uc.players.Ensure(ctx, ids); err != nil {
			return err
		}
	}

	return uc.r.SaveTopAttempts(ctx, attempts)
}

// Execute returns the stored attempts table of a season by FIFA's rank.
func (uc ListTopAttempts) Execute(ctx context.Context, seasonID uint) ([]football.TopAttemptEntry, error) {
	return uc.r.ListTopAttempts(ctx, seasonID)
}
