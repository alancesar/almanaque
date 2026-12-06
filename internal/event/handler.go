package event

import (
	"context"
	"encoding/json"

	domainevent "fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"

	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	// MatchDetailsFetcher fetches and stores the details of one match.
	MatchDetailsFetcher interface {
		Execute(ctx context.Context, matchID uint) error
	}

	// MatchSavedHandler fetches a match's details when it receives a
	// match-saved event.
	MatchSavedHandler struct {
		fetchDetails MatchDetailsFetcher
	}

	// SeasonExecutor is one season-chain usecase step.
	SeasonExecutor interface {
		Execute(ctx context.Context, season football.Season) error
	}

	// SeasonEventHandler adapts any season-chain usecase to a watermill
	// handler: every season-chain event carries the same Season envelope, so
	// one handler type serves stages, groups, stadiums, squads, and matches.
	SeasonEventHandler struct {
		exec SeasonExecutor
	}
)

// NewMatchSavedHandler returns a handler that runs fetchDetails for each
// match-saved event.
func NewMatchSavedHandler(fetchDetails MatchDetailsFetcher) *MatchSavedHandler {
	return &MatchSavedHandler{
		fetchDetails: fetchDetails,
	}
}

// NewSeasonEventHandler returns a handler that runs exec for each season-chain
// event.
func NewSeasonEventHandler(exec SeasonExecutor) *SeasonEventHandler {
	return &SeasonEventHandler{
		exec: exec,
	}
}

// Handle decodes a match-saved event and fetches the details of its match.
func (h MatchSavedHandler) Handle(msg *message.Message) error {
	var evt domainevent.Match
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.fetchDetails.Execute(msg.Context(), evt.Payload.MatchID)
}

// Handle decodes a season-chain event and runs the usecase step for its season.
func (h SeasonEventHandler) Handle(msg *message.Message) error {
	var evt domainevent.Season
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload)
}
