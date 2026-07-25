package metrics

import "github.com/prometheus/client_golang/prometheus"

// NewParkedEventsCounter counts events parked to failed_event after their
// handler exhausted its retries, labeled by the stream they arrived on. Parked
// messages are acked, so watermill's success/failure metrics can't see them —
// this counter is the only signal a queue is quietly shedding events.
func NewParkedEventsCounter() *prometheus.CounterVec {
	return prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: namespace,
		Subsystem: "consumer",
		Name:      "parked_events_total",
		Help:      "Events parked to failed_event after retries were exhausted (then acked).",
	}, []string{"stream"})
}
