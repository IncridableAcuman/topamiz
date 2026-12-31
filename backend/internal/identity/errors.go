package identity

import (
	"net/http"

	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

var (
	ErrInvalidCredentials = httpx.NewError(http.StatusUnauthorized, "invalid_credentials", "Email yoki parol noto'g'ri")
	ErrLoginLocked        = httpx.NewError(http.StatusTooManyRequests, "login_locked", "Juda ko'p muvaffaqiyatsiz urinish. 15 daqiqadan keyin qayta urinib ko'ring.")
	ErrAuthUnavailable    = httpx.NewError(http.StatusServiceUnavailable, "auth_unavailable", "Kirish vaqtincha mavjud emas. Birozdan keyin qayta urinib ko'ring.")
	ErrAccountSuspended   = httpx.NewError(http.StatusForbidden, "account_inactive", "Hisobingiz cheklangan. Qo'llab-quvvatlash xizmatiga murojaat qiling.")
	ErrInvalidRefresh     = httpx.NewError(http.StatusUnauthorized, "invalid_refresh_token", "Sessiya muddati tugagan. Qaytadan kiring.")
	ErrRefreshRace        = httpx.NewError(http.StatusConflict, "refresh_in_progress", "Sessiya yangilanmoqda, qayta urinib ko'ring")
	ErrInvalidToken       = httpx.NewError(http.StatusBadRequest, "invalid_token", "Havola yaroqsiz yoki muddati tugagan")
	ErrTooManyEmails      = httpx.NewError(http.StatusTooManyRequests, "rate_limited", "Juda ko'p so'rov. Birozdan keyin qayta urinib ko'ring.")
	ErrSessionNotFound    = httpx.NewError(http.StatusNotFound, "session_not_found", "Sessiya topilmadi")
)
