package usecase

import (
	"context"

	"fifa-dataset/pkg/football"
)

type (
	// FeatureFlagLister is what ListFeatureFlags reads.
	FeatureFlagLister interface {
		ListFeatureFlags(ctx context.Context) ([]football.FeatureFlag, error)
	}

	// FeatureFlagSetter is what SetFeatureFlag writes.
	FeatureFlagSetter interface {
		SetFeatureFlag(ctx context.Context, name string, enabled bool) (football.FeatureFlag, error)
	}

	// ListFeatureFlags lists every feature flag with its state.
	ListFeatureFlags struct {
		r FeatureFlagLister
	}

	// SetFeatureFlag turns a feature flag on or off.
	SetFeatureFlag struct {
		r FeatureFlagSetter
	}
)

// NewListFeatureFlags wires a ListFeatureFlags from its repository.
func NewListFeatureFlags(r FeatureFlagLister) *ListFeatureFlags {
	return &ListFeatureFlags{r: r}
}

// NewSetFeatureFlag wires a SetFeatureFlag from its repository.
func NewSetFeatureFlag(r FeatureFlagSetter) *SetFeatureFlag {
	return &SetFeatureFlag{r: r}
}

// Execute lists the feature flags by name.
func (uc ListFeatureFlags) Execute(ctx context.Context) ([]football.FeatureFlag, error) {
	return uc.r.ListFeatureFlags(ctx)
}

// Execute turns the named flag on or off and returns it. A flag that does not
// exist returns an error wrapping football.ErrRecordNotFound.
func (uc SetFeatureFlag) Execute(ctx context.Context, name string, enabled bool) (football.FeatureFlag, error) {
	return uc.r.SetFeatureFlag(ctx, name, enabled)
}
