// Command producer listens for competition ingestion commands on Redis Streams,
// fetches the competition's reference data and seasons from FIFA, stores them
// in Postgres and publishes SEASON_SAVED events for cmd/consumer to pick up.
package main
