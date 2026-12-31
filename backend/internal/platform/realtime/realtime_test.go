package realtime

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

func TestTicketRoundTripExpiryAndTamper(t *testing.T) {
	tk := NewTickets([]byte("secret-one"))
	now := time.Unix(1_800_000_000, 0)
	tk.now = func() time.Time { return now }
	uid, sid := uuid.New(), uuid.New()
	s, exp := tk.Issue(uid, sid)
	if !exp.Equal(now.Add(TicketTTL)) {
		t.Fatalf("expiry %v", exp)
	}
	gu, gs, err := tk.Parse(s)
	if err != nil || gu != uid || gs != sid {
		t.Fatalf("parse: %v %v %v", gu, gs, err)
	}
	// Another secret, a changed byte, garbage and an expired ticket fail.
	other := NewTickets([]byte("secret-two"))
	other.now = tk.now
	if _, _, err := other.Parse(s); err == nil {
		t.Fatal("ticket accepted with another key")
	}
	body, sig, _ := strings.Cut(s, ".")
	flipped := []byte(body)
	flipped[3] ^= 1
	for _, bad := range []string{"", "abc", body, string(flipped) + "." + sig, body + "." + sig + "x"} {
		if _, _, err := tk.Parse(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	now = now.Add(TicketTTL + time.Second)
	if _, _, err := tk.Parse(s); err == nil {
		t.Fatal("expired ticket accepted")
	}
}

func TestHubDeliversOnlyToRecipients(t *testing.T) {
	h := NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))
	a, b := uuid.New(), uuid.New()
	ca1, _ := h.add(a)
	ca2, _ := h.add(a)
	cb, _ := h.add(b)
	h.Deliver(`{"to":["` + a.String() + `"],"type":"message.new","data":{"message_id":7}}`)
	for _, c := range []*client{ca1, ca2} {
		select {
		case msg := <-c.send:
			var ev Event
			if err := json.Unmarshal(msg, &ev); err != nil || ev.Type != TypeMessage || string(ev.Data) != `{"message_id":7}` {
				t.Fatalf("event %s %v", msg, err)
			}
		default:
			t.Fatal("recipient got nothing")
		}
	}
	select {
	case msg := <-cb.send:
		t.Fatalf("other user got %s", msg)
	default:
	}
	h.Deliver("not json") // ignored
	h.remove(ca1)
	if h.Online(a) != 1 {
		t.Fatalf("online %d", h.Online(a))
	}
}

func TestHubLimitsAndDropsSlowClients(t *testing.T) {
	h := NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))
	u := uuid.New()
	var first *client
	for i := range MaxPerUser {
		c, ok := h.add(u)
		if !ok {
			t.Fatalf("connection %d refused", i)
		}
		if first == nil {
			first = c
		}
	}
	if _, ok := h.add(u); ok {
		t.Fatal("connection over the limit accepted")
	}
	payload := `{"to":["` + u.String() + `"],"type":"notification.new"}`
	for range sendBuffer + 1 {
		h.Deliver(payload)
	}
	select {
	case <-first.gone:
	default:
		t.Fatal("slow client not dropped")
	}
}

type fakeNotifier struct{ got []sqlc.NotifyEventParams }

func (f *fakeNotifier) NotifyEvent(_ context.Context, arg sqlc.NotifyEventParams) error {
	f.got = append(f.got, arg)
	return nil
}

func TestPublish(t *testing.T) {
	f := &fakeNotifier{}
	u := uuid.New()
	if err := Publish(context.Background(), f, nil, TypeMessage, nil); err != nil || len(f.got) != 0 {
		t.Fatal("published without recipients")
	}
	if err := Publish(context.Background(), f, []uuid.UUID{u}, TypeHandover, map[string]string{"claim_id": "x"}); err != nil {
		t.Fatal(err)
	}
	if len(f.got) != 1 || f.got[0].Channel != Channel || !strings.Contains(f.got[0].Payload, u.String()) || !strings.Contains(f.got[0].Payload, `"claim_id":"x"`) {
		t.Fatalf("payload %+v", f.got)
	}
	if err := Publish(context.Background(), f, []uuid.UUID{u}, TypeMessage, strings.Repeat("x", maxPayload)); err == nil {
		t.Fatal("oversized payload accepted")
	}
}
