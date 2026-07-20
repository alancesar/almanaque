package football

import "time"

const (
	// MatchPeriod values. Numbering and names follow FIFA's swagger spec exactly
	// (docs/swagger_v1.json, LiveMatchTimelineEvent.Period).
	UnknownPeriod      MatchPeriod = 0
	Scheduled          MatchPeriod = 1
	PreMatch           MatchPeriod = 2
	FirstHalf          MatchPeriod = 3
	HalfTime           MatchPeriod = 4
	SecondHalf         MatchPeriod = 5
	ExtraTime          MatchPeriod = 6
	ExtraFirstHalf     MatchPeriod = 7
	ExtraHalfTime      MatchPeriod = 8
	ExtraSecondHalf    MatchPeriod = 9
	FullTime           MatchPeriod = 10
	PenaltyShootout    MatchPeriod = 11
	PostMatch          MatchPeriod = 12
	Abandoned          MatchPeriod = 13
	ThirdHalf          MatchPeriod = 14
	BreakSecondHalf    MatchPeriod = 15
	PrePenaltyShootout MatchPeriod = 16
	PreExtraTime       MatchPeriod = 17

	// EventType values. Numbering and names follow FIFA's swagger spec exactly
	// (docs/swagger_v1.json, LiveMatchTimelineEvent.Type).
	Goal                      EventType = 0
	Assist                    EventType = 1
	YellowCard                EventType = 2
	RedCard                   EventType = 3
	Red2Yellow                EventType = 4
	Substitution              EventType = 5
	Penalty                   EventType = 6
	StartTime                 EventType = 7
	EndTime                   EventType = 8
	PauseTime                 EventType = 9
	ResumeTime                EventType = 10
	Suspension                EventType = 11
	Shot                      EventType = 12
	BigChance                 EventType = 13
	FreeKick                  EventType = 14
	Offside                   EventType = 15
	Corner                    EventType = 16
	Save                      EventType = 17
	Foul                      EventType = 18
	TossCoin                  EventType = 19
	Dribbling                 EventType = 20
	Skill                     EventType = 21
	Tackle                    EventType = 22
	DroppedBall               EventType = 23
	ThrowIn                   EventType = 24
	Clearance                 EventType = 25
	EndMatch                  EventType = 26
	AerialDuel                EventType = 27
	BallOut                   EventType = 28
	Punch                     EventType = 29
	Claim                     EventType = 30
	TimeOut                   EventType = 31
	HitBar                    EventType = 32
	HitPost                   EventType = 33
	OwnGoal                   EventType = 34
	PenaltyShootOut           EventType = 35
	SecondPenalty             EventType = 36
	HandBall                  EventType = 37
	Simulation                EventType = 38
	GoalFromFreeKick          EventType = 39
	GoalFromIndirectKick      EventType = 40
	GoalFromPenalty           EventType = 41
	GoalFromSecondPenalty     EventType = 42
	GoalOverhead              EventType = 43
	HitBarFromFreeKick        EventType = 44
	HitBarFromIndirectKick    EventType = 45
	HitBarFromPenalty         EventType = 46
	HitBarFromSecondPenalty   EventType = 47
	HitBarOverhead            EventType = 48
	HitPostFromFreeKick       EventType = 49
	HitPostFromIndirectKick   EventType = 50
	HitPostFromPenalty        EventType = 51
	HitPostFromSecondPenalty  EventType = 52
	HitPostOverhead           EventType = 53
	ShotFromIndirectKick      EventType = 54
	ShotFromPenalty           EventType = 55
	ShotOverhead              EventType = 56
	SaveByGoalKeeper          EventType = 57
	SaveFromFreeKick          EventType = 58
	SaveFromIndirectKick      EventType = 59
	SaveFromPenalty           EventType = 60
	SaveFromSecondPenalty     EventType = 61
	SaveOverhead              EventType = 62
	BallOutFromFreeKick       EventType = 63
	BallOutFromIndirectKick   EventType = 64
	BallOutFromPenalty        EventType = 65
	BallOutFromSecondPenalty  EventType = 66
	BallOutOverhead           EventType = 67
	EndTimeWithExtra          EventType = 68
	EndTimeWithPSO            EventType = 69
	StartMatch                EventType = 70
	VarNotification           EventType = 71
	FoulCausingPenalty        EventType = 72
	RefereeSubstitution       EventType = 75
	VideoSupport              EventType = 76
	Delay                     EventType = 77
	Resume                    EventType = 78
	TossCoinBall              EventType = 79
	TossCoinSide              EventType = 80
	TossCoinFirst             EventType = 81
	TossCoinSecond            EventType = 82
	DelayByCooling            EventType = 83
	DelayByFuelling           EventType = 84
	DelayByWeather            EventType = 85
	DelayByMedical            EventType = 86
	DelayBySupport            EventType = 87
	Card                      EventType = 1073
	PlayerOn                  EventType = 1074
	PlayerOff                 EventType = 1075
	Miss                      EventType = 1076
	AttemptSaved              EventType = 1077
	PlayerChangedJerseyNumber EventType = 1078
	TempGoal                  EventType = 1079
	TempAttempt               EventType = 1080
	Postponed                 EventType = 1081
	RescindedCard             EventType = 1082
	TempSave                  EventType = 1083
	ResumedAfterAbandon       EventType = 1084
	InjuryTimeAnnouncement    EventType = 1085
	DelayedStart              EventType = 1086
	EarlyEnd                  EventType = 1087
	DeletedAfterReview        EventType = 1088
	CoachSetup                EventType = 1089
	UnknownEventType          EventType = 9999
)

