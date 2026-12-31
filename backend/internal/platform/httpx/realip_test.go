package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTrustedProxy(t *testing.T) {
	seen := func(hops int, header string, set func(*http.Request)) string {
		var got string
		h := TrustedProxy(hops, header)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = r.RemoteAddr }))
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "10.0.0.1:5555"
		set(r)
		h.ServeHTTP(httptest.NewRecorder(), r)
		return got
	}
	// The client forges the left-most entries and True-Client-IP; the proxy appends the real peer.
	forged := func(r *http.Request) {
		r.Header.Set("True-Client-IP", "6.6.6.6")
		r.Header.Set("X-Real-IP", "6.6.6.6")
		r.Header.Add("X-Forwarded-For", "6.6.6.6, 7.7.7.7")
		r.Header.Add("X-Forwarded-For", "203.0.113.9")
	}
	if got := seen(1, "", forged); got != "203.0.113.9:0" {
		t.Fatalf("one hop: %s", got)
	}
	if got := seen(2, "", forged); got != "7.7.7.7:0" {
		t.Fatalf("two hops: %s", got)
	}
	if got := seen(1, "X-Edge-IP", func(r *http.Request) { r.Header.Set("X-Edge-IP", "198.51.100.4") }); got != "198.51.100.4:0" {
		t.Fatalf("header: %s", got)
	}
	if got := seen(1, "", func(r *http.Request) { r.Header.Set("X-Forwarded-For", "not-an-ip") }); got != "10.0.0.1:5555" {
		t.Fatalf("garbage changed RemoteAddr: %s", got)
	}
	if got := seen(3, "", forged); got != "6.6.6.6:0" && got != "10.0.0.1:5555" {
		t.Fatalf("hops beyond chain: %s", got)
	}
}
