package event

import (
	"context"
	"encoding/json"
	domainevent "fifa-dataset/pkg/event"

	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	MatchDetailsFetcher interface {
		Execute(ctx context.Context, matchID uint) error
	}

	MatchSavedHandler struct {
		fetchDetails MatchDetailsFetcher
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
