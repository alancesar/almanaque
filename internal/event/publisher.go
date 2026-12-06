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
	return p.publish(domainevent.MatchSaved, domainevent.Match{
		Type:    domainevent.MatchSaved,
		Payload: match,
	})
}

func (p Publisher) PublishSeasonSaved(_ context.Context, season football.Season) error {
	return p.publishSeason(domainevent.SeasonSaved, season)
}

func (p Publisher) PublishStagesFetched(_ context.Context, season football.Season) error {
	return p.publishSeason(domainevent.StagesFetched, season)
}

func (p Publisher) PublishGroupsFetched(_ context.Context, season football.Season) error {
	return p.publishSeason(domainevent.GroupsFetched, season)
}

func (p Publisher) PublishStadiumsFetched(_ context.Context, season football.Season) error {
	return p.publishSeason(domainevent.StadiumsFetched, season)
}

func (p Publisher) PublishSquadsFetched(_ context.Context, season football.Season) error {
	return p.publishSeason(domainevent.SquadsFetched, season)
}

func (p Publisher) publishSeason(t domainevent.Type, season football.Season) error {
	return p.publish(t, domainevent.Season{
		Type:    t,
		Payload: season,
	})
}

// publish marshals the envelope and publishes it on the topic named after its
// event type — the Type value is the wire/topic name.
func (p Publisher) publish(t domainevent.Type, envelope any) error {
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}

	return p.p.Publish(string(t), message.NewMessage(watermill.NewUUID(), payload))
}
