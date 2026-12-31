package messaging

import (
	"net/http"

	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

var (
	ErrNotFound         = httpx.NewError(http.StatusNotFound, "conversation_not_found", "Suhbat topilmadi")
	ErrMessageNotFound  = httpx.NewError(http.StatusNotFound, "message_not_found", "Xabar topilmadi")
	ErrClosed           = httpx.NewError(http.StatusConflict, "conversation_closed", "Suhbat yopilgan")
	ErrTooManyMessages  = httpx.NewError(http.StatusTooManyRequests, "rate_limited", "Juda ko'p xabar yubordingiz. Birozdan keyin yozing.")
	ErrOwnMessage       = httpx.NewError(http.StatusUnprocessableEntity, "cannot_report", "Bu xabar ustidan shikoyat qilib bo'lmaydi")
	ErrHandoverNotFound = httpx.NewError(http.StatusNotFound, "handover_not_found", "Topshirish topilmadi")
	ErrNotApproved      = httpx.NewError(http.StatusConflict, "claim_not_approved", "Topshirish faqat tasdiqlangan ariza uchun mumkin")
	ErrWrongState       = httpx.NewError(http.StatusConflict, "handover_wrong_state", "Topshirish holati bu amalga imkon bermaydi")
	ErrNoCode           = httpx.NewError(http.StatusConflict, "handover_no_code", "Egasi hali topshirish kodini olmagan")
	ErrCodeExpired      = httpx.NewError(http.StatusConflict, "handover_code_expired", "Kod muddati tugagan. Egasidan yangi kod so'rang")
	ErrCodeLocked       = httpx.NewError(http.StatusConflict, "handover_code_locked", "Juda ko'p noto'g'ri urinish. Egasi yangi kod olishi kerak")
	ErrWrongCode        = httpx.NewError(http.StatusUnprocessableEntity, "handover_wrong_code", "Kod noto'g'ri")
	ErrRewardUnsettled  = httpx.NewError(http.StatusConflict, "handover_reward_unsettled", "Avval mukofotni hal qiling: egasi to'lasin yoki taklifni bekor qilsin, yoki bepul qaytaring")
	ErrReportNotFound   = httpx.NewError(http.StatusNotFound, "report_not_found", "Shikoyat topilmadi")
	ErrNoDispute        = httpx.NewError(http.StatusForbidden, "chat_needs_dispute", "Suhbatni faqat nizo ochilgan arizada ko'rish mumkin")
	ErrTooManyCodes     = httpx.NewError(http.StatusTooManyRequests, "rate_limited", "Juda ko'p so'rov. Birozdan keyin qayta urinib ko'ring.")
)
