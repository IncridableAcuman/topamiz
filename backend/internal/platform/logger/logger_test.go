package logger

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestRedactsSensitiveAttributes(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, "info", "json")
	log.Info("login", "email", "a@b.uz", "password", "hunter2", "refresh_token", "abc", "phone_number", "+998901234567")

	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	for _, k := range []string{"password", "refresh_token", "phone_number"} {
		if rec[k] != redacted {
			t.Errorf("%s not redacted: %v", k, rec[k])
		}
	}
	if rec["email"] != "a@b.uz" {
		t.Errorf("email unexpectedly changed: %v", rec["email"])
	}
}

func TestLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, "warn", "text")
	log.Info("hidden")
	if buf.Len() != 0 {
		t.Fatalf("info should be filtered at warn level, got %q", buf.String())
	}
	log.Warn("shown")
	if buf.Len() == 0 {
		t.Fatal("warn should be logged")
	}
}