type (
	// MatchPeriod is the phase of play an event happened in. FIFA's 0 is
	// UnknownPeriod, so a zero value is honestly unknown rather than a real
	// period. A match that goes the distance walks FirstHalf through
	// PenaltyShootout; a regular-time one never emits the extra-time values.
	MatchPeriod uint

	// EventType is what a timeline event records. FIFA's 0 is Goal — a real,
	// meaningful zero, so an absent Type reads as a goal.
	//
	// The list is long and heavily specialized: a goal can arrive as Goal,
	// GoalFromFreeKick, GoalFromPenalty, GoalOverhead and more, so match on
	// the specific values you care about rather than assuming Goal covers
	// every one. The block from 1073 up sits apart from the rest and overlaps
	// it in meaning (Card vs. YellowCard/RedCard, PlayerOn/PlayerOff vs.
	// Substitution).
	EventType uint

	// PitchPosition is a shot/goal's location on the pitch, normalized -1..1 on
	// both axes. Only present on shot-related events (Goal, Shot, GoalFromPenalty, ...).
	PitchPosition struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}

	// GoalPosition is where a shot crossed (or would have crossed) the goal plane.
	// FIFA never sends a depth (X) component for this, only Y/Z.
	GoalPosition struct {
		Y float64 `json:"y"`
		Z float64 `json:"z"`
	}

	// MatchEvent is one entry in a match's timeline. FIFA reuses the same fields
	// across very different event types, so Team/Player are the event's primary
	// actor and SecondaryTeam/SecondaryPlayer carry a second, type-dependent
	// actor: the assisted scorer on an Assist, the incoming player on a
	// Substitution, the beaten goalkeeper's team on a Goal, and so on.
	MatchEvent struct {
		EventID uint `json:"event_id"`
		// Order is the event's 0-based position in FIFA's reported sequence —
		// the only reliable total order. Timestamp ties don't guarantee one
		// (two events can share an instant) and EventID doesn't sort
		// chronologically, so callers building a timeline should sort by
		// Order rather than either of those.
		Order uint `json:"order"`
		// Team is the event's primary-actor team, nil when FIFA reports none
		// for this event Type (StartTime, EndTime, EndMatch, TossCoin,
		// VarNotification). A fresh fetch from fifa.Client.GetMatchTimeline
		// only ever populates Team.TeamID, same id-only-until-fetched
		// convention as MatchTeam; a MatchEvent read back via
		// Gorm.GetMatchTimelineByMatchID may instead carry the fully hydrated
		// Team, if that team has already been saved via SaveTeam. There's no
		// way to tell the two situations apart from this field alone — an
		// ID-only Team here means either "not fetched yet" (fresh FIFA
		// data) or "no matching row in the DB" (a persisted read for a team
		// that hasn't been saved). Check Team.Name or another populated-only-
		// on-save field if the distinction matters to the caller.
		Team *Team `json:"team,omitempty"`
		// Player is the event's primary-actor player, nil under the same
		// conditions as Team, and populated the same way (ID-only from a
		// fresh FIFA fetch, potentially hydrated after a DB read).
		Player *Player `json:"player,omitempty"`
		// SecondaryTeam is the second, type-dependent team described above,
		// populated the same way as Team.
		SecondaryTeam *Team `json:"secondary_team,omitempty"`
		// SecondaryPlayer is the second, type-dependent player described
		// above, populated the same way as Team.
		SecondaryPlayer *Player        `json:"secondary_player,omitempty"`
		Timestamp       time.Time      `json:"timestamp"`
		Minute          string         `json:"minute"`
		Period          MatchPeriod    `json:"period"`
		Type            EventType      `json:"type"`
		Score           Score          `json:"score"`
		PenaltyScore    Score          `json:"penalty_score"`
		Description     *string        `json:"description,omitempty"`
		Position        *PitchPosition `json:"position,omitempty"`
		GoalPosition    *GoalPosition  `json:"goal_position,omitempty"`
	}

	// MatchTimeline is a match's timeline: everything that happened in it, in
	// the order FIFA reports it. It complements Match, which carries the
	// fixture and the final result but none of the events behind it.
	MatchTimeline struct {
		MatchKey
		// Events is empty for a match that has not kicked off. Coverage
		// thins out for historical matches — see
		// docs/match-details-open-questions.md item 4.
		Events []MatchEvent `json:"events"`
	}
)

