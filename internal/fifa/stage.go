package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	// StageResponse is FIFA's stage payload.
	StageResponse struct {
		IDStage       string          `json:"IdStage"`
		Name          LocalizedString `json:"Name"`
		IDSeason      string          `json:"IdSeason"`
		IDCompetition string          `json:"IdCompetition"`
		StartDate     time.Time       `json:"StartDate"`
		EndDate       time.Time       `json:"EndDate"`
		Type          uint            `json:"Type"`
		SequenceOrder uint            `json:"SequenceOrder"`
	}

	// StagesResponse is a list of StageResponse.
	StagesResponse []StageResponse
)

// ToDomain maps the response to its domain entity.
func (sr StageResponse) ToDomain() football.Stage {
	return football.Stage{
		StageID:       stringToUint(sr.IDStage),
		SeasonID:      stringToUint(sr.IDSeason),
		Name:          sr.Name.Value(),
		CompetitionID: stringToUint(sr.IDCompetition),
		StartDate:     sr.StartDate,
		EndDate:       sr.EndDate,
		Type:          football.StageType(sr.Type),
		Order:         sr.SequenceOrder,
	}
}

// ToDomain maps the response to its domain entity.
func (sr StagesResponse) ToDomain() []football.Stage {
	stages := make([]football.Stage, len(sr))
	for i, s := range sr {
		stages[i] = s.ToDomain()
	}

	return stages
}
