package rewards

import (
	"net/http"

	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

var (
	ErrNotFound         = httpx.NewError(http.StatusNotFound, "reward_not_found", "Mukofot topilmadi")
	ErrPaymentNotFound  = httpx.NewError(http.StatusNotFound, "payment_not_found", "To'lov topilmadi")
	ErrNotApproved      = httpx.NewError(http.StatusConflict, "claim_not_approved", "Mukofot faqat tasdiqlangan ariza uchun kelishiladi")
	ErrWrongState       = httpx.NewError(http.StatusConflict, "reward_wrong_state", "Mukofot holati bu amalga imkon bermaydi")
	ErrNotYourTurn      = httpx.NewError(http.StatusConflict, "reward_not_your_turn", "Hozir ikkinchi tomonning navbati")
	ErrChanged          = httpx.NewError(http.StatusConflict, "reward_changed", "Taklif o'zgargan. Sahifani yangilang")
	ErrTooManyRounds    = httpx.NewError(http.StatusConflict, "reward_too_many_rounds", "Takliflar soni chegarasiga yetdi")
	ErrPaymentsDisabled = httpx.NewError(http.StatusServiceUnavailable, "payments_unavailable", "Onlayn to'lov hozircha mavjud emas")
	ErrNotRefundable    = httpx.NewError(http.StatusConflict, "payment_not_refundable", "Bu to'lovni qaytarib bo'lmaydi")
)
