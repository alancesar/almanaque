package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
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

func (gr GroupResponse) ToDomain() football.Group {
	return football.Group{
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

func (gr GroupsResponse) ToDomain() []football.Group {
	groups := make([]football.Group, len(gr))
	for i, g := range gr {
		groups[i] = g.ToDomain()
	}

	return groups
}
