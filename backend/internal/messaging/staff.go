package messaging

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

// Report review outcomes. "actioned" means the moderator acted (for example
// warned or blocked the sender through the users admin); the report itself
// changes nothing else.
const (
	ReportOpen      = "open"
	ReportActioned  = "actioned"
	ReportDismissed = "dismissed"
)

// Reminder: an owner who has not confirmed a handover is reminded once
// after RemindAfter; staff see it as stalled after StalledAfter.
const (
	RemindAfter      = 24 * time.Hour
	StalledAfter     = 48 * time.Hour
	KindHandoverWait = "handover.reminder"
)

// StaffMessage is a message as moderators see it: the sender appears by role
// and user ID only (no contact data), system messages stay keys.
type StaffMessage struct {
	ID         int64      `json:"id"`
	Kind       string     `json:"kind"`
	Body       string     `json:"body"`
	SenderRole *string    `json:"sender_role"`
	SenderID   *uuid.UUID `json:"sender_id"`
	CreatedAt  time.Time  `json:"created_at"`
}

type StaffReport struct {
	ID             uuid.UUID    `json:"id"`
	Reason         string       `json:"reason"`
	Note           *string      `json:"note"`
	Status         string       `json:"status"`
	ReporterID     *uuid.UUID   `json:"reporter_id"` // null: automatic flag
	ConversationID uuid.UUID    `json:"conversation_id"`
	Message        StaffMessage `json:"message"`
	CreatedAt      time.Time    `json:"created_at"`
	ReviewedAt     *time.Time   `json:"reviewed_at"`
}

// StaffReportDetail adds the surrounding messages, so the moderator can judge
// the report without reading the whole conversation.
type StaffReportDetail struct {
	StaffReport
	ClaimID uuid.UUID      `json:"claim_id"`
	Context []StaffMessage `json:"context"`
}

type StaffConversation struct {
	ID       uuid.UUID      `json:"id"`
	ClaimID  uuid.UUID      `json:"claim_id"`
	Status   string         `json:"status"`
	OwnerID  uuid.UUID      `json:"owner_id"`
	FinderID uuid.UUID      `json:"finder_id"`
	Messages []StaffMessage `json:"messages"`
	Handover *StaffHandover `json:"handover"`
}

