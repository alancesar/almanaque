package fifa

import "fifa-dataset/pkg/football"

type (
	// CompetitionResponse is FIFA's competition payload.
	CompetitionResponse struct {
		IDCompetition string          `json:"IdCompetition"`
		Name          LocalizedString `json:"Name"`
		Gender        int             `json:"Gender"`
	}
)

// ToDomain maps the response to its domain entity.
func (cr CompetitionResponse) ToDomain() football.Competition {
	return football.Competition{
		CompetitionID: stringToUint(cr.IDCompetition),
		Name:          cr.Name.Value(),
		Gender:        football.Gender(cr.Gender),
	}
}