func (p MatchPeriod) String() string {
	switch p {
	case Scheduled:
		return "Scheduled"
	case PreMatch:
		return "PreMatch"
	case FirstHalf:
		return "FirstHalf"
	case HalfTime:
		return "HalfTime"
	case SecondHalf:
		return "SecondHalf"
	case ExtraTime:
		return "ExtraTime"
	case ExtraFirstHalf:
		return "ExtraFirstHalf"
	case ExtraHalfTime:
		return "ExtraHalfTime"
	case ExtraSecondHalf:
		return "ExtraSecondHalf"
	case FullTime:
		return "FullTime"
	case PenaltyShootout:
		return "PenaltyShootout"
	case PostMatch:
		return "PostMatch"
	case Abandoned:
		return "Abandoned"
	case ThirdHalf:
		return "ThirdHalf"
	case BreakSecondHalf:
		return "BreakSecondHalf"
	case PrePenaltyShootout:
		return "PrePenaltyShootout"
	case PreExtraTime:
		return "PreExtraTime"
	default:
		return "Unknown"
	}
}

func ParseMatchPeriod(s string) MatchPeriod {
	switch s {
	case "Scheduled":
		return Scheduled
	case "PreMatch":
		return PreMatch
	case "FirstHalf":
		return FirstHalf
	case "HalfTime":
		return HalfTime
	case "SecondHalf":
		return SecondHalf
	case "ExtraTime":
		return ExtraTime
	case "ExtraFirstHalf":
		return ExtraFirstHalf
	case "ExtraHalfTime":
		return ExtraHalfTime
	case "ExtraSecondHalf":
		return ExtraSecondHalf
	case "FullTime":
		return FullTime
	case "PenaltyShootout":
		return PenaltyShootout
	case "PostMatch":
		return PostMatch
	case "Abandoned":
		return Abandoned
	case "ThirdHalf":
		return ThirdHalf
	case "BreakSecondHalf":
		return BreakSecondHalf
	case "PrePenaltyShootout":
		return PrePenaltyShootout
	case "PreExtraTime":
		return PreExtraTime
	default:
		return UnknownPeriod
	}
}

