// Package audit writes append-only audit records for security,
// administrative and financial events.
package audit

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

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
	AuthAccountDeleted      = "auth.account_deleted"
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
	ListingReported         = "listing.reported"
	ListingRemoved          = "listing.removed"
	ListingRestored         = "listing.restored"
	ListingAppealed         = "listing.appealed"
	ListingAppealResolved   = "listing.appeal_resolved"
	ListingAutoFlagged      = "listing.auto_flagged"
	ListingReportsDismissed = "listing.reports_dismissed"
	MessageReportReviewed   = "message.report_reviewed"
	ConversationStaffViewed = "conversation.viewed_by_staff"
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

// Log is an audit record as admins read it.
type Log struct {
	ID         int64           `json:"id"`
	ActorID    *uuid.UUID      `json:"actor_id"`
	Action     string          `json:"action"`
	TargetType string          `json:"target_type"`
	TargetID   string          `json:"target_id"`
	IP         string          `json:"ip"`
	UserAgent  string          `json:"user_agent"`
	Metadata   json.RawMessage `json:"metadata"`
	CreatedAt  time.Time       `json:"created_at"`
}

// Filter narrows List. Action matches by prefix ("claim." lists all claim
// actions); BeforeID pages backwards (keyset).
type Filter struct {
	Action, TargetType, TargetID string
	ActorID                      *uuid.UUID
	BeforeID                     *int64
	Limit                        int
}

// List returns audit records newest first, plus whether more exist.
func (r *Recorder) List(ctx context.Context, q sqlc.Querier, f Filter) ([]Log, bool, error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 50
	}
	// LIKE wildcards in the prefix are escaped so "%" cannot match everything.
	f.Action = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Action)
	rows, err := q.ListAuditLogs(ctx, sqlc.ListAuditLogsParams{
		Action: nonEmpty(f.Action), ActorID: f.ActorID, TargetType: nonEmpty(f.TargetType), TargetID: nonEmpty(f.TargetID),
		BeforeID: f.BeforeID, Lim: int32(f.Limit + 1),
	})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > f.Limit
	if more {
		rows = rows[:f.Limit]
	}
	out := make([]Log, len(rows))
	for i, x := range rows {
		out[i] = Log{ID: x.ID, ActorID: x.ActorID, Action: x.Action, TargetType: x.TargetType, TargetID: x.TargetID, IP: x.Ip, UserAgent: x.UserAgent,
			Metadata: json.RawMessage(x.Metadata), CreatedAt: x.CreatedAt}
	}
	return out, more, nil
}

func nonEmpty(s string) *string {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}
	return &s
}
