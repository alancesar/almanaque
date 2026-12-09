// Package cache provides Redis read-through and write-through decorators
// (CachedRepository and CachedClient) scoped strictly to the ingestion
// pipeline (cmd/producer and cmd/consumer).
//
// Keys live under the "ingest:" prefix with a short TTL long enough to cover
// an ingestion run and its retries. Cache operations are fail-open: Redis
// errors degrade transparently to PostgreSQL or the FIFA API without stalling
// ingestion. The read API (cmd/api) intentionally does not use this package.
package cache
