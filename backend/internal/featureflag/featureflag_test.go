package featureflag

import (
	"context"
	"errors"
	"sync"
	"testing"

	"fifa-dataset/pkg/football"
)

type (
	fakeStore struct {
		mu    sync.Mutex
		flags []football.FeatureFlag
		err   error
	}
)

func (f *fakeStore) ListFeatureFlags(context.Context) ([]football.FeatureFlag, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.flags, f.err
}

func (f *fakeStore) SetFeatureFlag(_ context.Context, name string, enabled bool) (football.FeatureFlag, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.err != nil {
		return football.FeatureFlag{}, f.err
	}

	return football.FeatureFlag{Name: name, Enabled: enabled}, nil
}

func (f *fakeStore) fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.err = err
}

func TestFlags_Enabled(t *testing.T) {
	t.Parallel()

	t.Run("reads the stored flags", func(t *testing.T) {
		t.Parallel()

		flags := NewFlags(&fakeStore{flags: []football.FeatureFlag{{Name: "on", Enabled: true}, {Name: "off"}}})
		defer flags.Close()

		if !flags.Enabled("on") || flags.Enabled("off") {
			t.Error("want on enabled and off disabled")
		}
	})

	t.Run("a flag that does not exist is off", func(t *testing.T) {
		t.Parallel()

		flags := NewFlags(&fakeStore{})
		defer flags.Close()

		if flags.Enabled("missing") {
			t.Error("missing flag is on, want off")
		}
	})

	t.Run("fails closed when the first load fails", func(t *testing.T) {
		t.Parallel()

		flags := NewFlags(&fakeStore{flags: []football.FeatureFlag{{Name: "on", Enabled: true}}, err: errors.New("db down")})
		defer flags.Close()

		if flags.Enabled("on") {
			t.Error("flag is on before any successful load, want off")
		}
	})

	t.Run("keeps the last values when a refresh fails", func(t *testing.T) {
		t.Parallel()

		store := &fakeStore{flags: []football.FeatureFlag{{Name: "on", Enabled: true}}}
		flags := NewFlags(store)
		defer flags.Close()

		store.fail(errors.New("db down"))
		flags.refresh(t.Context())

		if !flags.Enabled("on") {
			t.Error("flag turned off after a failed refresh, want the last value")
		}
	})

	t.Run("picks up a change on refresh", func(t *testing.T) {
		t.Parallel()

		store := &fakeStore{flags: []football.FeatureFlag{{Name: "on", Enabled: true}}}
		flags := NewFlags(store)
		defer flags.Close()

		store.mu.Lock()
		store.flags = []football.FeatureFlag{{Name: "on"}}
		store.mu.Unlock()
		flags.refresh(t.Context())

		if flags.Enabled("on") {
			t.Error("flag still on after being turned off in the store")
		}
	})
}

func TestFlags_SetFeatureFlag(t *testing.T) {
	t.Parallel()

	t.Run("applies right away", func(t *testing.T) {
		t.Parallel()

		flags := NewFlags(&fakeStore{flags: []football.FeatureFlag{{Name: "f"}}})
		defer flags.Close()

		if _, err := flags.SetFeatureFlag(t.Context(), "f", true); err != nil {
			t.Fatal(err)
		}

		if !flags.Enabled("f") {
			t.Error("flag off after being set, want on")
		}
	})

	t.Run("a failed write leaves the flag alone", func(t *testing.T) {
		t.Parallel()

		store := &fakeStore{flags: []football.FeatureFlag{{Name: "f"}}}
		flags := NewFlags(store)
		defer flags.Close()

		store.fail(errors.New("db down"))

		if _, err := flags.SetFeatureFlag(t.Context(), "f", true); err == nil {
			t.Fatal("want an error")
		}

		if flags.Enabled("f") {
			t.Error("flag on after a failed write, want off")
		}
	})
}
