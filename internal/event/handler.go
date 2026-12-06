package event

import (
	"context"
	"encoding/json"

	domainevent "fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"

	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	MatchDetailsFetcher interface {
		Execute(ctx context.Context, matchID uint) error
	}

	MatchSavedHandler struct {
		fetchDetails MatchDetailsFetcher
	}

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

func NewMatchSavedHandler(fetchDetails MatchDetailsFetcher) *MatchSavedHandler {
	return &MatchSavedHandler{
		fetchDetails: fetchDetails,
	}
}

func (h MatchSavedHandler) Handle(msg *message.Message) error {
	var evt domainevent.Match
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.fetchDetails.Execute(msg.Context(), evt.Payload.MatchID)
}

func NewSeasonEventHandler(exec SeasonExecutor) *SeasonEventHandler {
	return &SeasonEventHandler{
		exec: exec,
	}
}

func (h SeasonEventHandler) Handle(msg *message.Message) error {
	var evt domainevent.Season
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload)
}
