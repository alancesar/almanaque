package event

import (
	"context"
	"encoding/json"

	domainevent "almanaque/pkg/event"
	"almanaque/pkg/football"

	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	// CompetitionExecutor is a usecase driven by an ingestion-requested command
	// (such as RunIngestion).
	CompetitionExecutor interface {
		Execute(ctx context.Context, run domainevent.CompetitionIngestion) error
	}

	// IngestionRequestedHandler adapts a competition ingestion usecase to a
	// watermill handler.
	IngestionRequestedHandler struct {
		exec CompetitionExecutor
	}

	// SeasonStatsRecomputeExecutor is the usecase driven by a season stats
	// recompute command.
	SeasonStatsRecomputeExecutor interface {
		Execute(ctx context.Context, run domainevent.SeasonStatsRecomputeRun) error
	}

	// SeasonStatsRecomputeRequestedHandler adapts the season stats recompute
	// usecase to a watermill handler.
	SeasonStatsRecomputeRequestedHandler struct {
		exec SeasonStatsRecomputeExecutor
	}

	// StadiumPhotosDownloadExecutor is the usecase driven by a stadium photos
	// download command.
	StadiumPhotosDownloadExecutor interface {
		Execute(ctx context.Context, run domainevent.StadiumPhotosDownloadRun) error
	}

	// StadiumPhotosDownloadRequestedHandler adapts the stadium photos download
	// usecase to a watermill handler.
	StadiumPhotosDownloadRequestedHandler struct {
		exec StadiumPhotosDownloadExecutor
	}

	// BroadcastsRefreshExecutor is the usecase driven by a broadcasts refresh
	// command.
	BroadcastsRefreshExecutor interface {
		Execute(ctx context.Context, run domainevent.BroadcastsRefreshRun) error
	}

	// BroadcastsRefreshRequestedHandler adapts the broadcasts refresh usecase to
	// a watermill handler.
	BroadcastsRefreshRequestedHandler struct {
		exec BroadcastsRefreshExecutor
	}

	// TeamRankingsRefreshExecutor is the usecase driven by a team rankings
	// refresh command.
	TeamRankingsRefreshExecutor interface {
		Execute(ctx context.Context, run domainevent.TeamRankingsRefreshRun) error
	}

	// TeamRankingsRefreshRequestedHandler adapts the team rankings refresh
	// usecase to a watermill handler.
	TeamRankingsRefreshRequestedHandler struct {
		exec TeamRankingsRefreshExecutor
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

	// PlayerPhotosDownloadExecutor is the usecase driven by a player photos
	// download command.
	PlayerPhotosDownloadExecutor interface {
		Execute(ctx context.Context, run domainevent.PlayerPhotosDownloadRun) error
	}

	// PlayerPhotosDownloadRequestedHandler adapts the player photos download
	// usecase to a watermill handler.
	PlayerPhotosDownloadRequestedHandler struct {
		exec PlayerPhotosDownloadExecutor
	}

	// PlayerPhotoExecutor is the usecase driven by a player-photo-saved event.
	PlayerPhotoExecutor interface {
		Execute(ctx context.Context, photo football.PlayerPhoto) error
	}

	// PlayerPhotoHandler adapts the player photo download usecase to a watermill
	// handler.
	PlayerPhotoHandler struct {
		exec PlayerPhotoExecutor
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

// NewSeasonStatsRecomputeRequestedHandler returns a handler that runs exec for
// each season stats recompute command.
func NewSeasonStatsRecomputeRequestedHandler(exec SeasonStatsRecomputeExecutor) *SeasonStatsRecomputeRequestedHandler {
	return &SeasonStatsRecomputeRequestedHandler{
		exec: exec,
	}
}

// NewStadiumPhotosDownloadRequestedHandler returns a handler that runs exec for
// each stadium photos download command.
func NewStadiumPhotosDownloadRequestedHandler(exec StadiumPhotosDownloadExecutor) *StadiumPhotosDownloadRequestedHandler {
	return &StadiumPhotosDownloadRequestedHandler{
		exec: exec,
	}
}

// NewBroadcastsRefreshRequestedHandler returns a handler that runs exec for
// each broadcasts refresh command.
func NewBroadcastsRefreshRequestedHandler(exec BroadcastsRefreshExecutor) *BroadcastsRefreshRequestedHandler {
	return &BroadcastsRefreshRequestedHandler{
		exec: exec,
	}
}

// NewTeamRankingsRefreshRequestedHandler returns a handler that runs exec for
// each team rankings refresh command.
func NewTeamRankingsRefreshRequestedHandler(exec TeamRankingsRefreshExecutor) *TeamRankingsRefreshRequestedHandler {
	return &TeamRankingsRefreshRequestedHandler{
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

// NewPlayerPhotosDownloadRequestedHandler returns a handler that runs exec for
// each player photos download command.
func NewPlayerPhotosDownloadRequestedHandler(exec PlayerPhotosDownloadExecutor) *PlayerPhotosDownloadRequestedHandler {
	return &PlayerPhotosDownloadRequestedHandler{
		exec: exec,
	}
}

// NewPlayerPhotoHandler returns a handler that runs exec for each
// player-photo-saved event.
func NewPlayerPhotoHandler(exec PlayerPhotoExecutor) *PlayerPhotoHandler {
	return &PlayerPhotoHandler{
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
// run.
func (h IngestionRequestedHandler) Handle(msg *message.Message) error {
	var evt domainevent.Competition
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload)
}

// Handle decodes a season stats recompute command and runs the usecase for it.
func (h SeasonStatsRecomputeRequestedHandler) Handle(msg *message.Message) error {
	var evt domainevent.SeasonStatsRecompute
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload)
}

// Handle decodes a stadium photos download command and runs the usecase for it.
func (h StadiumPhotosDownloadRequestedHandler) Handle(msg *message.Message) error {
	var evt domainevent.StadiumPhotosDownload
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload)
}

// Handle decodes a broadcasts refresh command and runs the usecase for it.
func (h BroadcastsRefreshRequestedHandler) Handle(msg *message.Message) error {
	var evt domainevent.BroadcastsRefresh
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload)
}

// Handle decodes a team rankings refresh command and runs the usecase for it.
func (h TeamRankingsRefreshRequestedHandler) Handle(msg *message.Message) error {
	var evt domainevent.TeamRankingsRefresh
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload)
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

// Handle decodes a player photos download command and runs the usecase for it.
func (h PlayerPhotosDownloadRequestedHandler) Handle(msg *message.Message) error {
	var evt domainevent.PlayerPhotosDownload
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload)
}

// Handle decodes a player-photo-saved event and runs the usecase for its photo.
func (h PlayerPhotoHandler) Handle(msg *message.Message) error {
	var evt domainevent.PlayerPhoto
	if err := json.Unmarshal(msg.Payload, &evt); err != nil {
		return err
	}

	return h.exec.Execute(msg.Context(), evt.Payload)
}
