package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/netip"
	"testing"
)

// paymeCode calls the callback with the right key, optional extra headers,
// and returns the JSON-RPC error code (0 when there is none).
func (e *env) paymeCode(hdr ...string) float64 {
	e.t.Helper()
	b, _ := json.Marshal(map[string]any{"method": "CheckPerformTransaction", "id": 7,
		"params": map[string]any{"amount": 100000, "account": map[string]any{"order_id": "00000000-0000-0000-0000-000000000000"}}})
	req, _ := http.NewRequest("POST", e.srv.URL+"/api/v1/payments/payme", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("Paycom", paymeKey)
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var out struct {
		Error *struct {
			Code float64 `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		e.t.Fatalf("payme: %s", raw)
	}
	if out.Error == nil {
		return 0
	}
	return out.Error.Code
}

func withPaymeIPs(cidrs ...string) envOpt {
	return func(d *Deps) {
		withPayme(d)
		for _, c := range cidrs {
			d.Payme.AllowedIPs = append(d.Payme.AllowedIPs, netip.MustParsePrefix(c))
		}
	}
}

func TestPaymeCallbackIPAllowlist(t *testing.T) {
	const denied = -32504
	t.Run("listed address passes to the key check and the method", func(t *testing.T) {
		e := newEnv(t, withPaymeIPs("127.0.0.1/32"))
		if c := e.paymeCode(); c == denied {
			t.Fatalf("allowed caller refused: %v", c)
		}
	})
	t.Run("unlisted address is refused even with the right key", func(t *testing.T) {
		e := newEnv(t, withPaymeIPs("185.234.113.0/28"))
		if c := e.paymeCode(); c != denied {
			t.Fatalf("unlisted caller: code %v, want %v", c, denied)
		}
	})
	t.Run("behind a proxy the trusted hop decides, not a spoofed header", func(t *testing.T) {
		e := newEnv(t, withPaymeIPs("203.0.113.7/32"), func(d *Deps) { d.TrustProxy, d.ProxyHops = true, 1 })
		if c := e.paymeCode("X-Forwarded-For", "203.0.113.7"); c == denied {
			t.Fatalf("Payme via proxy refused: %v", c)
		}
		// An attacker prepends Payme's address; the proxy appends the real one.
		if c := e.paymeCode("X-Forwarded-For", "203.0.113.7, 198.51.100.9"); c != denied {
			t.Fatalf("spoofed X-Forwarded-For accepted: %v", c)
		}
		if c := e.paymeCode("X-Forwarded-For", "198.51.100.9", "X-Real-IP", "203.0.113.7", "True-Client-IP", "203.0.113.7"); c != denied {
			t.Fatalf("spoofed X-Real-IP / True-Client-IP accepted: %v", c)
		}
	})
}
