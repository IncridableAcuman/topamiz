// Package audit writes append-only audit records for security,
// administrative and financial events.
package audit

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

// Action names are stable identifiers: "<domain>.<event>".
const (
	AuthRegistered          = "auth.registered"
	AuthLogin               = "auth.login"
	AuthLoginFailed         = "auth.login_failed"
	AuthLoginLocked         = "auth.login_locked"
	AuthLogout              = "auth.logout"
	AuthRefreshReuse        = "auth.refresh_reuse_detected"
	AuthEmailVerified       = "auth.email_verified"
	AuthPasswordResetReq    = "auth.password_reset_requested"
	AuthPasswordReset       = "auth.password_reset"
	AuthPasswordChanged     = "auth.password_changed"
	AuthSessionRevoked      = "auth.session_revoked"
	AuthOtherSessionsRevoke = "auth.other_sessions_revoked"
	UserProfileUpdated      = "user.profile_updated"
	UserAvatarUpdated       = "user.avatar_updated"
	AdminUserRoleChanged    = "admin.user_role_changed"
	AdminUserStatusChanged  = "admin.user_status_changed"
	ListingCreated          = "listing.created"
	ListingUpdated          = "listing.updated"
	ListingClosed           = "listing.closed"
	ListingReopened         = "listing.reopened"
	ListingDeleted          = "listing.deleted"
	MatchReported           = "match.reported"
	ListingQuestionsSet     = "listing.questions_set"
	ClaimSubmitted          = "claim.submitted"
	ClaimInfoRequested      = "claim.info_requested"
	ClaimAnswered           = "claim.answered"
	ClaimApproved           = "claim.approved"
	ClaimRejected           = "claim.rejected"
	ClaimCancelled          = "claim.cancelled"
	ClaimExpired            = "claim.expired"
	ClaimViewedByStaff      = "claim.viewed_by_staff"
	DisputeOpened           = "dispute.opened"
	DisputeInvestigating    = "dispute.investigating"
	DisputeResolved         = "dispute.resolved"
	RewardOffered           = "reward.offered"
	RewardAgreed            = "reward.agreed"
	RewardWaived            = "reward.waived"
	RewardCancelled         = "reward.cancelled"
	PaymentCreated          = "payment.created"
	PaymentPaid             = "payment.paid"
	PaymentCancelled        = "payment.cancelled"
	PaymentRefundRequested  = "payment.refund_requested"
	PaymentRefunded         = "payment.refunded"
	PayoutHeld              = "payment.payout_held"
	PayoutReleased          = "payment.payout_released"
	CommissionChanged       = "admin.commission_changed"
	MessageReported         = "message.reported"
	HandoverCodeIssued      = "handover.code_issued"
	HandoverCodeFailed      = "handover.code_failed"
	HandoverHandedOver      = "handover.handed_over"
	HandoverCompleted       = "handover.completed"
	HandoverCancelled       = "handover.cancelled"
)

type Entry struct {
	ActorID    *uuid.UUID
	Action     string
	TargetType string
	TargetID   string
	Metadata   map[string]any
}

type Recorder struct {
	log *slog.Logger
}

func NewRecorder(log *slog.Logger) *Recorder { return &Recorder{log: log} }

// Record inserts e using q, so callers can make it part of their transaction.
// Client IP and User-Agent are taken from ctx.
func (r *Recorder) Record(ctx context.Context, q sqlc.Querier, e Entry) error {
	meta := []byte("{}")
	if len(e.Metadata) > 0 {
		b, err := json.Marshal(e.Metadata)
		if err != nil {
			return err
		}
		meta = b
	}
	c := httpx.ClientFrom(ctx)
	return q.InsertAuditLog(ctx, sqlc.InsertAuditLogParams{
		ActorID: e.ActorID, Action: e.Action, TargetType: e.TargetType, TargetID: e.TargetID,
		Ip: c.IP, UserAgent: c.UserAgent, Metadata: meta,
	})
}

// RecordBestEffort logs instead of failing when the audit insert fails.
// Use only outside transactions for events that must not block the user
// (e.g. failed login attempts).
func (r *Recorder) RecordBestEffort(ctx context.Context, q sqlc.Querier, e Entry) {
	if err := r.Record(ctx, q, e); err != nil {
		r.log.ErrorContext(ctx, "audit write failed", "action", e.Action, "err", err)
	}
}

func Ptr(id uuid.UUID) *uuid.UUID { return &id }
