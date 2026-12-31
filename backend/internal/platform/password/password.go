// Package password hashes and verifies passwords with Argon2id, encoded in
// the PHC string format: $argon2id$v=19$m=65536,t=3,p=2$<salt>$<hash>.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type Params struct {
	Memory      uint32 // KiB
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
	// MaxConcurrent bounds simultaneous hashes (each needs Memory KiB):
	// a burst of logins must not push a small instance out of memory.
	// 0 means 4.
	MaxConcurrent int
}

// DefaultParams follow the OWASP recommendation for Argon2id
// (m=64 MiB, t=3, p=2 exceeds the m=19 MiB, t=2, p=1 minimum).
var DefaultParams = Params{Memory: 64 * 1024, Iterations: 3, Parallelism: 2, SaltLength: 16, KeyLength: 32}

// TestParams are cheap parameters for unit tests only.
var TestParams = Params{Memory: 1024, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32}

var (
	ErrMismatch      = errors.New("password: mismatch")
	ErrInvalidFormat = errors.New("password: invalid hash format")
)

type Hasher struct {
	p     Params
	slots chan struct{}
}

func NewHasher(p Params) *Hasher {
	n := p.MaxConcurrent
	if n <= 0 {
		n = 4
	}
	return &Hasher{p: p, slots: make(chan struct{}, n)}
}

// idKey runs Argon2id in one of the bounded slots.
func (h *Hasher) idKey(plain, salt []byte, t, m uint32, p uint8, n uint32) []byte {
	h.slots <- struct{}{}
	defer func() { <-h.slots }()
	return argon2.IDKey(plain, salt, t, m, p, n)
}

func (h *Hasher) Hash(plain string) (string, error) {
	salt := make([]byte, h.p.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("password: salt: %w", err)
	}
	key := h.idKey([]byte(plain), salt, h.p.Iterations, h.p.Memory, h.p.Parallelism, h.p.KeyLength)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, h.p.Memory, h.p.Iterations, h.p.Parallelism, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// Verify checks plain against encoded in constant time. needsRehash is true
// when the stored hash uses weaker parameters than the hasher's.
func (h *Hasher) Verify(plain, encoded string) (needsRehash bool, err error) {
	p, salt, key, err := decode(encoded)
	if err != nil {
		return false, err
	}
	other := h.idKey([]byte(plain), salt, p.Iterations, p.Memory, p.Parallelism, uint32(len(key)))
	if subtle.ConstantTimeCompare(key, other) != 1 {
		return false, ErrMismatch
	}
	return p.Memory < h.p.Memory || p.Iterations < h.p.Iterations || p.Parallelism < h.p.Parallelism, nil
}

// DummyVerify burns the same CPU as a real verification. Call it when the
// user does not exist so response timing does not reveal registered emails.
func (h *Hasher) DummyVerify(plain string) {
	salt := make([]byte, h.p.SaltLength)
	_ = h.idKey([]byte(plain), salt, h.p.Iterations, h.p.Memory, h.p.Parallelism, h.p.KeyLength)
}

func decode(s string) (Params, []byte, []byte, error) {
	parts := strings.Split(s, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return Params{}, nil, nil, ErrInvalidFormat
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return Params{}, nil, nil, ErrInvalidFormat
	}
	var p Params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Iterations, &p.Parallelism); err != nil {
		return Params{}, nil, nil, ErrInvalidFormat
	}
	b64 := base64.RawStdEncoding
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return Params{}, nil, nil, ErrInvalidFormat
	}
	key, err := b64.DecodeString(parts[5])
	if err != nil || len(key) == 0 {
		return Params{}, nil, nil, ErrInvalidFormat
	}
	return p, salt, key, nil
}
