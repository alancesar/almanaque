package usecase

import (
	"context"
	"slices"
	"strings"

	"fifa-dataset/pkg/football"
)

type (
	// AvailableCompetitionClient fetches the catalog of FIFA competitions.
	AvailableCompetitionClient interface {
		GetCompetitions(ctx context.Context) ([]football.Competition, error)
	}

	// IngestionPublisher publishes commands requesting competition ingestion.
	IngestionPublisher interface {
		PublishIngestionRequested(ctx context.Context, competitionID uint) error
	}

	// ListAvailableCompetitions lists FIFA competitions available for
	// ingestion, annotated with their local storage status.
	ListAvailableCompetitions struct {
		c AvailableCompetitionClient
		r CompetitionLister
	}

	// RequestIngestion enqueues a competition backfill command for cmd/consumer.
	RequestIngestion struct {
		p IngestionPublisher
	}
)

// NewListAvailableCompetitions wires a ListAvailableCompetitions from its FIFA
// client and local repository.
func NewListAvailableCompetitions(c AvailableCompetitionClient, r CompetitionLister) *ListAvailableCompetitions {
	return &ListAvailableCompetitions{
		c: c,
		r: r,
	}
}

// NewRequestIngestion wires a RequestIngestion from its command publisher.
func NewRequestIngestion(p IngestionPublisher) *RequestIngestion {
	return &RequestIngestion{
		p: p,
	}
}

// Execute fetches FIFA's competition catalog, cross-references it against
// locally stored competitions, and returns the list sorted by name.
func (uc ListAvailableCompetitions) Execute(ctx context.Context) ([]football.AvailableCompetition, error) {
	catalog, err := uc.c.GetCompetitions(ctx)
	if err != nil {
		return nil, err
	}

	stored, err := uc.r.ListCompetitions(ctx)
	if err != nil {
		return nil, err
	}

	byID := make(map[uint]football.CompetitionSummary, len(stored))
	for _, s := range stored {
		byID[s.CompetitionID] = s
	}

	available := make([]football.AvailableCompetition, len(catalog))
	for i, c := range catalog {
		summary, ok := byID[c.CompetitionID]
		available[i] = football.AvailableCompetition{
			CompetitionID: c.CompetitionID,
			Name:          c.Name,
			Gender:        c.Gender,
			AgeType:       c.AgeType,
			Ingested:      ok,
			Seasons:       summary.Seasons,
		}
	}

	slices.SortFunc(available, func(a, b football.AvailableCompetition) int {
		if cmp := strings.Compare(a.Name, b.Name); cmp != 0 {
			return cmp
		}

		if a.CompetitionID < b.CompetitionID {
			return -1
		}
		if a.CompetitionID > b.CompetitionID {
			return 1
		}

		return 0
	})

	return available, nil
}

// Execute publishes an ingestion-requested command for competitionID.
func (uc RequestIngestion) Execute(ctx context.Context, competitionID uint) error {
	return uc.p.PublishIngestionRequested(ctx, competitionID)
}
