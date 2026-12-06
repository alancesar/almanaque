package football

// PenaltyOutcome values. Numbering follows the FIFA timeline event type each
// outcome comes from (docs/swagger_v1.json, LiveMatchTimelineEvent.Type), so
// there is no 0 value: a zero PenaltyOutcome is simply unknown.
const (
	PenaltyOutcomeUnknown   PenaltyOutcome = 0
	PenaltyOutcomeScored    PenaltyOutcome = 41
	PenaltyOutcomeHitBar    PenaltyOutcome = 46
	PenaltyOutcomeHitPost   PenaltyOutcome = 51
	PenaltyOutcomeSaved     PenaltyOutcome = 60
	PenaltyOutcomeOffTarget PenaltyOutcome = 65
)

type (
	// PenaltyOutcome is how a penalty kick ended: scored, saved, or missed
	// by hitting the bar, the post, or nothing at all.
	PenaltyOutcome uint

	// MatchTimeline is the slice of FIFA's event-by-event timeline that match
	// details leave out: every penalty kick, scored or missed, in play and in
	// the shootout, plus who really assisted each goal.
	MatchTimeline struct {
		MatchKey
		Penalties []MatchPenalty `json:"penalties"`
		Assists   []MatchAssist  `json:"assists"`
	}

	// MatchPenalty is one penalty kick, in play or in a shootout.
	MatchPenalty struct {
		EventID uint `json:"event_id"`
		// Order is the kick's 0-based position among the match's penalties,
		// in the order they were taken. Minutes repeat during a shootout, so
		// this is the only reliable kick order.
		Order    uint `json:"order"`
		TeamID   uint `json:"team_id"`
		PlayerID uint `json:"player_id"`
		// GoalkeeperID is nil when FIFA did not record who faced the kick,
		// as on matches from before the 2000s.
		GoalkeeperID *uint          `json:"goalkeeper_id"`
		Outcome      PenaltyOutcome `json:"outcome"`
		Minute       string         `json:"minute"`
		Period       MatchPeriod    `json:"period"`
		// ShootoutScore is the shootout score right after this kick. It stays
		// 0-0 for kicks taken in play.
		ShootoutScore Score `json:"shootout_score"`
	}

	// MatchAssist is the pass that set up a goal. Its EventID, ScorerID,
	// Minute and Period are the goal's, which is how it lines up with the
	// goal in MatchDetails.
	MatchAssist struct {
		EventID        uint        `json:"event_id"`
		TeamID         uint        `json:"team_id"`
		ScorerID       uint        `json:"scorer_id"`
		AssistPlayerID uint        `json:"assist_player_id"`
		Minute         string      `json:"minute"`
		Period         MatchPeriod `json:"period"`
	}
)

func (o PenaltyOutcome) String() string {
	switch o {
	case PenaltyOutcomeScored:
		return "Scored"
	case PenaltyOutcomeHitBar:
		return "HitBar"
	case PenaltyOutcomeHitPost:
		return "HitPost"
	case PenaltyOutcomeSaved:
		return "Saved"
	case PenaltyOutcomeOffTarget:
		return "OffTarget"
	default:
		return "Unknown"
	}
}

// ParsePenaltyOutcome is the inverse of PenaltyOutcome.String: it maps a name back to the
// PenaltyOutcome, returning PenaltyOutcomeUnknown for a name it does not recognise.
func ParsePenaltyOutcome(s string) PenaltyOutcome {
	switch s {
	case "Scored":
		return PenaltyOutcomeScored
	case "HitBar":
		return PenaltyOutcomeHitBar
	case "HitPost":
		return PenaltyOutcomeHitPost
	case "Saved":
		return PenaltyOutcomeSaved
	case "OffTarget":
		return PenaltyOutcomeOffTarget
	default:
		return PenaltyOutcomeUnknown
	}
}
