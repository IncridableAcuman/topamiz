package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

var (
	ErrBadJSON     = NewError(http.StatusBadRequest, "invalid_json", "So'rov tanasi noto'g'ri formatda")
	ErrBodyTooBig  = NewError(http.StatusRequestEntityTooLarge, "body_too_large", "So'rov hajmi juda katta")
	ErrUnsupported = NewError(http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type application/json bo'lishi kerak")
)

// DecodeJSON decodes a single JSON object into dst, rejecting unknown fields
// and trailing data. MaxBodySize middleware bounds the body size.
func DecodeJSON(r *http.Request, dst any) error {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		return ErrUnsupported
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return ErrBodyTooBig
		}
		return ErrBadJSON
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return ErrBadJSON
	}
	return nil
}

// Validation returns a 422 error carrying per-field messages.
func Validation(fields map[string]string) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Code: "validation_failed", Message: "Ma'lumotlar noto'g'ri kiritilgan", Fields: fields}
}
