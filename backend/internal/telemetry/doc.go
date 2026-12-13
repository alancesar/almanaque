// Package telemetry exports logs and metrics over OTLP/HTTP, authenticated
// with basic auth, to the OpenTelemetry Collector of the observability stack.
// It is opt-in: without an endpoint and credentials nothing is exported and
// the commands only log to stdout.
package telemetry
