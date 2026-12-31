package ratelimit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func testStore(t *testing.T, s Store) {
	ctx := context.Background()
	key := "test:" + t.Name() + time.Now().String()
	for i := int64(1); i <= 3; i++ {
		n, ttl, err := s.Hit(ctx, key, time.Minute)
		if err != nil || n != i || ttl <= 0 || ttl > time.Minute {
			t.Fatalf("hit %d: n=%d ttl=%v err=%v", i, n, ttl, err)
		}
	}
	if n, _, _ := s.Count(ctx, key); n != 3 {
		t.Fatalf("count = %d", n)
	}
	if err := s.Reset(ctx, key); err != nil {
		t.Fatal(err)
	}
	if n, _, _ := s.Count(ctx, key); n != 0 {
		t.Fatalf("count after reset = %d", n)
	}
}

func TestMemoryStore(t *testing.T) { testStore(t, NewMemoryStore()) }

func TestMemoryStoreWindowExpires(t *testing.T) {
	s := NewMemoryStore()
	now := time.Now()
	s.now = func() time.Time { return now }
	s.Hit(context.Background(), "k", time.Second)
	now = now.Add(2 * time.Second)
	if n, _, _ := s.Hit(context.Background(), "k", time.Second); n != 1 {
		t.Fatalf("window should reset, got %d", n)
	}
}

func TestRedisStore(t *testing.T) {
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL not set")
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		t.Fatal(err)
	}
	rdb := redis.NewClient(opts)
	defer rdb.Close()
	testStore(t, NewRedisStore(rdb))
}

func TestPerIPMiddleware(t *testing.T) {
	h := PerIP(NewMemoryStore(), "test", 2, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	codes := []int{}
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		codes = append(codes, rr.Code)
		if i == 2 && rr.Header().Get("Retry-After") == "" {
			t.Error("missing Retry-After")
		}
	}
	if codes[0] != 200 || codes[1] != 200 || codes[2] != http.StatusTooManyRequests {
		t.Fatalf("codes = %v", codes)
	}
	// A different IP has its own budget.
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.RemoteAddr = "10.0.0.2:1234"
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("other IP blocked: %d", rr.Code)
	}
}

func TestScaled(t *testing.T) {
	ctx := context.Background()
	base := NewMemoryStore()
	if Scaled(base, 1) != Store(base) {
		t.Fatal("multiplier 1 must return the store unchanged")
	}
	s := Scaled(base, 3)
	want := []int64{1, 1, 1, 2, 2, 2, 3}
	for i, w := range want {
		n, _, err := s.Hit(ctx, "k", time.Minute)
		if err != nil || n != w {
			t.Fatalf("hit %d: got %d, %v; want %d", i+1, n, err, w)
		}
	}
	if n, _, _ := s.Count(ctx, "k"); n != 3 {
		t.Fatalf("count: got %d, want 3", n)
	}
}
