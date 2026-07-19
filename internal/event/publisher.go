package event

import (
	"context"
	"encoding/json"
	domainevent "fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	Publisher struct {
		p message.Publisher
	}
)

func NewPublisher(p message.Publisher) *Publisher {
	return &Publisher{
		p: p,
	}
}

func (p Publisher) PublishMatchSaved(_ context.Context, match football.Match) error {
	payload, err := json.Marshal(domainevent.Match{
		Type:    domainevent.MatchSaved,
		Payload: match,
	})
	if err != nil {
		return err
	}

	return p.p.Publish(string(domainevent.MatchSaved), message.NewMessage(watermill.NewUUID(), payload))
}
