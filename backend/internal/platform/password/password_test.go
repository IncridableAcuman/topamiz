package password

import (
	"errors"
	"strings"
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
