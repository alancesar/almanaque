package fifa

import (
	"time"

	"fifa-dataset/pkg/football"
)

type (
	StageResponse struct {
		IdStage       string          `json:"IdStage"`
		Name          LocalizedString `json:"Name"`
		IdSeason      string          `json:"IdSeason"`
		IdCompetition string          `json:"IdCompetition"`
		StartDate     time.Time       `json:"StartDate"`
		EndDate       time.Time       `json:"EndDate"`
		Type          uint            `json:"Type"`
		SequenceOrder uint            `json:"SequenceOrder"`
	}

	StagesResponse []StageResponse
)

func (sr StageResponse) ToDomain() football.Stage {
	return football.Stage{
		StageID:       stringToUint(sr.IdStage),
		SeasonID:      stringToUint(sr.IdSeason),
		Name:          sr.Name.Value(),
		CompetitionID: stringToUint(sr.IdCompetition),
		StartDate:     sr.StartDate,
		EndDate:       sr.EndDate,
		Type:          football.StageType(sr.Type),
		Order:         sr.SequenceOrder,
	}
}

func (sr StagesResponse) ToDomain() []football.Stage {
	stages := make([]football.Stage, len(sr))
	for i, s := range sr {
		stages[i] = s.ToDomain()
	}

	return stages
}
