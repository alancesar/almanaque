package fifa

import "fifa-dataset/pkg/competition"

type (
	CompetitionResponse struct {
		IdCompetition string          `json:"IdCompetition"`
		Name          LocalizedString `json:"Name"`
		Gender        int             `json:"Gender"`
	}
)

func (cr CompetitionResponse) ToDomain() competition.Competition {
	return competition.Competition{
		CompetitionID: stringToUint(cr.IdCompetition),
		Name:          cr.Name.Value(),
		Gender:        competition.Gender(cr.Gender),
	}
}
