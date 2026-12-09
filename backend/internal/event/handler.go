package event

import (
	"context"
	"encoding/json"

	domainevent "fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"

	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	// CompetitionExecutor is a usecase driven by an ingestion-requested command
	// (such as Backfill).
	CompetitionExecutor interface {
		Execute(ctx context.Context, competitionID uint) error
	}

	// IngestionRequestedHandler adapts a competition ingestion usecase to a
	// watermill handler.
	IngestionRequestedHandler struct {
		exec CompetitionExecutor
	}

	// MatchExecutor is one usecase driven by a match-saved event, such as
	// fetching the match's details or its timeline.
	MatchExecutor interface {
		Execute(ctx context.Context, matchID uint) error
	}

	// MatchSavedHandler adapts any match usecase to a watermill handler: each
	// consumer group on the match-saved stream wires its own MatchExecutor, so
	// details and timeline ingestion run in parallel off the same event.
	MatchSavedHandler struct {
		exec MatchExecutor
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

// NewIngestionRequestedHandler returns a handler that runs exec for each
// ingestion-requested command.
func NewIngestionRequestedHandler(exec CompetitionExecutor) *IngestionRequestedHandler {
	return &IngestionRequestedHandler{
		exec: exec,
	}
}

// NewMatchSavedHandler returns a handler that runs exec for each match-saved
// event.
func NewMatchSavedHandler(exec MatchExecutor) *MatchSavedHandler {
	return &MatchSavedHandler{
		exec: exec,
	}
}

// NewSeasonEventHandler returns a handler that runs exec for each season-chain
// event.
func NewSeasonEventHandler(exec SeasonExecutor) *SeasonEventHandler {
	return &SeasonEventHandler{
		exec: exec,
	}
}

// Handle decodes an ingestion-requested command and runs the usecase for its
// competition.
func (h IngestionRequestedHandler) Handle(msg *message.Message) error {
	var evt domainevent.Competition
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload.CompetitionID)
}

// Handle decodes a match-saved event and runs the usecase for its match.
func (h MatchSavedHandler) Handle(msg *message.Message) error {
	var evt domainevent.Match
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload.MatchID)
}

// Handle decodes a season-chain event and runs the usecase step for its season.
func (h SeasonEventHandler) Handle(msg *message.Message) error {
	var evt domainevent.Season
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload)
}
