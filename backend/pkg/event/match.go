package event

import "fifa-dataset/pkg/football"

// MatchSaved is the Type of the event published once a match has been saved.
const (
	MatchSaved Type = "MATCH_SAVED"
)

type (
	// Type is not FIFA-mirrored, so it's a plain string with no String()
	// method — the value is already the wire/topic name.
	Type string

	// Match is the envelope published once a match has been saved. The payload is the
	// full football.Match.
	Match struct {
		Type    Type           `json:"type"`
		Payload football.Match `json:"payload"`
	}
)
