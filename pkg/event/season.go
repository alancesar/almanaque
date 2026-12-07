package event

import "fifa-dataset/pkg/football"

// Type values for the season-chain events: SeasonSaved starts the chain and the
// // *Fetched values mark each stage of it as it completes.
const (
	SeasonSaved     Type = "SEASON_SAVED"
	StagesFetched   Type = "STAGES_FETCHED"
	GroupsFetched   Type = "GROUPS_FETCHED"
	StadiumsFetched Type = "STADIUMS_FETCHED"
	SquadsFetched   Type = "SQUADS_FETCHED"
	MatchesFetched  Type = "MATCHES_FETCHED"
)

type (
	// Season is the envelope every season-chain event shares. The payload is
	// always the full Season — downstream stages need both SeasonID and
	// CompetitionID — and Type says which stage of the chain emitted it.
	Season struct {
		Type    Type            `json:"type"`
		Payload football.Season `json:"payload"`
	}
)
