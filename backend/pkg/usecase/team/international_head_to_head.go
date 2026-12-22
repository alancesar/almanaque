package team

import (
	"context"
	"fmt"
	"time"

	"almanaque/pkg/apperr"
	"almanaque/pkg/football"
)

const (
	// internationalTimeout is how long a page waits for FIFA, which takes 0.3 to
	// 0.7 s when it is well.
	internationalTimeout = 8 * time.Second
)

type (
	// InternationalMatchesClient fetches the matches FIFA has between two teams.
	InternationalMatchesClient interface {
		GetInternationalMatches(ctx context.Context, teamAID, teamBID uint) ([]football.InternationalMatch, error)
	}

	// InternationalReader reads the two teams and which matches are stored.
	InternationalReader interface {
		GetTeamByID(ctx context.Context, teamID uint) (football.Team, error)
		ListStoredMatchIDs(ctx context.Context, matchIDs []uint) ([]uint, error)
		ListTeamHeirs(ctx context.Context) (football.TeamHeirs, error)
	}

	// GetInternationalHeadToHead builds the record between two national teams
	// over every match FIFA has of them, not only the stored ones.
	GetInternationalHeadToHead struct {
		r InternationalReader
		c InternationalMatchesClient
	}
)

// NewGetInternationalHeadToHead wires a GetInternationalHeadToHead from its
// repository and client.
func NewGetInternationalHeadToHead(r InternationalReader, c InternationalMatchesClient) *GetInternationalHeadToHead {
	return &GetInternationalHeadToHead{r: r, c: c}
}

// Execute returns the record between teamAID and teamBID with their latest
// matches, up to limit when it is given. Both teams must be stored, so FIFA is
// never asked about an arbitrary ID. When FIFA does not answer, the error wraps
// apperr.ErrUnavailable.
func (uc GetInternationalHeadToHead) Execute(ctx context.Context, teamAID, teamBID uint, limit *uint) (football.InternationalHeadToHead, error) {
	if teamAID == teamBID {
		return football.InternationalHeadToHead{}, fmt.Errorf("%w: the two teams must be different", apperr.ErrInvalidInput)
	}

	if limit != nil && *limit == 0 {
		return football.InternationalHeadToHead{}, fmt.Errorf("%w: limit must be greater than zero", apperr.ErrInvalidInput)
	}

	teamA, err := uc.r.GetTeamByID(ctx, teamAID)
	if err != nil {
		return football.InternationalHeadToHead{}, err
	}

	teamB, err := uc.r.GetTeamByID(ctx, teamBID)
	if err != nil {
		return football.InternationalHeadToHead{}, err
	}

	if _, err := resolveMatchupGender(teamA.Gender, teamB.Gender); err != nil {
		return football.InternationalHeadToHead{}, err
	}

	heirs, err := uc.r.ListTeamHeirs(ctx)
	if err != nil {
		return football.InternationalHeadToHead{}, err
	}

	fetchCtx, cancel := context.WithTimeout(ctx, internationalTimeout)
	defer cancel()

	matches, err := uc.c.GetInternationalMatches(fetchCtx, teamAID, teamBID)
	if err != nil {
		return football.InternationalHeadToHead{}, fmt.Errorf("%w: %w", apperr.ErrUnavailable, err)
	}

	h2h := buildInternationalHeadToHead(teamA, teamB, matches, heirs)
	if limit != nil {
		h2h.Matches = h2h.Matches[:min(*limit, uint(len(h2h.Matches)))]
	}

	if err := uc.keepStoredIDs(ctx, h2h.Matches); err != nil {
		return football.InternationalHeadToHead{}, err
	}

	return h2h, nil
}

// keepStoredIDs clears the ID of the matches that are not stored, which have no
// page to link to.
func (uc GetInternationalHeadToHead) keepStoredIDs(ctx context.Context, matches []football.InternationalMatch) error {
	var ids []uint

	for _, m := range matches {
		if m.MatchID != nil {
			ids = append(ids, *m.MatchID)
		}
	}

	if len(ids) == 0 {
		return nil
	}

	found, err := uc.r.ListStoredMatchIDs(ctx, ids)
	if err != nil {
		return err
	}

	stored := make(map[uint]bool, len(found))
	for _, id := range found {
		stored[id] = true
	}

	for i := range matches {
		if id := matches[i].MatchID; id != nil && !stored[*id] {
			matches[i].MatchID = nil
		}
	}

	return nil
}

func buildInternationalHeadToHead(teamA, teamB football.Team, matches []football.InternationalMatch, heirs football.TeamHeirs) football.InternationalHeadToHead {
	h2h := football.InternationalHeadToHead{
		TeamA:   football.InternationalSide{Team: teamA},
		TeamB:   football.InternationalSide{Team: teamB},
		Matches: make([]football.InternationalMatch, 0, len(matches)),
	}

	for _, m := range matches {
		goalsA, goalsB, ok := goalsBySide(teamA.TeamID, teamB.TeamID, m, heirs)
		if !ok || m.Status != football.MatchStatusPlayed {
			continue
		}

		h2h.Matches = append(h2h.Matches, m)
		h2h.MatchesPlayed++
		h2h.TeamA.Goals += goalsA
		h2h.TeamB.Goals += goalsB

		switch {
		case goalsA > goalsB:
			h2h.TeamA.Wins++
		case goalsB > goalsA:
			h2h.TeamB.Wins++
		default:
			h2h.Draws++
		}
	}

	return h2h
}

// goalsBySide returns the goals of teamA and teamB in m, whichever side each
// was on. One recognized side is enough; ok is false when neither is.
func goalsBySide(teamAID, teamBID uint, m football.InternationalMatch, heirs football.TeamHeirs) (goalsA, goalsB uint, ok bool) {
	home, away := m.HomeTeam.TeamID, m.AwayTeam.TeamID

	switch {
	case heirs.Represents(home, teamAID), heirs.Represents(away, teamBID):
		return m.Score.Home, m.Score.Away, true
	case heirs.Represents(home, teamBID), heirs.Represents(away, teamAID):
		return m.Score.Away, m.Score.Home, true
	default:
		return 0, 0, false
	}
}
