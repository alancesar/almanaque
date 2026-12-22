package main

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type (
	countingRefresher struct {
		calls atomic.Int32
		err   error
	}
)

func (r *countingRefresher) Execute(context.Context) (int, error) {
	r.calls.Add(1)

	return 0, r.err
}

func TestParseSeasonRefreshInterval(t *testing.T) {
	t.Parallel()

	tests := []struct {
		value   string
		want    time.Duration
		wantErr bool
	}{
		{value: "", want: 0},
		{value: "0", want: 0},
		{value: "5m", want: 5 * time.Minute},
		{value: "1h", want: time.Hour},
		{value: "4m59s", wantErr: true},
		{value: "-10m", wantErr: true},
		{value: "10", wantErr: true},
		{value: "often", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			t.Parallel()

			got, err := parseSeasonRefreshInterval(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, want error %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("interval = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRefreshSeasons_RunsEveryIntervalEvenAfterAFailure(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		refresher := &countingRefresher{err: errors.New("database down")}
		done := make(chan struct{})

		go func() {
			defer close(done)

			refreshSeasons(ctx, 10*time.Minute, refresher, slog.New(slog.DiscardHandler))
		}()

		time.Sleep(9 * time.Minute)
		synctest.Wait()

		if refresher.calls.Load() != 0 {
			t.Errorf("calls before the first interval = %d, want 0", refresher.calls.Load())
		}

		time.Sleep(22 * time.Minute)
		synctest.Wait()

		if refresher.calls.Load() != 3 {
			t.Errorf("calls after 31 minutes = %d, want 3", refresher.calls.Load())
		}

		cancel()
		<-done
	})
}

func TestRefreshSeasons_OffWithoutAnInterval(t *testing.T) {
	t.Parallel()

	refresher := &countingRefresher{}
	refreshSeasons(t.Context(), 0, refresher, slog.New(slog.DiscardHandler))

	if refresher.calls.Load() != 0 {
		t.Errorf("calls = %d, want 0", refresher.calls.Load())
	}
}
