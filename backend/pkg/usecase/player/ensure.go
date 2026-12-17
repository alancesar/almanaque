package player

import (
	"context"
	"fmt"

	"almanaque/pkg/football"
)

type (
	// Ensurer stores any player in ids that is not stored yet, so downstream
	// rows referencing those players satisfy foreign keys.
	Ensurer interface {
		Ensure(ctx context.Context, ids []uint) error
	}

	// FallbackClient fetches a single player from the FIFA API.
	FallbackClient interface {
		GetPlayer(ctx context.Context, playerID uint) (football.Player, error)
	}

	// FallbackRepository finds the players that are not stored and saves
	// the ones fetched to fill the gap.
	FallbackRepository interface {
		MissingPlayerIDs(ctx context.Context, ids []uint) ([]uint, error)
		SavePlayers(ctx context.Context, players []football.Player) error
	}

	// EnsurePlayers stores the players a payload references that the squads
	// endpoint left out, so the rows that point at them keep their foreign keys.
	// A player who played a match can be missing from the squads (Szerfke,
	// Poland 1938, is one), and FIFA serves him from GET /players/{idPlayer}.
	EnsurePlayers struct {
		c FallbackClient
		r FallbackRepository
	}
)

// NewEnsurePlayers wires an EnsurePlayers from its client and repository.
func NewEnsurePlayers(c FallbackClient, r FallbackRepository) *EnsurePlayers {
	return &EnsurePlayers{
		c: c,
		r: r,
	}
}

// Execute saves, from FIFA, every player of ids that is not stored yet. A nil
// EnsurePlayers does nothing, so a use case built without the fallback keeps
// working. A player FIFA does not know fails with football.ErrRecordNotFound
// naming the ID: no placeholder row stands in for him, the event is parked and
// the gap stays visible.
func (uc *EnsurePlayers) Execute(ctx context.Context, ids []uint) error {
	if uc == nil || len(ids) == 0 {
		return nil
	}

	missing, err := uc.r.MissingPlayerIDs(ctx, ids)
	if err != nil {
		return err
	}

	if len(missing) == 0 {
		return nil
	}

	players := make([]football.Player, 0, len(missing))

	for _, id := range missing {
		p, err := uc.c.GetPlayer(ctx, id)
		if err != nil {
			return fmt.Errorf("fetch missing player %d: %w", id, err)
		}

		players = append(players, p)
	}

	return uc.r.SavePlayers(ctx, players)
}

// Ensure satisfies consumer-side PlayerEnsurer interfaces by delegating to
// Execute.
func (uc *EnsurePlayers) Ensure(ctx context.Context, ids []uint) error {
	return uc.Execute(ctx, ids)
}
