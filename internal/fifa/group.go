package fifa

import (
	"fifa-dataset/pkg/competition"
	"time"
)

type (
	GroupResponse struct {
		IdGroup       string          `json:"IdGroup"`
		IdSeason      string          `json:"IdSeason"`
		IdCompetition string          `json:"IdCompetition"`
		IdStage       string          `json:"IdStage"`
		Name          LocalizedString `json:"Name"`
		StartDate     time.Time       `json:"StartDate"`
		EndDate       time.Time       `json:"EndDate"`
		SequenceOrder uint            `json:"SequenceOrder"`
	}

	GroupsResponse []GroupResponse
)

func (gr GroupResponse) ToDomain() competition.Group {
	return competition.Group{
		GroupID:       stringToUint(gr.IdGroup),
		SeasonID:      stringToUint(gr.IdSeason),
		CompetitionID: stringToUint(gr.IdCompetition),
		StageID:       stringToUint(gr.IdStage),
		Name:          gr.Name.Value(),
		StartDate:     gr.StartDate,
		EndDate:       gr.EndDate,
		Order:         gr.SequenceOrder,
	}
}

func (gr GroupsResponse) ToDomain() []competition.Group {
	groups := make([]competition.Group, len(gr))
	for i, g := range gr {
		groups[i] = g.ToDomain()
	}

	return groups
}
