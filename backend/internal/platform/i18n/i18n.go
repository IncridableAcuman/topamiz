// Package i18n localizes user-facing API messages into Uzbek (source
// language), Russian and English.
//
// Messages are written in Uzbek in the code; the Uzbek text is the catalog
// key (gettext style), so code stays readable and a missing translation
// falls back to Uzbek. catalog_test.go fails if any message used with
// httpx.NewError, validation or T lacks a translation.
package i18n

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

type Lang string

const (
	UZ Lang = "uz"
	RU Lang = "ru"
	EN Lang = "en"
)

// Supported lists the languages in preference order for fallbacks.
var Supported = []Lang{UZ, RU, EN}

// Valid reports whether s names a supported language.
func Valid(s string) bool {
	switch Lang(s) {
	case UZ, RU, EN:
		return true
	}
	return false
}

// Parse picks the best supported language from an Accept-Language header.
func Parse(header string) Lang {
	best, bestQ := UZ, -1.0
	for _, part := range strings.Split(header, ",") {
		tag, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		q := 1.0
		if v, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				q = f
			}
		}
		base, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
		if Valid(base) && q > bestQ {
			best, bestQ = Lang(base), q
		}
	}
	return best
}

type ctxKey struct{}

func WithLang(ctx context.Context, l Lang) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// From returns the request language (Uzbek when unset).
func From(ctx context.Context) Lang {
	if l, ok := ctx.Value(ctxKey{}).(Lang); ok {
		return l
	}
	return UZ
}

// Middleware stores the Accept-Language choice in the request context.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept-Language")
		next.ServeHTTP(w, r.WithContext(WithLang(r.Context(), Parse(r.Header.Get("Accept-Language")))))
	})
}

// T translates an Uzbek source message.
func T(l Lang, uz string) string {
	if l == UZ {
		return uz
	}
	if e, ok := catalog[uz]; ok {
		switch l {
		case RU:
			return e.ru
		case EN:
			return e.en
		}
	}
	return uz
}

// TC translates using the language in ctx.
func TC(ctx context.Context, uz string) string { return T(From(ctx), uz) }
