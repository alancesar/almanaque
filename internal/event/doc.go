// Package event adapts Watermill and Redis Streams to the domain event
// envelopes of pkg/event: publishing them, handling them, and parking events
// whose handler keeps failing.
package event
