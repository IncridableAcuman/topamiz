package secretbox

import (
	"bytes"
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
