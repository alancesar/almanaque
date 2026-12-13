// Package featureflag adapts the Unleash client to the one question the
// usecases ask of it: is a flag on. It fails closed: a flag the client never
// resolved (server unreachable since start, flag missing) is off. Once synced,
// the client keeps serving the last values it received if the server goes away.
package featureflag

import (
	"net/http"
	"time"

	unleash "github.com/Unleash/unleash-go-sdk/v6"
)

const (
	appName         = "fifa-dataset-api"
	refreshInterval = 15 * time.Second
)

type (
	// Flags reads feature flags from an Unleash server.
	Flags struct {
		client *unleash.Client
	}
)

// NewFlags connects to the Unleash server at url, authenticating with token. It
// returns without waiting for the first sync; flags read before it completes
// are off.
func NewFlags(url, token string) (*Flags, error) {
	client, err := unleash.NewClient(
		unleash.WithAppName(appName),
		unleash.WithUrl(url),
		unleash.WithCustomHeaders(http.Header{"Authorization": {token}}),
		unleash.WithRefreshInterval(refreshInterval),
	)
	if err != nil {
		return nil, err
	}

	return &Flags{
		client: client,
	}, nil
}

// Enabled tells whether the named flag is on.
func (f Flags) Enabled(name string) bool {
	fallback := false

	return f.client.IsEnabled(name, unleash.FeatureOptions{Fallback: &fallback})
}

// Close stops syncing with the Unleash server.
func (f Flags) Close() error {
	return f.client.Close()
}
