// Command consumer runs the Watermill router that drains the Redis streams: one
// consumer group per stream, each handler fetching its slice of FIFA data into
// Postgres and publishing the next event in the chain. It also serves the
// Prometheus /metrics endpoint.
package main
