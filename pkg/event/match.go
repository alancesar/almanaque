package event

import "fifa-dataset/pkg/football"

const (
	MatchSaved Type = "MATCH_SAVED"
)

type (
	// Type is not FIFA-mirrored, so it's a plain string with no String()
	// method — the value is already the wire/topic name.
	Type string

	Match struct {
		Type    Type           `json:"type"`
		Payload football.Match `json:"payload"`
	}
)
