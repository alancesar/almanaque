package entity

import "fifa-dataset/pkg/football"

type (
	// JobStepCount is the progress of one season in an ingestion run: how many
	// of its steps there are, finished and failed.
	JobStepCount struct {
		RunID       uint   `db:"run_id"`
		SeasonID    uint   `db:"season_id"`
		SeasonName  string `db:"season_name"`
		StepsTotal  uint   `db:"steps_total"`
		StepsDone   uint   `db:"steps_done"`
		StepsFailed uint   `db:"steps_failed"`
	}
)

// ToDomain maps the database row back to its domain entity.
func (c JobStepCount) ToDomain() football.SeasonIngestion {
	return football.SeasonIngestion{
		SeasonID:    c.SeasonID,
		SeasonName:  c.SeasonName,
		StepsTotal:  c.StepsTotal,
		StepsDone:   c.StepsDone,
		StepsFailed: c.StepsFailed,
	}
}
