package metrics

import "github.com/prometheus/client_golang/prometheus"

type (
	// PlayerPhotoDownloads counts what the player photo consumer did with each
	// event.
	PlayerPhotoDownloads struct {
		counter *prometheus.CounterVec
	}
)

// NewPlayerPhotoDownloads returns the counter of player photo results:
// downloaded, skipped (already stored with the same GUID) and failed (each
// failed attempt, including the ones the retry then recovers).
func NewPlayerPhotoDownloads() *PlayerPhotoDownloads {
	return &PlayerPhotoDownloads{
		counter: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: "player_photo",
			Name:      "downloads_total",
			Help:      "Player photo events handled, by result: downloaded, skipped or failed.",
		}, []string{"result"}),
	}
}

// Collector returns the collector to register.
func (d PlayerPhotoDownloads) Collector() prometheus.Collector {
	return d.counter
}

// Observe counts one result.
func (d PlayerPhotoDownloads) Observe(result string) {
	d.counter.WithLabelValues(result).Inc()
}
