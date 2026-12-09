package entity

import "time"

type (
	// Timestamps holds the created_at and updated_at audit columns shared by
	// dimension and match tables.
	Timestamps struct {
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
)
