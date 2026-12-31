package listings

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// signer issues expiring, unguessable image URLs. Access is decided when a
// listing is rendered (e.g. sensitive found items show no images to the
// public), and <img> tags cannot send bearer tokens, so the URL itself
// carries the permission. Expiry is rounded to a window so URLs stay stable
// and cacheable within it.
type signer struct {
	key    []byte
	window time.Duration
}

func newSigner(secret []byte) signer {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("topamiz/listing-images/v1")) // domain separation from JWT use
	return signer{key: m.Sum(nil), window: 6 * time.Hour}
}

func (s signer) mac(id uuid.UUID, size string, exp int64) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(id.String() + "|" + size + "|" + strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(m.Sum(nil)[:16])
}

func (s signer) url(id uuid.UUID, size string, now time.Time) string {
	exp := now.Truncate(s.window).Add(2 * s.window).Unix()
	return "/api/v1/listing-images/" + id.String() + "/" + size + "?exp=" + strconv.FormatInt(exp, 10) + "&sig=" + s.mac(id, size, exp)
}

func (s signer) valid(id uuid.UUID, size, expStr, sig string, now time.Time) bool {
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || now.Unix() > exp {
		return false
	}
	return hmac.Equal([]byte(sig), []byte(s.mac(id, size, exp)))
}
