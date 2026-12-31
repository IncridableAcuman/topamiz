// Package messaging is the private chat between the owner and the finder of
// an approved claim (business rule 1: contacts are never exchanged, people
// talk only here) and the handover of the item with a one-time code
// (business rule 10: both sides confirm).
package messaging

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/claims"
	"github.com/topamiz/topamiz/backend/internal/listings"
	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/contactguard"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
	"github.com/topamiz/topamiz/backend/internal/platform/realtime"
	"github.com/topamiz/topamiz/backend/internal/platform/secretbox"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
	"github.com/topamiz/topamiz/backend/internal/users"
)

// Conversation statuses.
const (
	Open   = "open"
	Closed = "closed"
)

// Roles.
const (
	RoleOwner  = "owner"  // the claimant: gets the item back
	RoleFinder = "finder" // hands it over
)

// Message kinds and the keys of system messages (translated by the client).
const (
	KindText   = "text"
	KindSystem = "system"

	SysOpened     = "chat.opened"
	SysClosed     = "chat.closed"
	SysHandedOver = "handover.handed_over"
	SysCompleted  = "handover.completed"
)

// Notification kinds.
const (
	KindMessage            = "message.new"
	KindHandoverHandedOver = "handover.handed_over"
	KindHandoverCompleted  = "handover.completed"
	KindHandoverCodeLocked = "handover.code_locked"
)

const (
	MaxBody       = 2000
	pageSize      = 30
	messagesLimit = 50
	maxLimit      = 100
	perMinute     = 20  // messages per user
	perDay        = 400 // messages per user
)

var reportReasons = map[string]bool{"spam": true, "abuse": true, "scam": true, "off_platform": true, "other": true}

type Claims interface {
	Parties(ctx context.Context, id uuid.UUID) (claims.Parties, error)
	PartiesTx(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (claims.Parties, error)
	HasDispute(ctx context.Context, claimID uuid.UUID) (bool, error)
}

type Rewards interface {
	AgreementStatus(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) (string, error)
}

type Listings interface {
	Views(ctx context.Context, viewer *auth.Principal, ids []uuid.UUID) (map[uuid.UUID]listings.Listing, error)
	CloseReturned(ctx context.Context, q *sqlc.Queries, ids []uuid.UUID) error
}

type Profiles interface {
	PublicProfiles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]users.PublicProfile, error)
}

type Notifier interface {
	Create(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, kind string, data any) error
}

type Deps struct {
	Pool     *pgxpool.Pool
	Box      *secretbox.Box // handover codes at rest
	Claims   Claims
	Rewards  Rewards
	Listings Listings
	Profiles Profiles
	Notifier Notifier
	Limits   ratelimit.Store
	Audit    *audit.Recorder
	Log      *slog.Logger
	Now      func() time.Time
}

type Service struct {
	Deps
	q *sqlc.Queries
}

func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &Service{Deps: d, q: sqlc.New(d.Pool)}
}

func roleIn(c sqlc.Conversation, user uuid.UUID) string {
	switch user {
	case c.OwnerID:
		return RoleOwner
	case c.FinderID:
		return RoleFinder
	}
	return ""
}

func otherParty(c sqlc.Conversation, role string) uuid.UUID {
	if role == RoleOwner {
		return c.FinderID
	}
	return c.OwnerID
}

func parties(c sqlc.Conversation) []uuid.UUID { return []uuid.UUID{c.OwnerID, c.FinderID} }

// access returns a conversation p takes part in; anyone else gets ErrNotFound.
func (s *Service) access(ctx context.Context, p auth.Principal, id uuid.UUID) (sqlc.Conversation, string, error) {
	c, err := s.q.GetConversation(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, "", ErrNotFound
	}
	if err != nil {
		return c, "", err
	}
	role := roleIn(c, p.UserID)
	if role == "" {
		return c, "", ErrNotFound
	}
	return c, role, nil
}

// ------------------------------------------------------------ conversations

func (s *Service) List(ctx context.Context, p auth.Principal, page int) (Page, error) {
	page = max(page, 1)
	rows, err := s.q.ListConversationsForUser(ctx, sqlc.ListConversationsForUserParams{UserID: p.UserID, Lim: pageSize + 1, Off: int32((page - 1) * pageSize)})
	if err != nil {
		return Page{}, err
	}
	more := len(rows) > pageSize
	if more {
		rows = rows[:pageSize]
	}
	items, err := s.views(ctx, p, rows)
	if err != nil {
		return Page{}, err
	}
	return Page{Items: items, Page: page, HasMore: more}, nil
}

func (s *Service) Get(ctx context.Context, p auth.Principal, id uuid.UUID) (ConversationView, error) {
	c, _, err := s.access(ctx, p, id)
	if err != nil {
		return ConversationView{}, err
	}
	return s.one(ctx, p, c)
}

