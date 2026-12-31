package password

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	h := NewHasher(TestParams)
	enc, err := h.Hash("to'g'ri-parol-123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(enc, "$argon2id$v=19$m=1024,t=1,p=1$") {
		t.Fatalf("unexpected encoding: %s", enc)
	}
	if _, err := h.Verify("to'g'ri-parol-123", enc); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if _, err := h.Verify("noto'g'ri", enc); !errors.Is(err, ErrMismatch) {
		t.Fatalf("expected mismatch, got %v", err)
	}
}

func TestSaltsDiffer(t *testing.T) {
	h := NewHasher(TestParams)
	a, _ := h.Hash("same")
	b, _ := h.Hash("same")
	if a == b {
		t.Fatal("hashes of the same password must differ")
	}
}

func TestNeedsRehash(t *testing.T) {
	weak, _ := NewHasher(TestParams).Hash("pw")
	strong := NewHasher(Params{Memory: 2048, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	rehash, err := strong.Verify("pw", weak)
	if err != nil || !rehash {
		t.Fatalf("expected rehash=true, got %v %v", rehash, err)
	}
}

func TestInvalidFormats(t *testing.T) {
	h := NewHasher(TestParams)
	for _, s := range []string{"", "plain", "$argon2i$v=19$m=1,t=1,p=1$a$b", "$argon2id$v=18$m=1,t=1,p=1$YQ$Yg", "$argon2id$v=19$m=x$YQ$Yg"} {
		if _, err := h.Verify("pw", s); !errors.Is(err, ErrInvalidFormat) {
			t.Errorf("%q: expected ErrInvalidFormat, got %v", s, err)
		}
	}
}

func TestHasherBoundsConcurrency(t *testing.T) {
	h := NewHasher(Params{Memory: 8 * 1024, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32, MaxConcurrent: 2})
	var peak atomic.Int32
	orig := h.slots
	// Watch occupancy while 10 hashes run at once.
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			default:
				if n := int32(len(orig)); n > peak.Load() {
					peak.Store(n)
				}
			}
		}
	}()
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := h.Hash("Parol2026x"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	close(done)
	if peak.Load() > 2 || cap(orig) != 2 {
		t.Fatalf("peak %d concurrent hashes, want <= 2", peak.Load())
	}
}
