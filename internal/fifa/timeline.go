package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// MatchTimelineResponse is FIFA's match timeline payload.
	MatchTimelineResponse struct {
		IDCompetition string                       `json:"IdCompetition"`
		IDSeason      string                       `json:"IdSeason"`
		IDStage       string                       `json:"IdStage"`
		IDGroup       *string                      `json:"IdGroup"`
		IDMatch       string                       `json:"IdMatch"`
		Event         []MatchTimelineEventResponse `json:"Event"`
	}

	// MatchTimelineEventResponse is FIFA's match timeline event payload.
	MatchTimelineEventResponse struct {
		EventID           string          `json:"EventId"`
		IDTeam            *string         `json:"IdTeam"`
		IDPlayer          *string         `json:"IdPlayer"`
		IDSubTeam         *string         `json:"IdSubTeam"`
		IDSubPlayer       *string         `json:"IdSubPlayer"`
		Timestamp         time.Time       `json:"Timestamp"`
		MatchMinute       string          `json:"MatchMinute"`
		Period            uint            `json:"Period"`
		Type              uint            `json:"Type"`
		HomeGoals         uint            `json:"HomeGoals"`
		AwayGoals         uint            `json:"AwayGoals"`
		HomePenaltyGoals  uint            `json:"HomePenaltyGoals"`
		AwayPenaltyGoals  uint            `json:"AwayPenaltyGoals"`
		EventDescription  LocalizedString `json:"EventDescription"`
		PositionX         *float64        `json:"PositionX"`
		PositionY         *float64        `json:"PositionY"`
		GoalGatePositionY *float64        `json:"GoalGatePositionY"`
		GoalGatePositionZ *float64        `json:"GoalGatePositionZ"`
	}
)

// ToDomain maps the response to its domain entity.
func (tr MatchTimelineResponse) ToDomain() football.MatchTimeline {
	events := make([]football.MatchEvent, len(tr.Event))
	for i, e := range tr.Event {
		events[i] = e.ToDomain(uint(i))
	}

	return football.MatchTimeline{
		MatchKey: football.MatchKey{
			MatchID:       stringToUint(tr.IDMatch),
			CompetitionID: stringToUint(tr.IDCompetition),
			SeasonID:      stringToUint(tr.IDSeason),
			StageID:       stringToUint(tr.IDStage),
			GroupID:       stringPtrToUintPtr(tr.IDGroup),
		},
		Events: events,
	}
}

// ToDomain maps the response to its domain entity.
func (er MatchTimelineEventResponse) ToDomain(order uint) football.MatchEvent {
	e := football.MatchEvent{
		EventID:   stringToUint(er.EventID),
		Order:     order,
		Timestamp: er.Timestamp,
		Minute:    er.MatchMinute,
		Period:    football.MatchPeriod(er.Period),
		Type:      football.EventType(er.Type),
		Score: football.Score{
			Home: er.HomeGoals,
			Away: er.AwayGoals,
		},
		PenaltyScore: football.Score{
			Home: er.HomePenaltyGoals,
			Away: er.AwayPenaltyGoals,
		},
	}

	if teamID := stringPtrToUintPtr(er.IDTeam); teamID != nil {
		e.Team = &football.Team{TeamID: *teamID}
	}

	if playerID := stringPtrToUintPtr(er.IDPlayer); playerID != nil {
		e.Player = &football.Player{PlayerID: *playerID}
	}

	if secondaryTeamID := stringPtrToUintPtr(er.IDSubTeam); secondaryTeamID != nil {
		e.SecondaryTeam = &football.Team{TeamID: *secondaryTeamID}
	}

	if secondaryPlayerID := stringPtrToUintPtr(er.IDSubPlayer); secondaryPlayerID != nil {
		e.SecondaryPlayer = &football.Player{PlayerID: *secondaryPlayerID}
	}

	if description := er.EventDescription.Value(); description != "" {
		e.Description = &description
	}

	if er.PositionX != nil && er.PositionY != nil {
		e.Position = &football.PitchPosition{
			X: *er.PositionX,
			Y: *er.PositionY,
		}
	}

	if er.GoalGatePositionY != nil && er.GoalGatePositionZ != nil {
		e.GoalPosition = &football.GoalPosition{
			Y: *er.GoalGatePositionY,
			Z: *er.GoalGatePositionZ,
		}
	}

	return e
}
