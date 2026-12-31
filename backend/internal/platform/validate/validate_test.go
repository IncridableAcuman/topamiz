package validate

import (
	"errors"
	"testing"

	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

func TestEmail(t *testing.T) {
	for in, ok := range map[string]bool{
		"ali@example.uz": true, "a.b+c@sub.domain.com": true,
		"": false, "ali": false, "ali@localhost": false, "Ali <ali@x.uz>": false, "ali@x": false,
	} {
		v := New()
		v.Email("email", in)
		if v.OK() != ok {
			t.Errorf("%q: ok=%v want %v", in, v.OK(), ok)
		}
	}
}

func TestPassword(t *testing.T) {
	for in, ok := range map[string]bool{"abc12345": true, "parol2026!": true, "short1": false, "onlyletters": false, "12345678": false} {
		v := New()
		v.Password("password", in)
		if v.OK() != ok {
			t.Errorf("%q: ok=%v want %v", in, v.OK(), ok)
		}
	}
}

func TestUzPhone(t *testing.T) {
	for in, ok := range map[string]bool{"+998901234567": true, "+998 90 123-45-67": true, "998901234567": false, "+99890123456": false, "+79001234567": false} {
		v := New()
		v.UzPhone("phone", NormalizePhone(in))
		if v.OK() != ok {
			t.Errorf("%q: ok=%v want %v", in, v.OK(), ok)
		}
	}
}

func TestErrReturnsFirstMessagePerField(t *testing.T) {
	v := New()
	v.Required("name", "")
	v.Length("name", "", 2, 10)
	err := v.Err()
	var apiErr *httpx.Error
	if !errors.As(err, &apiErr) || apiErr.Status != 422 || apiErr.Fields["name"] != "Majburiy maydon" {
		t.Fatalf("unexpected: %#v", err)
	}
}