func (t EventType) String() string {
	switch t {
	case Goal:
		return "Goal"
	case Assist:
		return "Assist"
	case YellowCard:
		return "YellowCard"
	case RedCard:
		return "RedCard"
	case Red2Yellow:
		return "Red2Yellow"
	case Substitution:
		return "Substitution"
	case Penalty:
		return "Penalty"
	case StartTime:
		return "StartTime"
	case EndTime:
		return "EndTime"
	case PauseTime:
		return "PauseTime"
	case ResumeTime:
		return "ResumeTime"
	case Suspension:
		return "Suspension"
	case Shot:
		return "Shot"
	case BigChance:
		return "BigChance"
	case FreeKick:
		return "FreeKick"
	case Offside:
		return "Offside"
	case Corner:
		return "Corner"
	case Save:
		return "Save"
	case Foul:
		return "Foul"
	case TossCoin:
		return "TossCoin"
	case Dribbling:
		return "Dribbling"
	case Skill:
		return "Skill"
	case Tackle:
		return "Tackle"
	case DroppedBall:
		return "DroppedBall"
	case ThrowIn:
		return "ThrowIn"
	case Clearance:
		return "Clearance"
	case EndMatch:
		return "EndMatch"
	case AerialDuel:
		return "AerialDuel"
	case BallOut:
		return "BallOut"
	case Punch:
		return "Punch"
	case Claim:
		return "Claim"
	case TimeOut:
		return "TimeOut"
	case HitBar:
		return "HitBar"
	case HitPost:
		return "HitPost"
	case OwnGoal:
		return "OwnGoal"
	case PenaltyShootOut:
		return "PenaltyShootOut"
	case SecondPenalty:
		return "SecondPenalty"
	case HandBall:
		return "HandBall"
	case Simulation:
		return "Simulation"
	case GoalFromFreeKick:
		return "GoalFromFreeKick"
	case GoalFromIndirectKick:
		return "GoalFromIndirectKick"
	case GoalFromPenalty:
		return "GoalFromPenalty"
	case GoalFromSecondPenalty:
		return "GoalFromSecondPenalty"
	case GoalOverhead:
		return "GoalOverhead"
	case HitBarFromFreeKick:
		return "HitBarFromFreeKick"
	case HitBarFromIndirectKick:
		return "HitBarFromIndirectKick"
	case HitBarFromPenalty:
		return "HitBarFromPenalty"
	case HitBarFromSecondPenalty:
		return "HitBarFromSecondPenalty"
	case HitBarOverhead:
		return "HitBarOverhead"
	case HitPostFromFreeKick:
		return "HitPostFromFreeKick"
	case HitPostFromIndirectKick:
		return "HitPostFromIndirectKick"
	case HitPostFromPenalty:
		return "HitPostFromPenalty"
	case HitPostFromSecondPenalty:
		return "HitPostFromSecondPenalty"
	case HitPostOverhead:
		return "HitPostOverhead"
	case ShotFromIndirectKick:
		return "ShotFromIndirectKick"
	case ShotFromPenalty:
		return "ShotFromPenalty"
	case ShotOverhead:
		return "ShotOverhead"
	case SaveByGoalKeeper:
		return "SaveByGoalKeeper"
	case SaveFromFreeKick:
		return "SaveFromFreeKick"
	case SaveFromIndirectKick:
		return "SaveFromIndirectKick"
	case SaveFromPenalty:
		return "SaveFromPenalty"
	case SaveFromSecondPenalty:
		return "SaveFromSecondPenalty"
	case SaveOverhead:
		return "SaveOverhead"
	case BallOutFromFreeKick:
		return "BallOutFromFreeKick"
	case BallOutFromIndirectKick:
		return "BallOutFromIndirectKick"
	case BallOutFromPenalty:
		return "BallOutFromPenalty"
	case BallOutFromSecondPenalty:
		return "BallOutFromSecondPenalty"
	case BallOutOverhead:
		return "BallOutOverhead"
	case EndTimeWithExtra:
		return "EndTimeWithExtra"
	case EndTimeWithPSO:
		return "EndTimeWithPSO"
	case StartMatch:
		return "StartMatch"
	case VarNotification:
		return "VarNotification"
	case FoulCausingPenalty:
		return "FoulCausingPenalty"
	case RefereeSubstitution:
		return "RefereeSubstitution"
	case VideoSupport:
		return "VideoSupport"
	case Delay:
		return "Delay"
	case Resume:
		return "Resume"
	case TossCoinBall:
		return "TossCoinBall"
	case TossCoinSide:
		return "TossCoinSide"
	case TossCoinFirst:
		return "TossCoinFirst"
	case TossCoinSecond:
		return "TossCoinSecond"
	case DelayByCooling:
		return "DelayByCooling"
	case DelayByFuelling:
		return "DelayByFuelling"
	case DelayByWeather:
		return "DelayByWeather"
	case DelayByMedical:
		return "DelayByMedical"
	case DelayBySupport:
		return "DelayBySupport"
	case Card:
		return "Card"
	case PlayerOn:
		return "PlayerOn"
	case PlayerOff:
		return "PlayerOff"
	case Miss:
		return "Miss"
	case AttemptSaved:
		return "AttemptSaved"
	case PlayerChangedJerseyNumber:
		return "PlayerChangedJerseyNumber"
	case TempGoal:
		return "TempGoal"
	case TempAttempt:
		return "TempAttempt"
	case Postponed:
		return "Postponed"
	case RescindedCard:
		return "RescindedCard"
	case TempSave:
		return "TempSave"
	case ResumedAfterAbandon:
		return "ResumedAfterAbandon"
	case InjuryTimeAnnouncement:
		return "InjuryTimeAnnouncement"
	case DelayedStart:
		return "DelayedStart"
	case EarlyEnd:
		return "EarlyEnd"
	case DeletedAfterReview:
		return "DeletedAfterReview"
	case CoachSetup:
		return "CoachSetup"
	default:
		return "Unknown"
	}
}

