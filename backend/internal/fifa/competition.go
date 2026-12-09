package fifa

import (
	"strconv"

	"fifa-dataset/pkg/football"
)

type (
	// CompetitionResponse is FIFA's competition payload.
	CompetitionResponse struct {
		IDCompetition string          `json:"IdCompetition"`
		Name          LocalizedString `json:"Name"`
		Gender        int             `json:"Gender"`
		AgeType       uint            `json:"AgeType"`
	}

	// CompetitionsResponse is a slice of FIFA competition payloads.
	CompetitionsResponse []CompetitionResponse
)

// ToDomain maps the response to its domain entity.
func (cr CompetitionResponse) ToDomain() football.Competition {
	return football.Competition{
		CompetitionID: stringToUint(cr.IDCompetition),
		Name:          cr.Name.Value(),
		Gender:        football.Gender(cr.Gender),
		AgeType:       football.AgeType(cr.AgeType),
	}
}

// ToDomain maps every competition with a numeric FIFA ID to its domain entity,
// skipping non-numeric IDs (such as "OFT_A" or StatsPerform hashes) that the
// uint-keyed schema cannot represent.
func (cr CompetitionsResponse) ToDomain() []football.Competition {
	competitions := make([]football.Competition, 0, len(cr))
	for _, c := range cr {
		id, err := strconv.ParseUint(c.IDCompetition, 10, strconv.IntSize)
		if err != nil || id == 0 {
			continue
		}

		competitions = append(competitions, c.ToDomain())
	}

	return competitions
}
