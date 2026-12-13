package event

import "context"

type (
	// runIDKey is the context key of the ingestion run a message belongs to.
	runIDKey struct{}
)

// WithRunID returns ctx carrying the ingestion run that events published from
// it belong to. A zero runID returns ctx unchanged.
func WithRunID(ctx context.Context, runID uint) context.Context {
	if runID == 0 {
		return ctx
	}

	return context.WithValue(ctx, runIDKey{}, runID)
}

// RunIDFrom returns the ingestion run ctx carries, or zero when it has none.
func RunIDFrom(ctx context.Context) uint {
	runID, _ := ctx.Value(runIDKey{}).(uint)

	return runID
}
