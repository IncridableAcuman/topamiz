package listings

import (
	"net/http"

	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

var (
	ErrNotFound         = httpx.NewError(http.StatusNotFound, "listing_not_found", "E'lon topilmadi")
	ErrNotOwner         = httpx.NewError(http.StatusForbidden, "not_listing_owner", "Bu e'lon sizga tegishli emas")
	ErrEmailNotVerified = httpx.NewError(http.StatusForbidden, "email_not_verified", "Avval emailingizni tasdiqlang")
	ErrTooManyListings  = httpx.NewError(http.StatusTooManyRequests, "rate_limited", "Bugun juda ko'p e'lon joyladingiz. Ertaga qayta urinib ko'ring.")
	ErrNotEditable      = httpx.NewError(http.StatusConflict, "listing_not_editable", "Bu e'lonni o'zgartirib bo'lmaydi")
	ErrNotActive        = httpx.NewError(http.StatusConflict, "listing_not_active", "E'lon faol emas")
	ErrTooManyImages    = httpx.NewError(http.StatusConflict, "too_many_images", "Ko'pi bilan 6 ta rasm yuklash mumkin")
	ErrBadImage         = httpx.NewError(http.StatusUnprocessableEntity, "invalid_image", "Rasm JPEG, PNG yoki WebP formatida, kamida 200×200 piksel va 10 MB dan kichik bo'lishi kerak")
	ErrImageNotFound    = httpx.NewError(http.StatusNotFound, "image_not_found", "Rasm topilmadi")
)
