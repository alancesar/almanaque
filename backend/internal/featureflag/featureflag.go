// Package featureflag adapts the feature_flag table to the one question the
// usecases ask of it: is a flag on. It keeps the flags in memory and refreshes
// them on an interval, so a read never touches the database. It fails closed: a
// flag it never loaded (the database was unreachable since start, or the flag
// does not exist) is off. Once loaded, it keeps serving the last values it read
// if the database goes away.
package featureflag

import (
	"context"
	"sync"
	"time"

	pkgflag "almanaque/pkg/featureflag"
)

const (
	refreshInterval = 15 * time.Second
	refreshTimeout  = 5 * time.Second
)

type (
	// Store is where the flags are persisted.
	Store interface {
		ListFeatureFlags(ctx context.Context) ([]pkgflag.FeatureFlag, error)
		SetFeatureFlag(ctx context.Context, name string, enabled bool) (pkgflag.FeatureFlag, error)
	}

	// Flags reads feature flags from a Store, through an in-memory copy.
	Flags struct {
		store Store

		mu     sync.RWMutex
		values map[string]bool

		stop chan struct{}
		done chan struct{}
		once sync.Once
	}
)

// NewFlags loads the flags from store and keeps them fresh until Close. A failed
// first load is not an error: the flags stay off until a later refresh succeeds.
func NewFlags(store Store) *Flags {
	f := &Flags{
		store:  store,
		values: make(map[string]bool),
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
	}

	f.refresh(context.Background())

	go f.run()

	return f
}

// Enabled tells whether the named flag is on.
func (f *Flags) Enabled(name string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return f.values[name]
}

// SetFeatureFlag persists the flag and applies it to this process right away;
// other processes pick it up on their next refresh.
func (f *Flags) SetFeatureFlag(ctx context.Context, name string, enabled bool) (pkgflag.FeatureFlag, error) {
	flag, err := f.store.SetFeatureFlag(ctx, name, enabled)
	if err != nil {
		return pkgflag.FeatureFlag{}, err
	}

	f.mu.Lock()
	f.values[flag.Name] = flag.Enabled
	f.mu.Unlock()

	return flag, nil
}

// Close stops the refresh loop and waits for it to end.
func (f *Flags) Close() {
	f.once.Do(func() { close(f.stop) })

	<-f.done
}

func (f *Flags) run() {
	defer close(f.done)

	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-f.stop:
			return
		case <-ticker.C:
			f.refresh(context.Background())
		}
	}
}

// refresh replaces the in-memory flags with the stored ones. When the read
// fails the previous values stay.
func (f *Flags) refresh(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, refreshTimeout)
	defer cancel()

	flags, err := f.store.ListFeatureFlags(ctx)
	if err != nil {
		return
	}

	values := make(map[string]bool, len(flags))
	for _, flag := range flags {
		values[flag.Name] = flag.Enabled
	}

	f.mu.Lock()
	f.values = values
	f.mu.Unlock()
}
