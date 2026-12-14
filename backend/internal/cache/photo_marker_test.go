package cache

import (
	"context"
	"errors"
	"testing"
	"time"
)

type (
	markerStore struct {
		values map[string][]byte
		ttls   map[string]time.Duration
		err    error
	}
)

func (s *markerStore) Get(_ context.Context, key string) ([]byte, bool, error) {
	if s.err != nil {
		return nil, false, s.err
	}

	value, ok := s.values[key]

	return value, ok, nil
}

func (s *markerStore) MGet(context.Context, []string) (map[string][]byte, error) {
	return nil, nil
}

func (s *markerStore) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	if s.err != nil {
		return s.err
	}

	s.values[key] = value
	s.ttls[key] = ttl

	return nil
}

func (s *markerStore) SetMany(context.Context, map[string][]byte, time.Duration) error {
	return nil
}

func TestPhotoMarker(t *testing.T) {
	t.Parallel()

	t.Run("remembers the GUID without an expiry", func(t *testing.T) {
		t.Parallel()

		store := &markerStore{values: map[string][]byte{}, ttls: map[string]time.Duration{}}
		marker := NewPhotoMarker(store)

		if _, ok := marker.DownloadedGUID(t.Context(), 7); ok {
			t.Fatal("a player never downloaded reads as downloaded")
		}

		marker.MarkDownloaded(t.Context(), 7, "ABC")

		if guid, ok := marker.DownloadedGUID(t.Context(), 7); !ok || guid != "ABC" {
			t.Fatalf("got %q, %v, want ABC, true", guid, ok)
		}

		if ttl := store.ttls["player_photo:7"]; ttl != 0 {
			t.Fatalf("ttl = %v, want none", ttl)
		}
	})

	t.Run("is fail-open", func(t *testing.T) {
		t.Parallel()

		marker := NewPhotoMarker(&markerStore{values: map[string][]byte{}, ttls: map[string]time.Duration{}, err: errors.New("redis down")})

		marker.MarkDownloaded(t.Context(), 7, "ABC")

		if _, ok := marker.DownloadedGUID(t.Context(), 7); ok {
			t.Fatal("a Redis error reads as downloaded")
		}
	})
}
