// Package ratelimit provides fixed-window counters backed by Redis (or
// memory in tests), used for request rate limiting and brute-force lockout.
package ratelimit

import (
	"context"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Store counts hits per key inside a window that starts at the first hit.
type Store interface {
	// Hit increments key and returns the new count and the time left in the window.
	Hit(ctx context.Context, key string, window time.Duration) (count int64, ttl time.Duration, err error)
	Count(ctx context.Context, key string) (count int64, ttl time.Duration, err error)
	Reset(ctx context.Context, key string) error
}

// --- Redis ---

type RedisStore struct {
	rdb    *redis.Client
	prefix string
}

func NewRedisStore(rdb *redis.Client) *RedisStore { return &RedisStore{rdb: rdb, prefix: "rl:"} }

// INCR and PEXPIRE NX in one atomic step, then return count and PTTL.
var hitScript = redis.NewScript(`
local c = redis.call('INCR', KEYS[1])
if c == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return {c, redis.call('PTTL', KEYS[1])}
`)

func (s *RedisStore) Hit(ctx context.Context, key string, window time.Duration) (int64, time.Duration, error) {
	res, err := hitScript.Run(ctx, s.rdb, []string{s.prefix + key}, window.Milliseconds()).Int64Slice()
	if err != nil {
		return 0, 0, err
	}
	return res[0], time.Duration(res[1]) * time.Millisecond, nil
}

func (s *RedisStore) Count(ctx context.Context, key string) (int64, time.Duration, error) {
	pipe := s.rdb.Pipeline()
	get := pipe.Get(ctx, s.prefix+key)
	ttl := pipe.PTTL(ctx, s.prefix+key)
	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return 0, 0, err
	}
	n, err := get.Int64()
	if err == redis.Nil {
		return 0, 0, nil
	}
	return n, ttl.Val(), err
}

func (s *RedisStore) Reset(ctx context.Context, key string) error {
	return s.rdb.Del(ctx, s.prefix+key).Err()
}

// --- Memory (tests, single instance) ---

type MemoryStore struct {
	mu  sync.Mutex
	m   map[string]memEntry
	now func() time.Time
}

type memEntry struct {
	count int64
	until time.Time
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{m: map[string]memEntry{}, now: time.Now} }

func (s *MemoryStore) Hit(_ context.Context, key string, window time.Duration) (int64, time.Duration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	e := s.m[key]
	if now.After(e.until) {
		e = memEntry{until: now.Add(window)}
	}
	e.count++
	s.m[key] = e
	return e.count, e.until.Sub(now), nil
}

func (s *MemoryStore) Count(_ context.Context, key string) (int64, time.Duration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	e, ok := s.m[key]
	if !ok || now.After(e.until) {
		return 0, 0, nil
	}
	return e.count, e.until.Sub(now), nil
}

func (s *MemoryStore) Reset(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, key)
	return nil
}

// Scaled multiplies every budget by m by counting m hits as one. It exists
// for end-to-end test runs, which register many accounts from one IP;
// configuration refuses m > 1 in production.
func Scaled(s Store, m int64) Store {
	if m <= 1 {
		return s
	}
	return scaled{s, m}
}

type scaled struct {
	Store
	m int64
}

func (s scaled) Hit(ctx context.Context, key string, window time.Duration) (int64, time.Duration, error) {
	n, ttl, err := s.Store.Hit(ctx, key, window)
	return (n + s.m - 1) / s.m, ttl, err
}

func (s scaled) Count(ctx context.Context, key string) (int64, time.Duration, error) {
	n, ttl, err := s.Store.Count(ctx, key)
	return (n + s.m - 1) / s.m, ttl, err
}
