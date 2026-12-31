// Package logger builds the structured slog logger used across TOPAMIZ.
// Attributes whose keys look sensitive are redacted before they are written.
package logger

import (
	"io"
	"log/slog"
	"strings"
)

var sensitiveKeys = []string{
	"password", "token", "secret", "authorization", "cookie",
	"phone", "verification_answer", "card", "api_key",
}

const redacted = "[REDACTED]"

func New(w io.Writer, level, format string) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: parseLevel(level),
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if IsSensitive(a.Key) {
				return slog.String(a.Key, redacted)
			}
			return a
		},
	}
	var h slog.Handler
	if strings.EqualFold(format, "text") {
		h = slog.NewTextHandler(w, opts)
	} else {
		h = slog.NewJSONHandler(w, opts)
	}
	return slog.New(h)
}

// IsSensitive reports whether a log attribute key should be redacted.
func IsSensitive(key string) bool {
	k := strings.ToLower(key)
	for _, s := range sensitiveKeys {
		if strings.Contains(k, s) {
			return true
		}
	}
	return false
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
