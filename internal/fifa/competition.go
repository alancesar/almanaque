package fifa

import "fifa-dataset/pkg/football"

type (
	CompetitionResponse struct {
		IDCompetition string          `json:"IdCompetition"`
		Name          LocalizedString `json:"Name"`
		Gender        int             `json:"Gender"`
	}
)

func (cr CompetitionResponse) ToDomain() football.Competition {
	return football.Competition{
		CompetitionID: stringToUint(cr.IDCompetition),
		Name:          cr.Name.Value(),
		Gender:        football.Gender(cr.Gender),
	}
}
