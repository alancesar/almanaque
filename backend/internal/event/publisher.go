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
	// Publisher publishes domain events to the message broker.
	Publisher struct {
		p message.Publisher
	}
)

// NewPublisher returns a Publisher that sends events through p.
func NewPublisher(p message.Publisher) *Publisher {
	return &Publisher{
		p: p,
	}
}

// PublishIngestionRequested publishes an ingestion command for competitionID.
func (p Publisher) PublishIngestionRequested(_ context.Context, competitionID uint) error {
	return p.publish(domainevent.IngestionRequested, domainevent.Competition{
		Type: domainevent.IngestionRequested,
		Payload: domainevent.CompetitionIngestion{
			CompetitionID: competitionID,
		},
	})
}

// PublishSeasonStatsRecomputeRequested publishes the command that recomputes
// the statistics of a season, reporting on run runID.
func (p Publisher) PublishSeasonStatsRecomputeRequested(_ context.Context, runID, seasonID uint, force bool) error {
	return p.publish(domainevent.SeasonStatsRecomputeRequested, domainevent.SeasonStatsRecompute{
		Type: domainevent.SeasonStatsRecomputeRequested,
		Payload: domainevent.SeasonStatsRecomputeRun{
			RunID:    runID,
			SeasonID: seasonID,
			Force:    force,
		},
	})
}

// PublishMatchSaved publishes the match-saved event for match.
func (p Publisher) PublishMatchSaved(_ context.Context, match football.Match) error {
	return p.publish(domainevent.MatchSaved, domainevent.Match{
		Type:    domainevent.MatchSaved,
		Payload: match,
	})
}

// PublishSeasonSaved publishes the season saved event for season.
func (p Publisher) PublishSeasonSaved(_ context.Context, season football.Season) error {
	return p.publishSeason(domainevent.SeasonSaved, season)
}

// PublishStagesFetched publishes the stages fetched event for season.
func (p Publisher) PublishStagesFetched(_ context.Context, season football.Season) error {
	return p.publishSeason(domainevent.StagesFetched, season)
}

// PublishGroupsFetched publishes the groups fetched event for season.
func (p Publisher) PublishGroupsFetched(_ context.Context, season football.Season) error {
	return p.publishSeason(domainevent.GroupsFetched, season)
}

// PublishStadiumsFetched publishes the stadiums fetched event for season.
func (p Publisher) PublishStadiumsFetched(_ context.Context, season football.Season) error {
	return p.publishSeason(domainevent.StadiumsFetched, season)
}

// PublishSquadsFetched publishes the squads fetched event for season.
func (p Publisher) PublishSquadsFetched(_ context.Context, season football.Season) error {
	return p.publishSeason(domainevent.SquadsFetched, season)
}

// PublishMatchesFetched publishes the matches fetched event for season, once
// every one of its matches is stored.
func (p Publisher) PublishMatchesFetched(_ context.Context, season football.Season) error {
	return p.publishSeason(domainevent.MatchesFetched, season)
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
