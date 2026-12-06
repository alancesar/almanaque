package fifa

import "fifa-dataset/pkg/football"

// FIFA timeline event types (docs/swagger_v1.json, LiveMatchTimelineEvent.Type)
// that MatchTimelineResponse.ToDomain reads. Every other type — passes,
// throw-ins, cards, substitutions — is left out.
const (
	eventTypeGoal                 uint = 0
	eventTypeAssist               uint = 1
	eventTypeGoalFromFreeKick     uint = 39
	eventTypeGoalFromIndirectKick uint = 40
	eventTypeGoalOverhead         uint = 43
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
	// IDPlayer/IDSubPlayer change meaning with Type: on a penalty they are
	// the taker and the goalkeeper, on an assist the assister and (in 2022
	// only) the scorer.
	MatchTimelineEventResponse struct {
		EventID          string  `json:"EventId"`
		IDTeam           *string `json:"IdTeam"`
		IDPlayer         *string `json:"IdPlayer"`
		IDSubPlayer      *string `json:"IdSubPlayer"`
		MatchMinute      string  `json:"MatchMinute"`
		Period           uint    `json:"Period"`
		Type             uint    `json:"Type"`
		HomePenaltyGoals uint    `json:"HomePenaltyGoals"`
		AwayPenaltyGoals uint    `json:"AwayPenaltyGoals"`
	}
)

// ToDomain keeps only the penalties and assists. Penalties keep the array's
// order, which FIFA sorts by timestamp, so it is the kick order.
//
// An assist is paired with the next goal its team scores in the array. The
// assist event cannot name the scorer on its own: in 2022 its IDSubPlayer is
// the scorer, in 2026 it is null and the goal's IDSubPlayer is the assister
// instead, with a shot event between the two. Own goals and penalties never
// carry an assist.
func (tr MatchTimelineResponse) ToDomain() football.MatchTimeline {
	timeline := football.MatchTimeline{
		MatchKey: football.MatchKey{
			MatchID:       stringToUint(tr.IDMatch),
			CompetitionID: stringToUint(tr.IDCompetition),
			SeasonID:      stringToUint(tr.IDSeason),
			StageID:       stringToUint(tr.IDStage),
			GroupID:       stringPtrToUintPtr(tr.IDGroup),
		},
		Penalties: make([]football.MatchPenalty, 0),
		Assists:   make([]football.MatchAssist, 0),
	}

	for i, e := range tr.Event {
		if outcome := e.penaltyOutcome(); outcome != football.PenaltyOutcomeUnknown {
			timeline.Penalties = append(timeline.Penalties, e.toPenalty(uint(len(timeline.Penalties)), outcome))
			continue
		}

		if e.Type != eventTypeAssist || e.IDPlayer == nil {
			continue
		}

		for _, goal := range tr.Event[i+1:] {
			if goal.isAssistableGoal() && sameID(goal.IDTeam, e.IDTeam) {
				timeline.Assists = append(timeline.Assists, football.MatchAssist{
					EventID:        stringToUint(goal.EventID),
					TeamID:         stringPtrToUint(goal.IDTeam),
					ScorerID:       stringPtrToUint(goal.IDPlayer),
					AssistPlayerID: stringToUint(*e.IDPlayer),
					Minute:         goal.MatchMinute,
					Period:         football.MatchPeriod(goal.Period),
				})

				break
			}
		}
	}

	return timeline
}

func (er MatchTimelineEventResponse) isAssistableGoal() bool {
	switch er.Type {
	case eventTypeGoal, eventTypeGoalFromFreeKick, eventTypeGoalFromIndirectKick, eventTypeGoalOverhead:
		return true
	default:
		return false
	}
}

func (er MatchTimelineEventResponse) penaltyOutcome() football.PenaltyOutcome {
	switch outcome := football.PenaltyOutcome(er.Type); outcome {
	case football.PenaltyOutcomeScored,
		football.PenaltyOutcomeHitBar,
		football.PenaltyOutcomeHitPost,
		football.PenaltyOutcomeSaved,
		football.PenaltyOutcomeOffTarget:
		return outcome
	default:
		return football.PenaltyOutcomeUnknown
	}
}

func (er MatchTimelineEventResponse) toPenalty(order uint, outcome football.PenaltyOutcome) football.MatchPenalty {
	return football.MatchPenalty{
		EventID:      stringToUint(er.EventID),
		Order:        order,
		TeamID:       stringPtrToUint(er.IDTeam),
		PlayerID:     stringPtrToUint(er.IDPlayer),
		GoalkeeperID: stringPtrToUintPtr(er.IDSubPlayer),
		Outcome:      outcome,
		Minute:       er.MatchMinute,
		Period:       football.MatchPeriod(er.Period),
		ShootoutScore: football.Score{
			Home: er.HomePenaltyGoals,
			Away: er.AwayPenaltyGoals,
		},
	}
}

// sameID reports whether two optional FIFA IDs are both present and equal.
func sameID(a, b *string) bool {
	return a != nil && b != nil && *a == *b
}