// ByClaim returns the conversation of a claim p takes part in.
func (s *Service) ByClaim(ctx context.Context, p auth.Principal, claimID uuid.UUID) (ConversationView, error) {
	c, err := s.q.GetConversationByClaim(ctx, claimID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ConversationView{}, ErrNotFound
	}
	if err != nil {
		return ConversationView{}, err
	}
	if roleIn(c, p.UserID) == "" {
		return ConversationView{}, ErrNotFound
	}
	return s.one(ctx, p, c)
}

func (s *Service) one(ctx context.Context, p auth.Principal, c sqlc.Conversation) (ConversationView, error) {
	vs, err := s.views(ctx, p, []sqlc.Conversation{c})
	if err != nil {
		return ConversationView{}, err
	}
	v := vs[0]
	h, err := s.q.GetHandoverByClaim(ctx, c.ClaimID)
	switch {
	case err == nil:
		v.HandoverStatus = h.Status
	case !errors.Is(err, pgx.ErrNoRows):
		return v, err
	}
	return v, nil
}

func (s *Service) Unread(ctx context.Context, p auth.Principal) (int, error) {
	n, err := s.q.CountUnreadMessages(ctx, p.UserID)
	return int(n), err
}

// ----------------------------------------------------------------- messages

// Messages pages through a conversation: before > 0 loads older messages,
// after > 0 loads newer ones (catching up after a realtime event); neither
// loads the latest page. Items are oldest first.
func (s *Service) Messages(ctx context.Context, p auth.Principal, id uuid.UUID, before, after int64, limit int) (MessagePage, error) {
	c, _, err := s.access(ctx, p, id)
	if err != nil {
		return MessagePage{}, err
	}
	if limit <= 0 || limit > maxLimit {
		limit = messagesLimit
	}
	var rows []sqlc.Message
	if after > 0 {
		rows, err = s.q.ListMessagesAfter(ctx, sqlc.ListMessagesAfterParams{ConversationID: c.ID, After: after, Lim: int32(limit + 1)})
	} else {
		rows, err = s.q.ListMessagesBefore(ctx, sqlc.ListMessagesBeforeParams{ConversationID: c.ID, Before: max(before, 0), Lim: int32(limit + 1)})
	}
	if err != nil {
		return MessagePage{}, err
	}
	more := len(rows) > limit
	if more {
		rows = rows[:limit]
	}
	if after <= 0 { // newest first from the query
		for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
			rows[i], rows[j] = rows[j], rows[i]
		}
	}
	out := MessagePage{Items: make([]MessageView, len(rows)), HasMore: more}
	for i, m := range rows {
		out.Items[i] = messageView(m, c, p.UserID)
	}
	return out, nil
}

// Send posts a text message. clientID (chosen by the client) makes retries
// safe: the same clientID returns the stored message instead of a copy.
func (s *Service) Send(ctx context.Context, p auth.Principal, id uuid.UUID, body string, clientID *uuid.UUID) (MessageView, bool, error) {
	c, role, err := s.access(ctx, p, id)
	if err != nil {
		return MessageView{}, false, err
	}
	body = strings.TrimSpace(body)
	v := validate.New()
	v.Required("body", body)
	v.Length("body", body, 0, MaxBody)
	v.NoContact("body", body)
	if err := v.Err(); err != nil {
		return MessageView{}, false, err
	}
	// Links, handles and emails are delivered, but both people see a warning
	// and moderators get the message in their queue (never blocked).
	var flag *string
	if k := contactguard.FindExternal(body); k != "" {
		flag = &k
	}
	if clientID != nil {
		m, err := s.q.GetMessageByClientID(ctx, sqlc.GetMessageByClientIDParams{ConversationID: c.ID, SenderID: &p.UserID, ClientID: clientID})
		if err == nil {
			return messageView(m, c, p.UserID), false, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return MessageView{}, false, err
		}
	}
	if c.Status != Open {
		return MessageView{}, false, ErrClosed
	}
	if err := s.limit(ctx, p.UserID); err != nil {
		return MessageView{}, false, err
	}
	var m sqlc.Message
	created := true
	err = database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		c, err := q.GetConversationForUpdate(ctx, c.ID)
		if err != nil {
			return err
		}
		if c.Status != Open {
			return ErrClosed
		}
		to := otherParty(c, role)
		unread, err := q.CountUnreadInConversation(ctx, sqlc.CountUnreadInConversationParams{UserID: to, ID: c.ID})
		if err != nil {
			return err
		}
		m, err = q.InsertMessage(ctx, sqlc.InsertMessageParams{ConversationID: c.ID, SenderID: &p.UserID, Kind: KindText, Body: body, ClientID: clientID, ContactFlag: flag})
		if errors.Is(err, pgx.ErrNoRows) { // a concurrent retry stored it first
			created = false
			m, err = q.GetMessageByClientID(ctx, sqlc.GetMessageByClientIDParams{ConversationID: c.ID, SenderID: &p.UserID, ClientID: clientID})
			return err
		}
		if err != nil {
			return err
		}
		if err := s.posted(ctx, q, c, m); err != nil {
			return err
		}
		if flag != nil {
			if err := q.FlagMessage(ctx, sqlc.FlagMessageParams{MessageID: m.ID, Note: optional("auto: " + *flag)}); err != nil {
				return err
			}
		}
		// The sender has seen their own message.
		if _, err := q.MarkConversationRead(ctx, sqlc.MarkConversationReadParams{UserID: p.UserID, MessageID: m.ID, ID: c.ID}); err != nil {
			return err
		}
		// One notification per unread streak, not one per message.
		if unread == 0 {
			title, err := s.listingTitle(ctx, c.ListingID)
			if err != nil {
				return err
			}
			return s.Notifier.Create(ctx, q, to, KindMessage, map[string]any{"conversation_id": c.ID, "claim_id": c.ClaimID, "listing_title": title})
		}
		return nil
	})
	if err != nil {
		return MessageView{}, false, err
	}
	return messageView(m, c, p.UserID), created, nil
}

