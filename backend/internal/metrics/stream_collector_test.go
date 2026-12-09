package metrics

import (
	"context"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
)

type (
	fakeStreamReader struct {
		lengths map[string]int64
		pending map[string]int64
		groups  map[string][]redis.XInfoGroup
	}
)

func (f fakeStreamReader) XLen(_ context.Context, stream string) *redis.IntCmd {
	return redis.NewIntResult(f.lengths[stream], nil)
}

func (f fakeStreamReader) XPending(_ context.Context, stream, group string) *redis.XPendingCmd {
	return redis.NewXPendingResult(&redis.XPending{Count: f.pending[stream+"/"+group]}, nil)
}

func (f fakeStreamReader) XInfoGroups(_ context.Context, stream string) *redis.XInfoGroupsCmd {
	cmd := &redis.XInfoGroupsCmd{}
	cmd.SetVal(f.groups[stream])

	return cmd
}

func TestStreamCollector_Describe(t *testing.T) {
	t.Parallel()

	collector := NewStreamCollector(&redis.Client{}, StreamGroup{Stream: "MATCH_SAVED", Group: "fifa-dataset-match-details"})

	ch := make(chan *prometheus.Desc, 3)
	collector.Describe(ch)
	close(ch)

	var descs []string
	for d := range ch {
		descs = append(descs, d.String())
	}

	if len(descs) != 3 {
		t.Fatalf("got %d descriptors, want 3", len(descs))
	}

	wantNamesAndLabels := []struct {
		name   string
		labels []string
	}{
		{"fifa_dataset_stream_length", []string{"stream"}},
		{"fifa_dataset_stream_pending", []string{"stream", "group"}},
		{"fifa_dataset_stream_lag", []string{"stream", "group"}},
	}

	for i, want := range wantNamesAndLabels {
		if !strings.Contains(descs[i], want.name) {
			t.Errorf("descriptor %d = %q, want to contain fqName %q", i, descs[i], want.name)
		}
		for _, label := range want.labels {
			if !strings.Contains(descs[i], label) {
				t.Errorf("descriptor %d = %q, want to contain label %q", i, descs[i], label)
			}
		}
	}
}

func TestStreamCollector_Collect_SharedStreamsEmitLengthOnce(t *testing.T) {
	t.Parallel()

	collector := NewStreamCollector(nil,
		StreamGroup{Stream: "MATCH_SAVED", Group: "fifa-dataset-match-details"},
		StreamGroup{Stream: "MATCH_SAVED", Group: "fifa-dataset-match-timeline"},
	)
	collector.client = fakeStreamReader{
		lengths: map[string]int64{"MATCH_SAVED": 42},
		pending: map[string]int64{
			"MATCH_SAVED/fifa-dataset-match-details":  1,
			"MATCH_SAVED/fifa-dataset-match-timeline": 2,
		},
		groups: map[string][]redis.XInfoGroup{
			"MATCH_SAVED": {
				{Name: "fifa-dataset-match-details", Lag: 3},
				{Name: "fifa-dataset-match-timeline", Lag: 4},
			},
		},
	}

	registry := prometheus.NewRegistry()
	registry.MustRegister(collector)

	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}

	counts := make(map[string]int, len(families))
	for _, mf := range families {
		counts[mf.GetName()] = len(mf.GetMetric())
	}

	if counts["fifa_dataset_stream_length"] != 1 {
		t.Errorf("stream_length metrics = %d, want 1", counts["fifa_dataset_stream_length"])
	}

	if counts["fifa_dataset_stream_pending"] != 2 {
		t.Errorf("stream_pending metrics = %d, want 2", counts["fifa_dataset_stream_pending"])
	}

	if counts["fifa_dataset_stream_lag"] != 2 {
		t.Errorf("stream_lag metrics = %d, want 2", counts["fifa_dataset_stream_lag"])
	}
}
