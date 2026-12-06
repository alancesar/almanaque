// Command producer starts a backfill: it fetches the competition's data from FIFA,
// stores it in Postgres and publishes the first events of the pipeline for the
// consumer to pick up.
package main
