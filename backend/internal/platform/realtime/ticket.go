package realtime

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// TicketTTL is how long a connection ticket is accepted. Browsers cannot set
// an Authorization header on a WebSocket, and an access token in a URL can
// end up in proxy logs, so the client trades its token for a ticket that
// names the session and expires almost at once. Connecting still checks that
// the session is live.
const TicketTTL = 30 * time.Second

var ErrBadTicket = errors.New("realtime: invalid ticket")

type Tickets struct {
	key []byte
	now func() time.Time
}

// NewTickets derives the signing key from secret with a fixed label, so the
// key differs from other keys derived from the same secret.
func NewTickets(secret []byte) *Tickets {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("topamiz realtime ticket v1"))
	return &Tickets{key: m.Sum(nil), now: time.Now}
}

func (t *Tickets) mac(b []byte) []byte {
	m := hmac.New(sha256.New, t.key)
	m.Write(b)
	return m.Sum(nil)
}

// Issue returns a ticket for the session and its expiry time.
func (t *Tickets) Issue(userID, sessionID uuid.UUID) (string, time.Time) {
	exp := t.now().Add(TicketTTL)
	b := make([]byte, 40)
	copy(b, userID[:])
	copy(b[16:], sessionID[:])
	binary.BigEndian.PutUint64(b[32:], uint64(exp.Unix()))
	enc := base64.RawURLEncoding
	return enc.EncodeToString(b) + "." + enc.EncodeToString(t.mac(b)), exp
}

// Parse verifies a ticket and returns the user and session it names.
func (t *Tickets) Parse(s string) (userID, sessionID uuid.UUID, err error) {
	body, sig, ok := strings.Cut(s, ".")
	if !ok {
		return userID, sessionID, ErrBadTicket
	}
	enc := base64.RawURLEncoding
	b, err1 := enc.DecodeString(body)
	mac, err2 := enc.DecodeString(sig)
	if err1 != nil || err2 != nil || len(b) != 40 || !hmac.Equal(mac, t.mac(b)) {
		return userID, sessionID, ErrBadTicket
	}
	if exp := int64(binary.BigEndian.Uint64(b[32:])); t.now().Unix() > exp {
		return userID, sessionID, ErrBadTicket
	}
	copy(userID[:], b[:16])
	copy(sessionID[:], b[16:32])
	return userID, sessionID, nil
}