// StaffHandover never carries the code.
type StaffHandover struct {
	ClaimID        uuid.UUID  `json:"claim_id"`
	Status         string     `json:"status"`
	FailedAttempts int        `json:"failed_attempts"`
	HandedOverAt   *time.Time `json:"handed_over_at"`
	CompletedAt    *time.Time `json:"completed_at"`
	RemindedAt     *time.Time `json:"reminded_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

func staffMessage(m sqlc.Message, c sqlc.Conversation) StaffMessage {
	v := StaffMessage{ID: m.ID, Kind: m.Kind, Body: m.Body, SenderID: m.SenderID, CreatedAt: m.CreatedAt}
	if m.SenderID != nil {
		if r := roleIn(c, *m.SenderID); r != "" {
			v.SenderRole = &r
		}
	}
	return v
}

func staffHandover(h sqlc.Handover) *StaffHandover {
	return &StaffHandover{ClaimID: h.ClaimID, Status: h.Status, FailedAttempts: int(h.FailedAttempts), HandedOverAt: h.HandedOverAt,
		CompletedAt: h.CompletedAt, RemindedAt: h.RemindedAt, CreatedAt: h.CreatedAt}
}

// StaffReports lists message reports by status, oldest first. Only the
// reported message is shown here; context needs StaffReport (audited).
func (s *Service) StaffReports(ctx context.Context, status string, page int) ([]StaffReport, bool, error) {
	if status == "" {
		status = ReportOpen
	}
	if status != ReportOpen && status != ReportActioned && status != ReportDismissed {
		v := validate.New()
		v.Fail("status", "Noto'g'ri qiymat")
		return nil, false, v.Err()
	}
	page = max(page, 1)
	rows, err := s.q.ListMessageReports(ctx, sqlc.ListMessageReportsParams{Status: status, Lim: pageSize + 1, Off: int32((page - 1) * pageSize)})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > pageSize
	if more {
		rows = rows[:pageSize]
	}
	convs := map[uuid.UUID]sqlc.Conversation{}
	out := make([]StaffReport, 0, len(rows))
	for _, r := range rows {
		c, ok := convs[r.ConversationID]
		if !ok {
			if c, err = s.q.GetConversation(ctx, r.ConversationID); err != nil {
				return nil, false, err
			}
			convs[c.ID] = c
		}
		m := sqlc.Message{ID: r.MessageID, ConversationID: r.ConversationID, SenderID: r.SenderID, Kind: r.MessageKind, Body: r.Body, CreatedAt: r.MessageAt}
		out = append(out, StaffReport{ID: r.ID, Reason: r.Reason, Note: r.Note, Status: r.Status, ReporterID: r.ReporterID, ConversationID: r.ConversationID,
			Message: staffMessage(m, c), CreatedAt: r.CreatedAt, ReviewedAt: r.ReviewedAt})
	}
	return out, more, nil
}

// StaffReport opens one report with ten messages before and five after the
// reported one. Every opening is audited because it reveals private chat.
func (s *Service) StaffReport(ctx context.Context, p auth.Principal, id uuid.UUID) (StaffReportDetail, error) {
	r, err := s.q.GetMessageReport(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return StaffReportDetail{}, ErrReportNotFound
	}
	if err != nil {
		return StaffReportDetail{}, err
	}
	m, err := s.q.GetMessage(ctx, r.MessageID)
	if err != nil {
		return StaffReportDetail{}, err
	}
	c, err := s.q.GetConversation(ctx, m.ConversationID)
	if err != nil {
		return StaffReportDetail{}, err
	}
	if roleIn(c, p.UserID) != "" {
		return StaffReportDetail{}, auth.ErrOwnCase
	}
	around, err := s.q.MessagesAround(ctx, sqlc.MessagesAroundParams{ConversationID: c.ID, MessageID: m.ID})
	if err != nil {
		return StaffReportDetail{}, err
	}
	if err := s.Audit.Record(ctx, s.q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ConversationStaffViewed, TargetType: "conversation", TargetID: c.ID.String(),
		Metadata: map[string]any{"report_id": r.ID, "message_id": m.ID, "scope": "report_context"}}); err != nil {
		return StaffReportDetail{}, err
	}
	out := StaffReportDetail{
		StaffReport: StaffReport{ID: r.ID, Reason: r.Reason, Note: r.Note, Status: r.Status, ReporterID: r.ReporterID, ConversationID: c.ID,
			Message: staffMessage(m, c), CreatedAt: r.CreatedAt, ReviewedAt: r.ReviewedAt},
		ClaimID: c.ClaimID, Context: make([]StaffMessage, len(around)),
	}
	for i, x := range around {
		out.Context[i] = staffMessage(x, c)
	}
	return out, nil
}

// ReviewReport closes every open report on the same message with outcome
// (actioned or dismissed), audited.
func (s *Service) ReviewReport(ctx context.Context, p auth.Principal, id uuid.UUID, outcome, note string) (StaffReportDetail, error) {
	v := validate.New()
	v.Check(outcome == ReportActioned || outcome == ReportDismissed, "outcome", "Noto'g'ri qiymat")
	v.Length("note", note, 0, 500)
	if err := v.Err(); err != nil {
		return StaffReportDetail{}, err
	}
	err := database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		r, err := q.GetMessageReport(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrReportNotFound
		}
		if err != nil {
			return err
		}
		if r.Status != ReportOpen {
			return ErrWrongState
		}
		if m, err := q.GetMessage(ctx, r.MessageID); err != nil {
			return err
		} else if c, err := q.GetConversation(ctx, m.ConversationID); err != nil {
			return err
		} else if roleIn(c, p.UserID) != "" {
			return auth.ErrOwnCase
		}
		n, err := q.ReviewMessageReports(ctx, sqlc.ReviewMessageReportsParams{Status: outcome, ReviewedBy: &p.UserID, MessageID: r.MessageID})
		if err != nil {
			return err
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.MessageReportReviewed, TargetType: "message", TargetID: formatID(r.MessageID),
			Metadata: map[string]any{"report_id": r.ID, "outcome": outcome, "note": note, "reports": n}})
	})
	if err != nil {
		return StaffReportDetail{}, err
	}
	return s.StaffReport(ctx, p, id)
}

// StaffConversation shows a claim's whole chat to staff, but only once a
// dispute was opened on that claim; every opening is audited.
func (s *Service) StaffConversation(ctx context.Context, p auth.Principal, claimID uuid.UUID) (StaffConversation, error) {
	disputed, err := s.Claims.HasDispute(ctx, claimID)
	if err != nil {
		return StaffConversation{}, err
	}
	if !disputed {
		return StaffConversation{}, ErrNoDispute
	}
	c, err := s.q.GetConversationByClaim(ctx, claimID)
	if errors.Is(err, pgx.ErrNoRows) {
		return StaffConversation{}, ErrNotFound
	}
	if err != nil {
		return StaffConversation{}, err
	}
	if roleIn(c, p.UserID) != "" {
		return StaffConversation{}, auth.ErrOwnCase
	}
	rows, err := s.q.ListAllMessages(ctx, c.ID)
	if err != nil {
		return StaffConversation{}, err
	}
	if err := s.Audit.Record(ctx, s.q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ConversationStaffViewed, TargetType: "conversation", TargetID: c.ID.String(),
		Metadata: map[string]any{"claim_id": claimID, "scope": "dispute"}}); err != nil {
		return StaffConversation{}, err
	}
	out := StaffConversation{ID: c.ID, ClaimID: c.ClaimID, Status: c.Status, OwnerID: c.OwnerID, FinderID: c.FinderID, Messages: make([]StaffMessage, len(rows))}
	for i, m := range rows {
		out.Messages[i] = staffMessage(m, c)
	}
	if h, err := s.q.GetHandoverByClaim(ctx, claimID); err == nil {
		out.Handover = staffHandover(h)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return StaffConversation{}, err
	}
	return out, nil
}

// StaffStalled lists handovers the finder marked as handed over but the owner
// has not confirmed for StalledAfter. Staff cannot complete them (both sides
// must confirm); they contact the owner or the case goes to a dispute.
func (s *Service) StaffStalled(ctx context.Context) ([]StaffHandover, error) {
	rows, err := s.q.ListStalledHandovers(ctx, s.Now().Add(-StalledAfter))
	if err != nil {
		return nil, err
	}
	out := make([]StaffHandover, len(rows))
	for i, h := range rows {
		out[i] = *staffHandover(h)
	}
	return out, nil
}

// RemindStalled reminds owners once to confirm a handover they have not
// confirmed for RemindAfter. Run periodically.
func (s *Service) RemindStalled(ctx context.Context) (int, error) {
	n := 0
	err := database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		due, err := q.HandoversToRemind(ctx, s.Now().Add(-RemindAfter))
		if err != nil {
			return err
		}
		for _, h := range due {
			c, err := s.Claims.PartiesTx(ctx, q, h.ClaimID)
			if err != nil {
				return err
			}
			if err := q.SetHandoverReminded(ctx, h.ID); err != nil {
				return err
			}
			if err := s.Notifier.Create(ctx, q, c.ClaimantID, KindHandoverWait, map[string]any{"claim_id": c.ID, "listing_title": c.ListingTitle}); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}

// Stats counts chat and handover activity for the admin dashboard.
type Stats struct {
	Conversations      int `json:"conversations"`
	Messages7d         int `json:"messages_7d"`
	OpenReports        int `json:"open_reports"`
	HandoversCompleted int `json:"handovers_completed"`
	HandoversStalled   int `json:"handovers_stalled"`
}

func (s *Service) Stats(ctx context.Context) (Stats, error) {
	r, err := s.q.MessagingStats(ctx)
	return Stats{Conversations: int(r.Conversations), Messages7d: int(r.Messages7d), OpenReports: int(r.OpenReports),
		HandoversCompleted: int(r.HandoversCompleted), HandoversStalled: int(r.HandoversStalled)}, err
}
