package token

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var secret = []byte("test-secret-that-is-at-least-32-bytes!!")

func TestIssueAndParse(t *testing.T) {
	iss := NewIssuer(secret, "topamiz", time.Minute)
	uid, sid := uuid.New(), uuid.New()
	s, exp, err := iss.Issue(uid, sid, "user")
	if err != nil {
		t.Fatal(err)
	}
	c, err := iss.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID != uid || c.SessionID != sid || c.Role != "user" || !c.ExpiresAt.Equal(exp.Truncate(time.Second)) {
		t.Fatalf("unexpected claims: %+v", c)
	}
}

func TestExpired(t *testing.T) {
	iss := NewIssuer(secret, "topamiz", time.Minute)
	s, _, _ := iss.Issue(uuid.New(), uuid.New(), "user")
	iss.now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	if _, err := iss.Parse(s); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid, got %v", err)
	}
}

func TestWrongSecretIssuerAndAlg(t *testing.T) {
	iss := NewIssuer(secret, "topamiz", time.Minute)
	s, _, _ := iss.Issue(uuid.New(), uuid.New(), "admin")

	if _, err := NewIssuer([]byte("another-secret-that-is-32-bytes-long!"), "topamiz", time.Minute).Parse(s); err == nil {
		t.Error("token signed with another secret accepted")
	}
	if _, err := NewIssuer(secret, "other", time.Minute).Parse(s); err == nil {
		t.Error("token from another issuer accepted")
	}

	// alg=none must be rejected.
	none := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"sub": uuid.NewString(), "sid": uuid.NewString(), "role": "admin",
		"iss": "topamiz", "aud": "topamiz-api", "exp": time.Now().Add(time.Hour).Unix(),
	})
	ns, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := iss.Parse(ns); err == nil {
		t.Error("alg=none token accepted")
	}
}

func TestOpaqueAndHash(t *testing.T) {
	a, _ := Opaque()
	b, _ := Opaque()
	if a == b || len(a) != 43 {
		t.Fatalf("bad opaque tokens: %q %q", a, b)
	}
	if Hash(a) == a || len(Hash(a)) != 64 || Hash(a) != Hash(a) {
		t.Fatal("hash must be deterministic hex sha256")
	}
}
