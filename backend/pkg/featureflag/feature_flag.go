package featureflag

import "time"

type (
	// FeatureFlag is a switch the admin turns on and off.
	FeatureFlag struct {
		Name      string    `json:"name"`
		Enabled   bool      `json:"enabled"`
		UpdatedAt time.Time `json:"updated_at"`
	}
)