func ParseEventType(s string) EventType {
	switch s {
	case "Goal":
		return Goal
	case "Assist":
		return Assist
	case "YellowCard":
		return YellowCard
	case "RedCard":
		return RedCard
	case "Red2Yellow":
		return Red2Yellow
	case "Substitution":
		return Substitution
	case "Penalty":
		return Penalty
	case "StartTime":
		return StartTime
	case "EndTime":
		return EndTime
	case "PauseTime":
		return PauseTime
	case "ResumeTime":
		return ResumeTime
	case "Suspension":
		return Suspension
	case "Shot":
		return Shot
	case "BigChance":
		return BigChance
	case "FreeKick":
		return FreeKick
	case "Offside":
		return Offside
	case "Corner":
		return Corner
	case "Save":
		return Save
	case "Foul":
		return Foul
	case "TossCoin":
		return TossCoin
	case "Dribbling":
		return Dribbling
	case "Skill":
		return Skill
	case "Tackle":
		return Tackle
	case "DroppedBall":
		return DroppedBall
	case "ThrowIn":
		return ThrowIn
	case "Clearance":
		return Clearance
	case "EndMatch":
		return EndMatch
	case "AerialDuel":
		return AerialDuel
	case "BallOut":
		return BallOut
	case "Punch":
		return Punch
	case "Claim":
		return Claim
	case "TimeOut":
		return TimeOut
	case "HitBar":
		return HitBar
	case "HitPost":
		return HitPost
	case "OwnGoal":
		return OwnGoal
	case "PenaltyShootOut":
		return PenaltyShootOut
	case "SecondPenalty":
		return SecondPenalty
	case "HandBall":
		return HandBall
	case "Simulation":
		return Simulation
	case "GoalFromFreeKick":
		return GoalFromFreeKick
	case "GoalFromIndirectKick":
		return GoalFromIndirectKick
	case "GoalFromPenalty":
		return GoalFromPenalty
	case "GoalFromSecondPenalty":
		return GoalFromSecondPenalty
	case "GoalOverhead":
		return GoalOverhead
	case "HitBarFromFreeKick":
		return HitBarFromFreeKick
	case "HitBarFromIndirectKick":
		return HitBarFromIndirectKick
	case "HitBarFromPenalty":
		return HitBarFromPenalty
	case "HitBarFromSecondPenalty":
		return HitBarFromSecondPenalty
	case "HitBarOverhead":
		return HitBarOverhead
	case "HitPostFromFreeKick":
		return HitPostFromFreeKick
	case "HitPostFromIndirectKick":
		return HitPostFromIndirectKick
	case "HitPostFromPenalty":
		return HitPostFromPenalty
	case "HitPostFromSecondPenalty":
		return HitPostFromSecondPenalty
	case "HitPostOverhead":
		return HitPostOverhead
	case "ShotFromIndirectKick":
		return ShotFromIndirectKick
	case "ShotFromPenalty":
		return ShotFromPenalty
	case "ShotOverhead":
		return ShotOverhead
	case "SaveByGoalKeeper":
		return SaveByGoalKeeper
	case "SaveFromFreeKick":
		return SaveFromFreeKick
	case "SaveFromIndirectKick":
		return SaveFromIndirectKick
	case "SaveFromPenalty":
		return SaveFromPenalty
	case "SaveFromSecondPenalty":
		return SaveFromSecondPenalty
	case "SaveOverhead":
		return SaveOverhead
	case "BallOutFromFreeKick":
		return BallOutFromFreeKick
	case "BallOutFromIndirectKick":
		return BallOutFromIndirectKick
	case "BallOutFromPenalty":
		return BallOutFromPenalty
	case "BallOutFromSecondPenalty":
		return BallOutFromSecondPenalty
	case "BallOutOverhead":
		return BallOutOverhead
	case "EndTimeWithExtra":
		return EndTimeWithExtra
	case "EndTimeWithPSO":
		return EndTimeWithPSO
	case "StartMatch":
		return StartMatch
	case "VarNotification":
		return VarNotification
	case "FoulCausingPenalty":
		return FoulCausingPenalty
	case "RefereeSubstitution":
		return RefereeSubstitution
	case "VideoSupport":
		return VideoSupport
	case "Delay":
		return Delay
	case "Resume":
		return Resume
	case "TossCoinBall":
		return TossCoinBall
	case "TossCoinSide":
		return TossCoinSide
	case "TossCoinFirst":
		return TossCoinFirst
	case "TossCoinSecond":
		return TossCoinSecond
	case "DelayByCooling":
		return DelayByCooling
	case "DelayByFuelling":
		return DelayByFuelling
	case "DelayByWeather":
		return DelayByWeather
	case "DelayByMedical":
		return DelayByMedical
	case "DelayBySupport":
		return DelayBySupport
	case "Card":
		return Card
	case "PlayerOn":
		return PlayerOn
	case "PlayerOff":
		return PlayerOff
	case "Miss":
		return Miss
	case "AttemptSaved":
		return AttemptSaved
	case "PlayerChangedJerseyNumber":
		return PlayerChangedJerseyNumber
	case "TempGoal":
		return TempGoal
	case "TempAttempt":
		return TempAttempt
	case "Postponed":
		return Postponed
	case "RescindedCard":
		return RescindedCard
	case "TempSave":
		return TempSave
	case "ResumedAfterAbandon":
		return ResumedAfterAbandon
	case "InjuryTimeAnnouncement":
		return InjuryTimeAnnouncement
	case "DelayedStart":
		return DelayedStart
	case "EarlyEnd":
		return EarlyEnd
	case "DeletedAfterReview":
		return DeletedAfterReview
	case "CoachSetup":
		return CoachSetup
	default:
		return UnknownEventType
	}
}
