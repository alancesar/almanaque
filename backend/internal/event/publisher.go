package event

import (
	"context"
	"encoding/json"
	"maps"
	"strconv"

	domainevent "almanaque/pkg/event"
	"almanaque/pkg/football"
	"almanaque/pkg/job"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// Metadata keys of the messages: the first two of those that belong to an
// ingestion run, MetadataHandler of those meant for that handler alone.
const (
	MetadataRunID    = "run_id"
	MetadataSeasonID = "season_id"
	MetadataHandler  = "handler"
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

// PublishIngestionRequested publishes an ingestion command for competitionID,
// reporting on run runID.
func (p Publisher) PublishIngestionRequested(ctx context.Context, runID, competitionID uint) error {
	return p.publish(domainevent.WithRunID(ctx, runID), domainevent.IngestionRequested, domainevent.Competition{
		Type: domainevent.IngestionRequested,
		Payload: domainevent.CompetitionIngestion{
			RunID:         runID,
			CompetitionID: competitionID,
		},
	}, nil)
}

// PublishSeasonStatsRecomputeRequested publishes the command that recomputes
// the statistics of a season, reporting on run runID.
func (p Publisher) PublishSeasonStatsRecomputeRequested(ctx context.Context, runID, seasonID uint, force bool) error {
	return p.publish(ctx, domainevent.SeasonStatsRecomputeRequested, domainevent.SeasonStatsRecompute{
		Type: domainevent.SeasonStatsRecomputeRequested,
		Payload: domainevent.SeasonStatsRecomputeRun{
			RunID:    runID,
			SeasonID: seasonID,
			Force:    force,
		},
	}, nil)
}

// PublishStadiumPhotosDownloadRequested publishes the command that downloads
// the photos of a season's stadiums, or of stadiumID alone when it is not zero,
// reporting on run runID.
func (p Publisher) PublishStadiumPhotosDownloadRequested(ctx context.Context, runID, seasonID, stadiumID uint) error {
	return p.publish(ctx, domainevent.StadiumPhotosDownloadRequested, domainevent.StadiumPhotosDownload{
		Type: domainevent.StadiumPhotosDownloadRequested,
		Payload: domainevent.StadiumPhotosDownloadRun{
			RunID:     runID,
			SeasonID:  seasonID,
			StadiumID: stadiumID,
		},
	}, nil)
}

// PublishPlayerPhotosDownloadRequested publishes the command that downloads the
// player photos not stored yet, reporting on run runID.
func (p Publisher) PublishPlayerPhotosDownloadRequested(ctx context.Context, runID uint) error {
	return p.publish(ctx, domainevent.PlayerPhotosDownloadRequested, domainevent.PlayerPhotosDownload{
		Type:    domainevent.PlayerPhotosDownloadRequested,
		Payload: domainevent.PlayerPhotosDownloadRun{RunID: runID},
	}, nil)
}

// PublishBroadcastsRefreshRequested publishes the command that refreshes the
// broadcasts of seasonID, reporting on run runID.
func (p Publisher) PublishBroadcastsRefreshRequested(ctx context.Context, runID, seasonID uint) error {
	return p.publish(ctx, domainevent.BroadcastsRefreshRequested, domainevent.BroadcastsRefresh{
		Type:    domainevent.BroadcastsRefreshRequested,
		Payload: domainevent.BroadcastsRefreshRun{RunID: runID, SeasonID: seasonID},
	}, nil)
}

// PublishTeamRankingsRefreshRequested publishes the command that refreshes
// FIFA's world rankings, reporting on run runID.
func (p Publisher) PublishTeamRankingsRefreshRequested(ctx context.Context, runID uint) error {
	return p.publish(ctx, domainevent.TeamRankingsRefreshRequested, domainevent.TeamRankingsRefresh{
		Type:    domainevent.TeamRankingsRefreshRequested,
		Payload: domainevent.TeamRankingsRefreshRun{RunID: runID},
	}, nil)
}

// PublishMatchSaved publishes the match-saved event for match.
func (p Publisher) PublishMatchSaved(ctx context.Context, match football.Match) error {
	return p.publish(ctx, domainevent.MatchSaved, domainevent.Match{
		Type:    domainevent.MatchSaved,
		Payload: match,
	}, nil)
}

// PublishPlayerPhotoSaved publishes the player-photo-saved event for photo.
func (p Publisher) PublishPlayerPhotoSaved(ctx context.Context, photo football.PlayerPhoto) error {
	return p.publish(ctx, domainevent.PlayerPhotoSaved, domainevent.PlayerPhoto{
		Type:    domainevent.PlayerPhotoSaved,
		Payload: photo,
	}, nil)
}

// PublishSeasonSaved publishes the season saved event for season.
func (p Publisher) PublishSeasonSaved(ctx context.Context, season football.Season) error {
	return p.publishSeason(ctx, domainevent.SeasonSaved, season)
}

// PublishStagesFetched publishes the stages fetched event for season.
func (p Publisher) PublishStagesFetched(ctx context.Context, season football.Season) error {
	return p.publishSeason(ctx, domainevent.StagesFetched, season)
}

// PublishGroupsFetched publishes the groups fetched event for season.
func (p Publisher) PublishGroupsFetched(ctx context.Context, season football.Season) error {
	return p.publishSeason(ctx, domainevent.GroupsFetched, season)
}

// PublishStadiumsFetched publishes the stadiums fetched event for season.
func (p Publisher) PublishStadiumsFetched(ctx context.Context, season football.Season) error {
	return p.publishSeason(ctx, domainevent.StadiumsFetched, season)
}

// PublishSquadsFetched publishes the squads fetched event for season.
func (p Publisher) PublishSquadsFetched(ctx context.Context, season football.Season) error {
	return p.publishSeason(ctx, domainevent.SquadsFetched, season)
}

// PublishMatchesFetched publishes the matches fetched event for season, once
// every one of its matches is stored.
func (p Publisher) PublishMatchesFetched(ctx context.Context, season football.Season) error {
	return p.publishSeason(ctx, domainevent.MatchesFetched, season)
}

// RepublishFailedEvent sends a parked event back to its stream, addressed to the
// handler it failed in, with the payload and metadata it had. It goes out as a
// new message, so failing again parks it again.
func (p Publisher) RepublishFailedEvent(ctx context.Context, event job.FailedEvent) error {
	metadata := make(map[string]string, len(event.Metadata)+1)
	maps.Copy(metadata, event.Metadata)

	if event.Handler != "" {
		metadata[MetadataHandler] = event.Handler
	}

	return p.publish(ctx, domainevent.Type(event.EventType), json.RawMessage(event.Payload), metadata)
}

func (p Publisher) publishSeason(ctx context.Context, t domainevent.Type, season football.Season) error {
	return p.publish(ctx, t, domainevent.Season{
		Type:    t,
		Payload: season,
	}, map[string]string{MetadataSeasonID: strconv.FormatUint(uint64(season.SeasonID), 10)})
}

// publish marshals the envelope and publishes it on the topic named after its
// event type — the Type value is the wire/topic name. The run ctx carries, if
// any, travels in the message metadata so the consumers can report on it, and
// so does the trace context, so the consumer's span continues this trace.
func (p Publisher) publish(ctx context.Context, t domainevent.Type, envelope any, metadata map[string]string) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "publish "+string(t),
		trace.WithSpanKind(trace.SpanKindProducer),
		trace.WithAttributes(
			attribute.String("messaging.system", messagingSystem),
			attribute.String("messaging.destination.name", string(t)),
		),
	)
	defer span.End()

	payload, err := json.Marshal(envelope)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())

		return err
	}

	msg := message.NewMessage(watermill.NewUUID(), payload)

	for key, value := range metadata {
		msg.Metadata.Set(key, value)
	}

	if runID := domainevent.RunIDFrom(ctx); runID != 0 {
		msg.Metadata.Set(MetadataRunID, strconv.FormatUint(uint64(runID), 10))
	}

	otel.GetTextMapPropagator().Inject(ctx, propagation.MapCarrier(msg.Metadata))
	msg.SetContext(ctx)

	if err := p.p.Publish(string(t), msg); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())

		return err
	}

	return nil
}
