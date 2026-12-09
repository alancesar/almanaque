package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// TopAssistReader reads a season's assists ranking.
	TopAssistReader interface {
		ListTopAssists(ctx context.Context, seasonID uint) ([]football.TopAssistEntry, error)
	}

	// ListTopAssists reads a season's assists ranking.
	ListTopAssists struct {
		r TopAssistReader
	}
)

// NewListTopAssists wires a ListTopAssists from its repository.
func NewListTopAssists(r TopAssistReader) *ListTopAssists {
	return &ListTopAssists{
		r: r,
	}
}

// Execute returns the assists table of a season.
func (uc ListTopAssists) Execute(ctx context.Context, seasonID uint) ([]football.TopAssistEntry, error) {
	return uc.r.ListTopAssists(ctx, seasonID)
}
