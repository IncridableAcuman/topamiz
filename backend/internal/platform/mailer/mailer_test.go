package mailer

import (
	"net/mail"
	"strings"
	"testing"
)

func TestBuildEncodesUTF8Subject(t *testing.T) {
	from, _ := mail.ParseAddress("TOPAMIZ <no-reply@topamiz.uz>")
	to, _ := mail.ParseAddress("ali@example.uz")
	msg := string(build(from, to, Message{Subject: "Emailingizni tasdiqlang — TOPAMIZ", Text: "Salom\nDunyo"}))
	if !strings.Contains(msg, "Subject: =?utf-8?q?") {
		t.Errorf("subject not encoded: %s", msg)
	}
	if !strings.Contains(msg, "Salom\r\nDunyo") || !strings.Contains(msg, "Message-ID: <") {
		t.Errorf("bad body/headers: %q", msg)
	}
}
