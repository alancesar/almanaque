// Package cache provides per-key Redis read-through and write-through
// decorators for repository lookups and FIFA API calls, scoped strictly to
// the ingestion pipeline (cmd/worker).
//
// Keys live under the "ingest:" prefix with a short TTL long enough to cover
// an ingestion run and its retries. Cache operations are fail-open: Redis
// errors degrade transparently to PostgreSQL or the FIFA API without stalling
// ingestion. The read API (cmd/api) intentionally does not use this package.
package cache
