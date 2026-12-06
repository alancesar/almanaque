package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	MatchTimelineResponse struct {
		IdCompetition string                       `json:"IdCompetition"`
		IdSeason      string                       `json:"IdSeason"`
		IdStage       string                       `json:"IdStage"`
		IdGroup       *string                      `json:"IdGroup"`
		IdMatch       string                       `json:"IdMatch"`
		Event         []MatchTimelineEventResponse `json:"Event"`
	}

	MatchTimelineEventResponse struct {
		EventId           string          `json:"EventId"`
		IdTeam            *string         `json:"IdTeam"`
		IdPlayer          *string         `json:"IdPlayer"`
		IdSubTeam         *string         `json:"IdSubTeam"`
		IdSubPlayer       *string         `json:"IdSubPlayer"`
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

func (tr MatchTimelineResponse) ToDomain() football.MatchTimeline {
	events := make([]football.MatchEvent, len(tr.Event))
	for i, e := range tr.Event {
		events[i] = e.ToDomain(uint(i))
	}

	return football.MatchTimeline{
		MatchKey: football.MatchKey{
			MatchID:       stringToUint(tr.IdMatch),
			CompetitionID: stringToUint(tr.IdCompetition),
			SeasonID:      stringToUint(tr.IdSeason),
			StageID:       stringToUint(tr.IdStage),
			GroupID:       stringPtrToUintPtr(tr.IdGroup),
		},
		Events: events,
	}
}

func (er MatchTimelineEventResponse) ToDomain(order uint) football.MatchEvent {
	e := football.MatchEvent{
		EventID:   stringToUint(er.EventId),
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

	if teamID := stringPtrToUintPtr(er.IdTeam); teamID != nil {
		e.Team = &football.Team{TeamID: *teamID}
	}

	if playerID := stringPtrToUintPtr(er.IdPlayer); playerID != nil {
		e.Player = &football.Player{PlayerID: *playerID}
	}

	if secondaryTeamID := stringPtrToUintPtr(er.IdSubTeam); secondaryTeamID != nil {
		e.SecondaryTeam = &football.Team{TeamID: *secondaryTeamID}
	}

	if secondaryPlayerID := stringPtrToUintPtr(er.IdSubPlayer); secondaryPlayerID != nil {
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
