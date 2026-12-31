// Package secretbox encrypts small sensitive values (ownership-verification
// answers, proof descriptions, listing private details, handover codes)
// before they are stored, with AES-256-GCM.
//
// Ciphertext formats (the first byte is the format version):
//
//	v1: 0x01 | nonce (12) | sealed          — key ID 1 implied (before key rotation existed)
//	v2: 0x02 | key ID (1) | nonce (12) | sealed
//
// Nonces are random per value. The record's own identity is bound in as
// additional data, so a ciphertext copied to another row does not decrypt.
// A Box holds a key ring: it seals with the active key and opens with any
// key it still holds, so keys can be rotated without losing old records
// (see docs/security/ENCRYPTION.md).
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
)

const (
	v1 byte = 1
	v2 byte = 2
)

var ErrDecrypt = errors.New("secretbox: cannot decrypt")

type Box struct {
	keys   map[byte]cipher.AEAD
	active byte
}

// New takes a single 32-byte key, used as key ID 1.
func New(key []byte) (*Box, error) { return NewRing(map[byte][]byte{1: key}, 1) }

// NewRing takes keys by ID (1–255) and the ID to seal with.
func NewRing(keys map[byte][]byte, active byte) (*Box, error) {
	b := &Box{keys: map[byte]cipher.AEAD{}, active: active}
	for id, k := range keys {
		if id == 0 {
			return nil, errors.New("secretbox: key ID 0 is reserved")
		}
		if len(k) != 32 {
			return nil, fmt.Errorf("secretbox: key %d must be 32 bytes, got %d", id, len(k))
		}
		block, err := aes.NewCipher(k)
		if err != nil {
			return nil, err
		}
		aead, err := cipher.NewGCM(block)
		if err != nil {
			return nil, err
		}
		b.keys[id] = aead
	}
	if _, ok := b.keys[active]; !ok {
		return nil, fmt.Errorf("secretbox: active key %d is not in the key ring", active)
	}
	return b, nil
}

// Derive makes a 32-byte key from another secret (development fallback).
func Derive(secret []byte, label string) ([]byte, error) {
	return hkdf.Key(sha256.New, secret, nil, label, 32)
}

// ActiveKey is the ID new values are sealed with.
func (b *Box) ActiveKey() byte { return b.active }

// KeyIDs lists the keys the ring can open, ascending.
func (b *Box) KeyIDs() []byte {
	ids := make([]byte, 0, len(b.keys))
	for id := range b.keys {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func (b *Box) Seal(plain string, ad []byte) ([]byte, error) {
	aead := b.keys[b.active]
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out := append([]byte{v2, b.active}, nonce...)
	return aead.Seal(out, nonce, []byte(plain), ad), nil
}

// KeyID reports which key sealed a value (0 if the format is unknown).
func KeyID(sealed []byte) byte {
	switch {
	case len(sealed) > 0 && sealed[0] == v1:
		return 1
	case len(sealed) > 1 && sealed[0] == v2:
		return sealed[1]
	}
	return 0
}

// Stale reports whether a value should be re-sealed with the active key.
func (b *Box) Stale(sealed []byte) bool {
	return len(sealed) == 0 || sealed[0] != v2 || KeyID(sealed) != b.active
}

func (b *Box) Open(sealed, ad []byte) (string, error) {
	var body []byte
	switch {
	case len(sealed) > 0 && sealed[0] == v1:
		body = sealed[1:]
	case len(sealed) > 1 && sealed[0] == v2:
		body = sealed[2:]
	default:
		return "", ErrDecrypt
	}
	aead, ok := b.keys[KeyID(sealed)]
	if !ok {
		return "", ErrDecrypt
	}
	n := aead.NonceSize()
	if len(body) < n+aead.Overhead() {
		return "", ErrDecrypt
	}
	plain, err := aead.Open(nil, body[:n], body[n:], ad)
	if err != nil {
		return "", ErrDecrypt
	}
	return string(plain), nil
}

// Reseal re-encrypts a value under the active key and verifies the result
// opens to the same plaintext before returning it.
func (b *Box) Reseal(sealed, ad []byte) ([]byte, error) {
	plain, err := b.Open(sealed, ad)
	if err != nil {
		return nil, err
	}
	out, err := b.Seal(plain, ad)
	if err != nil {
		return nil, err
	}
	if back, err := b.Open(out, ad); err != nil || back != plain {
		return nil, errors.New("secretbox: verification after re-seal failed")
	}
	return out, nil
}
