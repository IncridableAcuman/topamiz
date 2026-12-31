// Package validate collects per-field validation errors with Uzbek messages.
package validate

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/topamiz/topamiz/backend/internal/platform/contactguard"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

type V struct{ fields map[string]string }

func New() *V { return &V{fields: map[string]string{}} }

func (v *V) Fail(field, msg string) {
	if _, ok := v.fields[field]; !ok {
		v.fields[field] = msg
	}
}

func (v *V) Check(ok bool, field, msg string) {
	if !ok {
		v.Fail(field, msg)
	}
}

func (v *V) OK() bool { return len(v.fields) == 0 }

// Err returns nil when valid, otherwise a 422 *httpx.Error.
func (v *V) Err() error {
	if v.OK() {
		return nil
	}
	return httpx.Validation(v.fields)
}

func (v *V) Required(field, value string) {
	v.Check(strings.TrimSpace(value) != "", field, "Majburiy maydon")
}

func (v *V) Length(field, value string, min, max int) {
	n := utf8.RuneCountInString(strings.TrimSpace(value))
	if n < min {
		v.Fail(field, "Juda qisqa")
	} else if n > max {
		v.Fail(field, "Juda uzun")
	}
}

func (v *V) Email(field, value string) {
	addr, err := mail.ParseAddress(value)
	ok := err == nil && addr.Address == value && len(value) <= 254 && strings.Contains(value[strings.LastIndex(value, "@"):], ".")
	v.Check(ok, field, "Email manzili noto'g'ri")
}

const (
	PasswordMin = 8
	PasswordMax = 128
)

// Password requires 8–128 characters with at least one letter and one digit.
func (v *V) Password(field, value string) {
	n := utf8.RuneCountInString(value)
	if n < PasswordMin {
		v.Fail(field, "Parol kamida 8 ta belgidan iborat bo'lishi kerak")
		return
	}
	if n > PasswordMax {
		v.Fail(field, "Parol juda uzun")
		return
	}
	var letter, digit bool
	for _, r := range value {
		letter = letter || unicode.IsLetter(r)
		digit = digit || unicode.IsDigit(r)
	}
	v.Check(letter && digit, field, "Parolda kamida bitta harf va bitta raqam bo'lishi kerak")
}

var uzPhone = regexp.MustCompile(`^\+998\d{9}$`)

// NormalizePhone strips spaces, dashes and parentheses from a phone number.
func NormalizePhone(s string) string {
	return strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' || r == '(' || r == ')' {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
}

// UzPhone validates an Uzbekistan number in E.164 form (+998XXXXXXXXX).
func (v *V) UzPhone(field, value string) {
	v.Check(uzPhone.MatchString(value), field, "Telefon raqami +998XXXXXXXXX ko'rinishida bo'lishi kerak")
}

// NormalizeEmail lowercases and trims an email address.
func NormalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// ContactMessage explains why card and phone numbers are refused (D7).
const ContactMessage = "Karta yoki telefon raqamini yozmang: to'lov va aloqa faqat platforma orqali"

// NoContact refuses payment card and phone numbers in text other people see.
func (v *V) NoContact(field, value string) {
	v.Check(contactguard.Find(value) == "", field, ContactMessage)
}

// NoCard refuses only card numbers: for private answers where a phone-like
// serial number may be genuine.
func (v *V) NoCard(field, value string) {
	v.Check(!contactguard.FindCard(value), field, ContactMessage)
}
