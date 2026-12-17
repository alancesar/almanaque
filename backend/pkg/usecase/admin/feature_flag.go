package admin

import (
	"context"

	"almanaque/pkg/featureflag"
)

type (
	// FeatureFlagLister is what ListFeatureFlags reads.
	FeatureFlagLister interface {
		ListFeatureFlags(ctx context.Context) ([]featureflag.FeatureFlag, error)
	}

	// FeatureFlagSetter is what SetFeatureFlag writes.
	FeatureFlagSetter interface {
		SetFeatureFlag(ctx context.Context, name string, enabled bool) (featureflag.FeatureFlag, error)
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
func (uc ListFeatureFlags) Execute(ctx context.Context) ([]featureflag.FeatureFlag, error) {
	return uc.r.ListFeatureFlags(ctx)
}

// Execute turns the named flag on or off and returns it. A flag that does not
// exist returns an error wrapping apperr.ErrRecordNotFound.
func (uc SetFeatureFlag) Execute(ctx context.Context, name string, enabled bool) (featureflag.FeatureFlag, error) {
	return uc.r.SetFeatureFlag(ctx, name, enabled)
}
