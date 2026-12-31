// Package httpx holds HTTP primitives shared by every module: JSON
// responses, a uniform error envelope and common middleware.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
)

// Error is the uniform API error. Message is safe to show to end users;
// internal details are logged, never returned.
type Error struct {
	Status  int               `json:"-"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func NewError(status int, code, msg string) *Error {
	return &Error{Status: status, Code: code, Message: msg}
}

var (
	ErrNotFound         = NewError(http.StatusNotFound, "not_found", "Topilmadi")
	ErrMethodNotAllowed = NewError(http.StatusMethodNotAllowed, "method_not_allowed", "Bu usul qo'llab-quvvatlanmaydi")
	ErrInternal         = NewError(http.StatusInternalServerError, "internal_error", "Nimadir xato ketdi. Keyinroq urinib ko'ring")
)

type errorEnvelope struct {
	Error     *Error `json:"error"`
	RequestID string `json:"request_id,omitempty"`
}

// JSON writes v as a JSON response with the given status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// WriteError renders err. Unknown errors become a generic 500 and are logged.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		slog.ErrorContext(r.Context(), "unhandled error", "err", err, "path", r.URL.Path)
		apiErr = ErrInternal
	}
	JSON(w, apiErr.Status, errorEnvelope{Error: localize(apiErr, i18n.From(r.Context())), RequestID: RequestIDFrom(r.Context())})
}

// localize returns a translated copy; shared error values are never mutated.
func localize(e *Error, l i18n.Lang) *Error {
	if l == i18n.UZ {
		return e
	}
	out := *e
	out.Message = i18n.T(l, e.Message)
	if len(e.Fields) > 0 {
		out.Fields = make(map[string]string, len(e.Fields))
		for k, v := range e.Fields {
			out.Fields[k] = i18n.T(l, v)
		}
	}
	return &out
}

func NotFound(w http.ResponseWriter, r *http.Request) { WriteError(w, r, ErrNotFound) }

func MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	WriteError(w, r, ErrMethodNotAllowed)
}
