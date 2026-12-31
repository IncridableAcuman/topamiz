package secretbox

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"testing"
)

func TestSealOpen(t *testing.T) {
	key, err := Derive([]byte("a development secret of 32+ bytes!!"), "test")
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(key)
	if err != nil {
		t.Fatal(err)
	}
	ad := []byte("claim-1")
	c1, _ := b.Seal("IMEI 4821", ad)
	c2, _ := b.Seal("IMEI 4821", ad)
	if bytes.Equal(c1, c2) {
		t.Fatal("same ciphertext twice: nonce reused")
	}
	if bytes.Contains(c1, []byte("4821")) {
		t.Fatal("plaintext visible in ciphertext")
	}
	if got, err := b.Open(c1, ad); err != nil || got != "IMEI 4821" {
		t.Fatalf("open = %q, %v", got, err)
	}
	if _, err := b.Open(c1, []byte("claim-2")); err != ErrDecrypt {
		t.Fatal("ciphertext moved to another record must not decrypt")
	}
	c1[len(c1)-1] ^= 1
	if _, err := b.Open(c1, ad); err != ErrDecrypt {
		t.Fatal("tampering not detected")
	}
	other, _ := New(bytes.Repeat([]byte{7}, 32))
	if _, err := other.Open(c2, ad); err != ErrDecrypt {
		t.Fatal("wrong key decrypted")
	}
	if _, err := New([]byte("short")); err == nil {
		t.Fatal("short key accepted")
	}
}

func TestKeyRotation(t *testing.T) {
	k1 := bytes.Repeat([]byte{1}, 32)
	k2 := bytes.Repeat([]byte{2}, 32)
	ad := []byte("listing:42")

	old, _ := New(k1)
	legacy := legacyV1(t, k1, "IMEI 356938035643809", ad) // written before rotation existed
	fresh, _ := old.Seal("ko'k g'ilof", ad)
	if fresh[0] != 2 || KeyID(fresh) != 1 || KeyID(legacy) != 1 {
		t.Fatalf("format: %d / key %d, legacy key %d", fresh[0], KeyID(fresh), KeyID(legacy))
	}

	ring, err := NewRing(map[byte][]byte{1: k1, 2: k2}, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][]byte{legacy, fresh} {
		if !ring.Stale(c) {
			t.Fatal("old-key value not reported stale")
		}
		if _, err := ring.Open(c, ad); err != nil {
			t.Fatal("ring cannot open old-key value")
		}
	}
	re, err := ring.Reseal(legacy, ad)
	if err != nil || KeyID(re) != 2 || ring.Stale(re) {
		t.Fatalf("reseal: key %d stale %v err %v", KeyID(re), ring.Stale(re), err)
	}
	if got, _ := ring.Open(re, ad); got != "IMEI 356938035643809" {
		t.Fatalf("resealed plaintext %q", got)
	}
	// Once key 1 is retired, only re-sealed values open.
	only2, _ := NewRing(map[byte][]byte{2: k2}, 2)
	if _, err := only2.Open(re, ad); err != nil {
		t.Fatal("re-sealed value needs the retired key")
	}
	if _, err := only2.Open(fresh, ad); err != ErrDecrypt {
		t.Fatal("value under a missing key must fail closed")
	}
	if _, err := ring.Reseal(fresh, []byte("listing:43")); err == nil {
		t.Fatal("reseal with wrong additional data succeeded")
	}
	if _, err := NewRing(map[byte][]byte{1: k1}, 2); err == nil {
		t.Fatal("active key missing from ring accepted")
	}
	if _, err := NewRing(map[byte][]byte{0: k1}, 0); err == nil {
		t.Fatal("key ID 0 accepted")
	}
}

// legacyV1 builds the pre-rotation format: 0x01 | nonce | sealed.
func legacyV1(t *testing.T, key []byte, plain string, ad []byte) []byte {
	t.Helper()
	block, _ := aes.NewCipher(key)
	aead, _ := cipher.NewGCM(block)
	nonce := bytes.Repeat([]byte{9}, aead.NonceSize())
	return aead.Seal(append([]byte{1}, nonce...), nonce, []byte(plain), ad)
}
