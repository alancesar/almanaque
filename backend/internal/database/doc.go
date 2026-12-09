// Package database is the persistence layer: the Postgres repository, whose
// hand-written SQL methods convert between football entities and the
// schema-shaped rows in the entity subpackage.
//
// Methods on Postgres are split by dimensional role across dimension_*.go
// (reference and master data), bridge.go (many-to-many dimension bridges),
// fact_*.go (match events, lineups and season aggregates), and repository.go
// (core struct, transaction/batch helpers and the operational failed_event DLQ).
package database
