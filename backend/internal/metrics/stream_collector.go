package metrics

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
)

const (
	namespace     = "fifa_dataset"
	collectorName = "stream"

	collectTimeout = 2 * time.Second
)

type (
	// StreamGroup is one stream/consumer-group pair the collector observes.
	StreamGroup struct {
		Stream string
		Group  string
	}

	// StreamCollector observes every pipeline stream through a single
	// registered collector — the descriptors are shared across streams
	// (distinguished by label), so registering one collector per stream would
	// be a duplicate registration.
	StreamCollector struct {
		client  streamReader
		streams []StreamGroup

		lengthDesc  *prometheus.Desc
		pendingDesc *prometheus.Desc
		lagDesc     *prometheus.Desc
	}

	streamReader interface {
		XLen(ctx context.Context, stream string) *redis.IntCmd
		XPending(ctx context.Context, stream, group string) *redis.XPendingCmd
		XInfoGroups(ctx context.Context, stream string) *redis.XInfoGroupsCmd
	}
)

// NewStreamCollector returns a collector exporting length, pending and lag
// gauges for each stream and consumer group.
func NewStreamCollector(client *redis.Client, streams ...StreamGroup) *StreamCollector {
	return &StreamCollector{
		client:  client,
		streams: streams,
		lengthDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, collectorName, "length"),
			"Cumulative number of entries ever added to the Redis stream (XLEN). Not current backlog size.",
			[]string{"stream"}, nil,
		),
		pendingDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, collectorName, "pending"),
			"Messages delivered to the consumer group but not yet acked (XPENDING summary count).",
			[]string{"stream", "group"}, nil,
		),
		lagDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, collectorName, "lag"),
			"Messages in the stream not yet delivered to the consumer group (XINFO GROUPS lag). -1 if Redis cannot determine it (pre-7.0).",
			[]string{"stream", "group"}, nil,
		),
	}
}

// Describe sends the descriptors of the collected metrics.
func (c StreamCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.lengthDesc
	ch <- c.pendingDesc
	ch <- c.lagDesc
}

// Collect queries Redis and sends the current stream metrics; a failed query
// skips just that metric.
func (c StreamCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), collectTimeout)
	defer cancel()

	seenStreams := make(map[string]struct{}, len(c.streams))

	for _, sg := range c.streams {
		if _, seen := seenStreams[sg.Stream]; !seen {
			seenStreams[sg.Stream] = struct{}{}

			if length, err := c.client.XLen(ctx, sg.Stream).Result(); err == nil {
				ch <- prometheus.MustNewConstMetric(c.lengthDesc, prometheus.CounterValue, float64(length), sg.Stream)
			}
		}

		if pending, err := c.client.XPending(ctx, sg.Stream, sg.Group).Result(); err == nil {
			ch <- prometheus.MustNewConstMetric(c.pendingDesc, prometheus.GaugeValue, float64(pending.Count), sg.Stream, sg.Group)
		}

		if groups, err := c.client.XInfoGroups(ctx, sg.Stream).Result(); err == nil {
			for _, g := range groups {
				if g.Name == sg.Group {
					ch <- prometheus.MustNewConstMetric(c.lagDesc, prometheus.GaugeValue, float64(g.Lag), sg.Stream, sg.Group)
				}
			}
		}
	}
}
