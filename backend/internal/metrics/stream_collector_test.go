package metrics

import (
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
)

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