func (s *Service) limit(ctx context.Context, user uuid.UUID) error {
	for _, l := range []struct {
		key    string
		max    int64
		window time.Duration
	}{{"msg:m:", perMinute, time.Minute}, {"msg:d:", perDay, 24 * time.Hour}} {
		n, _, err := s.Limits.Hit(ctx, l.key+user.String(), l.window)
		if err != nil {
			return err
		}
		if n > l.max {
			return ErrTooManyMessages
		}
	}
	return nil
}

// posted bumps the conversation and tells both sides about message m.
func (s *Service) posted(ctx context.Context, q *sqlc.Queries, c sqlc.Conversation, m sqlc.Message) error {
	if err := q.TouchConversation(ctx, c.ID); err != nil {
		return err
	}
	return realtime.Publish(ctx, q, parties(c), realtime.TypeMessage, map[string]any{"conversation_id": c.ID, "message_id": m.ID})
}

// system adds a system message (key is translated by the client).
func (s *Service) system(ctx context.Context, q *sqlc.Queries, c sqlc.Conversation, key string) error {
	m, err := q.InsertMessage(ctx, sqlc.InsertMessageParams{ConversationID: c.ID, Kind: KindSystem, Body: key})
	if err != nil {
		return err
	}
	return s.posted(ctx, q, c, m)
}

func (s *Service) listingTitle(ctx context.Context, id uuid.UUID) (string, error) {
	ls, err := s.Listings.Views(ctx, nil, []uuid.UUID{id})
	if err != nil {
		return "", err
	}
	return ls[id].Title, nil
}

// MarkRead moves p's read marker up to messageID.
func (s *Service) MarkRead(ctx context.Context, p auth.Principal, id uuid.UUID, messageID int64) error {
	c, role, err := s.access(ctx, p, id)
	if err != nil {
		return err
	}
	if messageID <= 0 {
		return nil
	}
	return database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		before := c.OwnerReadID
		if role == RoleFinder {
			before = c.FinderReadID
		}
		c, err := q.MarkConversationRead(ctx, sqlc.MarkConversationReadParams{UserID: p.UserID, MessageID: messageID, ID: c.ID})
		if err != nil {
			return err
		}
		after := c.OwnerReadID
		if role == RoleFinder {
			after = c.FinderReadID
		}
		if after == before {
			return nil
		}
		return realtime.Publish(ctx, q, parties(c), realtime.TypeRead, map[string]any{"conversation_id": c.ID, "role": role, "message_id": after})
	})
}

// Report flags the other party's message for moderators. Reporting the
// same message twice is accepted once.
func (s *Service) Report(ctx context.Context, p auth.Principal, messageID int64, reason, note string) error {
	v := validate.New()
	v.Check(reportReasons[reason], "reason", "Noto'g'ri qiymat")
	v.Length("note", note, 0, 500)
	if err := v.Err(); err != nil {
		return err
	}
	m, err := s.q.GetMessage(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMessageNotFound
	}
	if err != nil {
		return err
	}
	c, _, err := s.access(ctx, p, m.ConversationID)
	if errors.Is(err, ErrNotFound) {
		return ErrMessageNotFound
	}
	if err != nil {
		return err
	}
	if m.Kind != KindText || m.SenderID == nil || *m.SenderID == p.UserID {
		return ErrOwnMessage
	}
	return database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		n, err := q.CreateMessageReport(ctx, sqlc.CreateMessageReportParams{MessageID: m.ID, ReporterID: &p.UserID, Reason: reason, Note: optional(note)})
		if err != nil || n == 0 {
			return err
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.MessageReported, TargetType: "message", TargetID: formatID(m.ID),
			Metadata: map[string]any{"conversation_id": c.ID, "claim_id": c.ClaimID, "reason": reason}})
	})
}

func optional(s string) *string {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}
	return &s
}
