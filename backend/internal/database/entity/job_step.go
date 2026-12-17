package entity

import "almanaque/pkg/job"

type (
	// JobStep is the database row of one step of an ingestion run, with the
	// name of its season.
	JobStep struct {
		RunID      uint   `db:"run_id"`
		SeasonID   uint   `db:"season_id"`
		SeasonName string `db:"season_name"`
		Step       string `db:"step"`
		Status     string `db:"status"`
		Error      string `db:"error"`
	}
)

// ToDomain maps the database row back to its domain entity.
func (j JobStep) ToDomain() job.IngestionStep {
	return job.IngestionStep{
		Step:   j.Step,
		Status: job.ParseStepStatus(j.Status),
		Error:  j.Error,
	}
}
