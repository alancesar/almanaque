package usecase

import (
	"context"
	"errors"
	"time"

	"fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"
)

type (
	// TeamRankingStatusReader is what GetTeamRankingsStatus reads.
	TeamRankingStatusReader interface {
		ListGenderRankings(ctx context.Context) ([]football.GenderRanking, error)
		GetLastTeamRankingsRun(ctx context.Context) (football.JobRun, error)
	}

	// TeamRankingRunRecorder is what RequestTeamRankingsRefresh needs to record
	// the queued run.
	TeamRankingRunRecorder interface {
		CreateTeamRankingsRun(ctx context.Context) (football.JobRun, error)
		FinishTeamRankingsRun(ctx context.Context, runID uint, result football.TeamRankingsResult, failure string) error
	}

	// TeamRankingsRefreshPublisher publishes commands requesting a refresh of
	// the world rankings.
	TeamRankingsRefreshPublisher interface {
		PublishTeamRankingsRefreshRequested(ctx context.Context, runID uint) error
	}

	// TeamRankingClient fetches FIFA's world rankings.
	TeamRankingClient interface {
		GetApprovedRankings(ctx context.Context, gender football.Gender) ([]football.TeamRanking, error)
		GetRankingPublication(ctx context.Context, gender football.Gender) (time.Time, error)
	}

	// TeamRankingRunStore is what RunTeamRankingsRefresh needs to store the
	// rankings and report on a run.
	TeamRankingRunStore interface {
		StartJobRun(ctx context.Context, runID uint) (football.JobStatus, error)
		SaveTeamRankings(ctx context.Context, rankings []football.TeamRanking) error
		FinishTeamRankingsRun(ctx context.Context, runID uint, result football.TeamRankingsResult, failure string) error
	}

	// GetTeamRankingsStatus reads the stored rankings and the last refresh run.
	GetTeamRankingsStatus struct {
		r TeamRankingStatusReader
	}

	// RequestTeamRankingsRefresh queues a refresh of the world rankings for the
	// worker.
	RequestTeamRankingsRefresh struct {
		r TeamRankingRunRecorder
		p TeamRankingsRefreshPublisher
	}

	// RunTeamRankingsRefresh is the worker side: it fetches the latest approved
	// ranking of each gender, stores it and records the outcome on the run.
	RunTeamRankingsRefresh struct {
		c TeamRankingClient
		r TeamRankingRunStore
	}
)

// NewGetTeamRankingsStatus wires a GetTeamRankingsStatus from its repository.
func NewGetTeamRankingsStatus(r TeamRankingStatusReader) *GetTeamRankingsStatus {
	return &GetTeamRankingsStatus{r: r}
}

// NewRequestTeamRankingsRefresh wires a RequestTeamRankingsRefresh from its
// repository and command publisher.
func NewRequestTeamRankingsRefresh(r TeamRankingRunRecorder, p TeamRankingsRefreshPublisher) *RequestTeamRankingsRefresh {
	return &RequestTeamRankingsRefresh{r: r, p: p}
}

// NewRunTeamRankingsRefresh wires a RunTeamRankingsRefresh from its FIFA client
// and repository.
func NewRunTeamRankingsRefresh(c TeamRankingClient, r TeamRankingRunStore) *RunTeamRankingsRefresh {
	return &RunTeamRankingsRefresh{c: c, r: r}
}

// Execute returns the latest stored publication of each gender and the last
// refresh run, which is nil when none was ever requested.
func (uc GetTeamRankingsStatus) Execute(ctx context.Context) (football.TeamRankingsStatus, error) {
	genders, err := uc.r.ListGenderRankings(ctx)
	if err != nil {
		return football.TeamRankingsStatus{}, err
	}

	status := football.TeamRankingsStatus{Genders: genders}

	run, err := uc.r.GetLastTeamRankingsRun(ctx)

	switch {
	case err == nil:
		status.LastRun = &run
	case !errors.Is(err, football.ErrRecordNotFound):
		return football.TeamRankingsStatus{}, err
	}

	return status, nil
}

// Execute records a queued run and publishes the command for the worker. While
// another refresh is queued or running the result is an error wrapping
// football.ErrConflict. When the command cannot be published the run is marked
// as failed.
func (uc RequestTeamRankingsRefresh) Execute(ctx context.Context) (football.JobRun, error) {
	run, err := uc.r.CreateTeamRankingsRun(ctx)
	if err != nil {
		return football.JobRun{}, err
	}

	if err := uc.p.PublishTeamRankingsRefreshRequested(ctx, run.RunID); err != nil {
		// The detached context lets the run be closed even when ctx is the reason
		// the publish failed; otherwise the unique index would block every run.
		finishErr := uc.r.FinishTeamRankingsRun(context.WithoutCancel(ctx), run.RunID, football.TeamRankingsResult{}, "publish command: "+err.Error())

		return football.JobRun{}, errors.Join(err, finishErr)
	}

	return run, nil
}

// Execute fetches and stores the latest approved ranking of each gender and
// records the outcome. A run already succeeded (a redelivered command) is left
// alone. A gender FIFA has no visible publication for is skipped. A failure is
// recorded and returned so the worker retries it on the same run.
func (uc RunTeamRankingsRefresh) Execute(ctx context.Context, run event.TeamRankingsRefreshRun) error {
	previous, err := uc.r.StartJobRun(ctx, run.RunID)
	if err != nil {
		return err
	}

	if previous == football.JobSucceeded {
		return nil
	}

	result, err := uc.refresh(ctx)
	if err != nil {
		finishErr := uc.r.FinishTeamRankingsRun(context.WithoutCancel(ctx), run.RunID, football.TeamRankingsResult{}, err.Error())

		return errors.Join(err, finishErr)
	}

	return uc.r.FinishTeamRankingsRun(ctx, run.RunID, result, "")
}

func (uc RunTeamRankingsRefresh) refresh(ctx context.Context) (football.TeamRankingsResult, error) {
	var result football.TeamRankingsResult

	for _, gender := range []football.Gender{football.Male, football.Female} {
		published, err := uc.c.GetRankingPublication(ctx, gender)
		if errors.Is(err, football.ErrRecordNotFound) {
			continue
		}

		if err != nil {
			return result, err
		}

		rankings, err := uc.c.GetApprovedRankings(ctx, gender)
		if err != nil {
			return result, err
		}

		for i := range rankings {
			rankings[i].PublishedAt = published
		}

		if err := uc.r.SaveTeamRankings(ctx, rankings); err != nil {
			return result, err
		}

		if gender == football.Male {
			result.Male = uint(len(rankings))
		} else {
			result.Female = uint(len(rankings))
		}
	}

	return result, nil
}
