package usecase

import (
	"context"
	"fmt"

	"almanaque/pkg/football"
)

type (
	// PlayerFallbackClient fetches a single player from the FIFA API.
	PlayerFallbackClient interface {
		GetPlayer(ctx context.Context, playerID uint) (football.Player, error)
	}

	// PlayerFallbackRepository finds the players that are not stored and saves
	// the ones fetched to fill the gap.
	PlayerFallbackRepository interface {
		MissingPlayerIDs(ctx context.Context, ids []uint) ([]uint, error)
		SavePlayers(ctx context.Context, players []football.Player) error
	}

	// EnsurePlayers stores the players a payload references that the squads
	// endpoint left out, so the rows that point at them keep their foreign keys.
	// A player who played a match can be missing from the squads (Szerfke,
	// Poland 1938, is one), and FIFA serves him from GET /players/{idPlayer}.
	EnsurePlayers struct {
		c PlayerFallbackClient
		r PlayerFallbackRepository
	}
)

// NewEnsurePlayers wires an EnsurePlayers from its client and repository.
func NewEnsurePlayers(c PlayerFallbackClient, r PlayerFallbackRepository) *EnsurePlayers {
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
		player, err := uc.c.GetPlayer(ctx, id)
		if err != nil {
			return fmt.Errorf("fetch missing player %d: %w", id, err)
		}

		players = append(players, player)
	}

	return uc.r.SavePlayers(ctx, players)
}

// matchDetailsPlayerIDs lists every player a match's details point at: the
// team sheets, goals (and the goalkeeper who conceded), bookings and
// substitutions.
func matchDetailsPlayerIDs(details football.MatchDetails) []uint {
	var ids []uint

	for _, team := range []football.TeamSheet{details.HomeTeam, details.AwayTeam} {
		for _, player := range team.Players {
			ids = append(ids, player.PlayerID)
		}

		for _, goal := range team.Goals {
			ids = append(ids, goal.PlayerID)
			ids = appendOptionalID(ids, goal.ConcededGoalkeeperID)
		}

		for _, booking := range team.Bookings {
			ids = appendOptionalID(ids, booking.PlayerID)
		}

		for _, substitution := range team.Substitutions {
			ids = appendOptionalID(ids, substitution.PlayerOffID)
			ids = appendOptionalID(ids, substitution.PlayerOnID)
		}
	}

	return ids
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

func appendOptionalID(ids []uint, id *uint) []uint {
	if id == nil {
		return ids
	}

	return append(ids, *id)
}
