package cache

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type (
	// Store is the minimal key-value subset the repository and FIFA client
	// cache decorators need from Redis.
	Store interface {
		Get(ctx context.Context, key string) ([]byte, bool, error)
		MGet(ctx context.Context, keys []string) (map[string][]byte, error)
		Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
		SetMany(ctx context.Context, entries map[string][]byte, ttl time.Duration) error
	}

	// RedisStore adapts a go-redis client to Store.
	RedisStore struct {
		client *redis.Client
	}
)

// NewRedisStore returns a Store backed by client.
func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{client: client}
}

// Get returns the raw bytes stored at key, or (nil, false, nil) on a cache miss.
func (s RedisStore) Get(ctx context.Context, key string) ([]byte, bool, error) {
	b, err := s.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, err
	}

	return b, true, nil
}

// MGet returns a map of the subset of keys present in Redis.
func (s RedisStore) MGet(ctx context.Context, keys []string) (map[string][]byte, error) {
	found := make(map[string][]byte, len(keys))
	if len(keys) == 0 {
		return found, nil
	}

	vals, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	for i, val := range vals {
		if str, ok := val.(string); ok {
			found[keys[i]] = []byte(str)
		}
	}

	return found, nil
}

// Set stores value under key with the given TTL.
func (s RedisStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return s.client.Set(ctx, key, value, ttl).Err()
}

// SetMany stores all entries in a single Redis pipeline with the given TTL.
func (s RedisStore) SetMany(ctx context.Context, entries map[string][]byte, ttl time.Duration) error {
	if len(entries) == 0 {
		return nil
	}

	pipe := s.client.Pipeline()
	for k, v := range entries {
		pipe.Set(ctx, k, v, ttl)
	}

	_, err := pipe.Exec(ctx)

	return err
}

func uintKey(prefix string, id uint) string {
	return prefix + strconv.FormatUint(uint64(id), 10)
}

func getJSON[T any](ctx context.Context, store Store, key string) (T, bool) {
	var zero T

	raw, ok, err := store.Get(ctx, key)
	if err != nil || !ok {
		return zero, false
	}

	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		return zero, false
	}

	return value, true
}

func setJSON(ctx context.Context, store Store, key string, value any, ttl time.Duration) {
	raw, err := json.Marshal(value)
	if err != nil {
		return
	}

	_ = store.Set(ctx, key, raw, ttl)
}

func cachedFetch[T any](ctx context.Context, store Store, key string, ttl time.Duration, fetch func(context.Context) (T, error)) (T, error) {
	if cached, ok := getJSON[T](ctx, store, key); ok {
		return cached, nil
	}

	value, err := fetch(ctx)
	if err != nil {
		var zero T
		return zero, err
	}

	setJSON(ctx, store, key, value, ttl)

	return value, nil
}
