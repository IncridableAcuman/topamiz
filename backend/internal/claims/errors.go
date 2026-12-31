package claims

import (
	"net/http"

	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

var (
	ErrNotFound        = httpx.NewError(http.StatusNotFound, "claim_not_found", "Ariza topilmadi")
	ErrOwnListing      = httpx.NewError(http.StatusForbidden, "own_listing", "O'z e'loningizga ariza bera olmaysiz")
	ErrNotClaimable    = httpx.NewError(http.StatusConflict, "not_claimable", "Bu e'longa ariza berib bo'lmaydi")
	ErrOpenClaimExists = httpx.NewError(http.StatusConflict, "claim_exists", "Sizda bu e'lon bo'yicha ochiq ariza bor")
	ErrRejectedBefore  = httpx.NewError(http.StatusConflict, "claim_rejected_before", "Bu e'lon bo'yicha arizangiz rad etilgan")
	ErrNoAttempts      = httpx.NewError(http.StatusConflict, "claim_attempts_exhausted", "Bu e'longa boshqa ariza bera olmaysiz")
	ErrTooManyClaims   = httpx.NewError(http.StatusTooManyRequests, "rate_limited", "Juda ko'p ariza yubordingiz. Keyinroq urinib ko'ring.")
	ErrBlocked         = httpx.NewError(http.StatusForbidden, "claims_blocked", "Ko'p arizalaringiz rad etilgani sababli vaqtincha ariza bera olmaysiz")
	ErrItemClaimed     = httpx.NewError(http.StatusConflict, "item_claimed", "Bu buyum bo'yicha ariza allaqachon tasdiqlangan")
	ErrWrongState      = httpx.NewError(http.StatusConflict, "claim_wrong_state", "Arizaning hozirgi holatida bu amalni bajarib bo'lmaydi")
	ErrTooManyRounds   = httpx.NewError(http.StatusConflict, "too_many_rounds", "Qo'shimcha savollar soni tugadi")
	ErrNotApprovedNow  = httpx.NewError(http.StatusConflict, "claim_not_approved", "Da'vo endi tasdiqlangan holatda emas")
	ErrDisputeNotFound = httpx.NewError(http.StatusNotFound, "dispute_not_found", "Nizo topilmadi")
	ErrDisputeExists   = httpx.NewError(http.StatusConflict, "dispute_exists", "Bu ariza bo'yicha ochiq nizo bor")
	ErrNotDisputable   = httpx.NewError(http.StatusConflict, "not_disputable", "Faqat ko'rib chiqilgan ariza bo'yicha nizo ochish mumkin")
	ErrDisputeClosed   = httpx.NewError(http.StatusConflict, "dispute_closed", "Nizo allaqachon yopilgan")
)
