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
	StreamCollector struct {
		client *redis.Client
		stream string
		group  string

		lengthDesc  *prometheus.Desc
		pendingDesc *prometheus.Desc
		lagDesc     *prometheus.Desc
	}
)

func NewStreamCollector(client *redis.Client, stream, group string) *StreamCollector {
	return &StreamCollector{
		client: client,
		stream: stream,
		group:  group,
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

func (c StreamCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.lengthDesc
	ch <- c.pendingDesc
	ch <- c.lagDesc
}

func (c StreamCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), collectTimeout)
	defer cancel()

	if length, err := c.client.XLen(ctx, c.stream).Result(); err == nil {
		ch <- prometheus.MustNewConstMetric(c.lengthDesc, prometheus.CounterValue, float64(length), c.stream)
	}

	if pending, err := c.client.XPending(ctx, c.stream, c.group).Result(); err == nil {
		ch <- prometheus.MustNewConstMetric(c.pendingDesc, prometheus.GaugeValue, float64(pending.Count), c.stream, c.group)
	}

	if groups, err := c.client.XInfoGroups(ctx, c.stream).Result(); err == nil {
		for _, g := range groups {
			if g.Name == c.group {
				ch <- prometheus.MustNewConstMetric(c.lagDesc, prometheus.GaugeValue, float64(g.Lag), c.stream, c.group)
			}
		}
	}
}
