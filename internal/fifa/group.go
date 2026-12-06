package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// GroupResponse is FIFA's group payload.
	GroupResponse struct {
		IDGroup       string          `json:"IdGroup"`
		IDSeason      string          `json:"IdSeason"`
		IDCompetition string          `json:"IdCompetition"`
		IDStage       string          `json:"IdStage"`
		Name          LocalizedString `json:"Name"`
		StartDate     time.Time       `json:"StartDate"`
		EndDate       time.Time       `json:"EndDate"`
		SequenceOrder uint            `json:"SequenceOrder"`
	}

	// GroupsResponse is a list of GroupResponse.
	GroupsResponse []GroupResponse
)

// ToDomain maps the response to its domain entity.
func (gr GroupResponse) ToDomain() football.Group {
	return football.Group{
		GroupID:       stringToUint(gr.IDGroup),
		SeasonID:      stringToUint(gr.IDSeason),
		CompetitionID: stringToUint(gr.IDCompetition),
		StageID:       stringToUint(gr.IDStage),
		Name:          gr.Name.Value(),
		StartDate:     gr.StartDate,
		EndDate:       gr.EndDate,
		Order:         gr.SequenceOrder,
	}
}

// ToDomain maps the response to its domain entity.
func (gr GroupsResponse) ToDomain() []football.Group {
	groups := make([]football.Group, len(gr))
	for i, g := range gr {
		groups[i] = g.ToDomain()
	}

	return groups
}
