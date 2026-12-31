package messaging

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/claims"
	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/realtime"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

// Handover statuses ("none" only in views).
const (
	HandoverNone       = "none"
	HandoverPending    = "pending"
	HandoverHandedOver = "handed_over"
	HandoverCompleted  = "completed"
	HandoverCancelled  = "cancelled"
)

const (
	CodeDigits   = 6
	CodeTTL      = 72 * time.Hour
	MaxAttempts  = 5  // wrong entries before the code is locked
	codesPerDay  = 10 // new codes an owner may issue per claim
	unsettledAgr = "negotiating"
	unsettledPay = "agreed"
)

type HandoverActions struct {
	IssueCode bool `json:"issue_code"`
	Verify    bool `json:"verify"`
	Confirm   bool `json:"confirm"`
}

// HandoverView is one party's view. The code is shown only to the owner:
// the owner tells it to the finder at the meeting, which proves the person
// receiving the item is the verified owner.
type HandoverView struct {
	ClaimID       uuid.UUID       `json:"claim_id"`
	Role          string          `json:"role"`
	Status        string          `json:"status"`
	Code          *string         `json:"code,omitempty"`
	CodeExpiresAt *time.Time      `json:"code_expires_at"`
	CodeIssued    bool            `json:"code_issued"`
	AttemptsLeft  int             `json:"attempts_left"`
	Locked        bool            `json:"locked"`
	HandedOverAt  *time.Time      `json:"handed_over_at"`
	CompletedAt   *time.Time      `json:"completed_at"`
	RewardStatus  string          `json:"reward_status"`
	Blocked       *string         `json:"blocked"` // why the finder cannot hand over yet
	Can           HandoverActions `json:"can"`
}

func (s *Service) handoverAccess(ctx context.Context, p auth.Principal, claimID uuid.UUID) (claims.Parties, string, error) {
	c, err := s.Claims.Parties(ctx, claimID)
	if errors.Is(err, claims.ErrNotFound) {
		return c, "", ErrHandoverNotFound
	}
	if err != nil {
		return c, "", err
	}
	switch p.UserID {
	case c.ClaimantID:
		return c, RoleOwner, nil
	case c.FinderID:
		return c, RoleFinder, nil
	}
	return c, "", ErrHandoverNotFound
}

func (s *Service) Handover(ctx context.Context, p auth.Principal, claimID uuid.UUID) (HandoverView, error) {
	c, role, err := s.handoverAccess(ctx, p, claimID)
	if err != nil {
		return HandoverView{}, err
	}
	return s.handoverView(ctx, c, role)
}

func (s *Service) handoverView(ctx context.Context, c claims.Parties, role string) (HandoverView, error) {
	v := HandoverView{ClaimID: c.ID, Role: role, Status: HandoverNone, AttemptsLeft: MaxAttempts}
	reward, err := s.Rewards.AgreementStatus(ctx, nil, c.ID)
	if err != nil {
		return v, err
	}
	v.RewardStatus = reward
	approved := c.Status == claims.Approved
	if reward == unsettledAgr || reward == unsettledPay {
		b := "reward_unsettled"
		v.Blocked = &b
	}
	h, err := s.q.GetHandoverByClaim(ctx, c.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return v, err
	}
	if err == nil {
		v.Status, v.HandedOverAt, v.CompletedAt = h.Status, h.HandedOverAt, h.CompletedAt
		v.AttemptsLeft = max(MaxAttempts-int(h.FailedAttempts), 0)
		v.Locked = h.Status == HandoverPending && v.AttemptsLeft == 0
		live := h.Status == HandoverPending && h.CodeEnc != nil && h.CodeExpiresAt != nil && h.CodeExpiresAt.After(s.Now())
		v.CodeIssued = live && !v.Locked
		if v.CodeIssued {
			v.CodeExpiresAt = h.CodeExpiresAt
		}
		if role == RoleOwner && v.CodeIssued {
			code, err := s.Box.Open(h.CodeEnc, codeAD(h.ID))
			if err != nil {
				return v, err
			}
			v.Code = &code
		}
	}
	open := v.Status == HandoverNone || v.Status == HandoverPending || v.Status == HandoverCancelled
	v.Can = HandoverActions{
		IssueCode: approved && role == RoleOwner && open,
		Verify:    approved && role == RoleFinder && v.CodeIssued && v.Blocked == nil,
		Confirm:   approved && role == RoleOwner && v.Status == HandoverHandedOver,
	}
	return v, nil
}

// CodeAD binds a handover code ciphertext to its handover (exported for key rotation).
func CodeAD(id uuid.UUID) []byte { return []byte("handover:" + id.String()) }

func codeAD(id uuid.UUID) []byte { return CodeAD(id) }

func newCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*d", CodeDigits, n.Int64()), nil
}

// handoverTx locks (creating if asked) the claim's handover and runs f.
func (s *Service) handoverTx(ctx context.Context, p auth.Principal, claimID uuid.UUID, want string, create bool,
	f func(q *sqlc.Queries, c claims.Parties, h sqlc.Handover) error) (claims.Parties, string, error) {
	c, role, err := s.handoverAccess(ctx, p, claimID)
	if err != nil {
		return c, role, err
	}
	if role != want {
		return c, role, ErrHandoverNotFound
	}
	if c.Status != claims.Approved {
		return c, role, ErrNotApproved
	}
	err = database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		if err := claims.LockApproved(ctx, q, c.ID); err != nil {
			return err
		}
		if create {
			if _, err := q.CreateHandover(ctx, sqlc.CreateHandoverParams{ClaimID: c.ID, OwnerID: c.ClaimantID, FinderID: c.FinderID}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		h, err := q.GetHandoverByClaimForUpdate(ctx, c.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoCode
		}
		if err != nil {
			return err
		}
		return f(q, c, h)
	})
	return c, role, err
}

func (s *Service) handoverChanged(ctx context.Context, q *sqlc.Queries, c claims.Parties) error {
	return realtime.Publish(ctx, q, []uuid.UUID{c.ClaimantID, c.FinderID}, realtime.TypeHandover, map[string]any{"claim_id": c.ID})
}

// IssueCode gives the owner a new one-time code; an earlier code stops working.
func (s *Service) IssueCode(ctx context.Context, p auth.Principal, claimID uuid.UUID) (HandoverView, error) {
	n, _, err := s.Limits.Hit(ctx, "handover-code:"+claimID.String(), 24*time.Hour)
	if err != nil {
		return HandoverView{}, err
	}
	if n > codesPerDay {
		return HandoverView{}, ErrTooManyCodes
	}
	c, role, err := s.handoverTx(ctx, p, claimID, RoleOwner, true, func(q *sqlc.Queries, c claims.Parties, h sqlc.Handover) error {
		if h.Status != HandoverPending && h.Status != HandoverCancelled {
			return ErrWrongState
		}
		code, err := newCode()
		if err != nil {
			return err
		}
		sealed, err := s.Box.Seal(code, codeAD(h.ID))
		if err != nil {
			return err
		}
		exp := s.Now().Add(CodeTTL)
		if _, err := q.SetHandoverCode(ctx, sqlc.SetHandoverCodeParams{ID: h.ID, CodeEnc: sealed, CodeExpiresAt: &exp}); err != nil {
			return err
		}
		if err := s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.HandoverCodeIssued, TargetType: "handover", TargetID: h.ID.String(),
			Metadata: map[string]any{"claim_id": c.ID}}); err != nil {
			return err
		}
		return s.handoverChanged(ctx, q, c)
	})
	if err != nil {
		return HandoverView{}, err
	}
	return s.handoverView(ctx, c, role)
}

// normalizeCode accepts "123 456" or "123-456".
func normalizeCode(code string) string {
	return strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' {
			return -1
		}
		return r
	}, code)
}

// Verify: the finder enters the code the owner tells them. This is the
// finder's confirmation that the item was handed over to the owner.
func (s *Service) Verify(ctx context.Context, p auth.Principal, claimID uuid.UUID, code string) (HandoverView, error) {
	code = normalizeCode(code)
	v := validate.New()
	ok := len(code) == CodeDigits
	for _, r := range code {
		ok = ok && r >= '0' && r <= '9'
	}
	v.Check(ok, "code", "Kod 6 ta raqamdan iborat")
	if err := v.Err(); err != nil {
		return HandoverView{}, err
	}
	wrong := false
	c, role, err := s.handoverTx(ctx, p, claimID, RoleFinder, false, func(q *sqlc.Queries, c claims.Parties, h sqlc.Handover) error {
		if h.Status != HandoverPending {
			return ErrWrongState
		}
		if h.CodeEnc == nil {
			return ErrNoCode
		}
		if int(h.FailedAttempts) >= MaxAttempts {
			return ErrCodeLocked
		}
		if h.CodeExpiresAt == nil || !h.CodeExpiresAt.After(s.Now()) {
			return ErrCodeExpired
		}
		reward, err := s.Rewards.AgreementStatus(ctx, q, c.ID)
		if err != nil {
			return err
		}
		if reward == unsettledAgr || reward == unsettledPay {
			return ErrRewardUnsettled
		}
		want, err := s.Box.Open(h.CodeEnc, codeAD(h.ID))
		if err != nil {
			return err
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(code)) != 1 {
			// Commit the failed attempt; the error is returned after the tx.
			wrong = true
			h, err := q.HandoverFailedAttempt(ctx, h.ID)
			if err != nil {
				return err
			}
			if err := s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.HandoverCodeFailed, TargetType: "handover", TargetID: h.ID.String(),
				Metadata: map[string]any{"claim_id": c.ID, "attempts": h.FailedAttempts}}); err != nil {
				return err
			}
			if int(h.FailedAttempts) >= MaxAttempts {
				if err := s.Notifier.Create(ctx, q, c.ClaimantID, KindHandoverCodeLocked, map[string]any{"claim_id": c.ID, "listing_title": c.ListingTitle}); err != nil {
					return err
				}
			}
			return s.handoverChanged(ctx, q, c)
		}
		if _, err := q.SetHandoverHandedOver(ctx, h.ID); err != nil {
			return err
		}
		if err := s.chatEvent(ctx, q, c.ID, SysHandedOver); err != nil {
			return err
		}
		if err := s.Notifier.Create(ctx, q, c.ClaimantID, KindHandoverHandedOver, map[string]any{"claim_id": c.ID, "listing_title": c.ListingTitle}); err != nil {
			return err
		}
		if err := s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.HandoverHandedOver, TargetType: "handover", TargetID: h.ID.String(),
			Metadata: map[string]any{"claim_id": c.ID, "reward_status": reward}}); err != nil {
			return err
		}
		return s.handoverChanged(ctx, q, c)
	})
	if err != nil {
		return HandoverView{}, err
	}
	if wrong {
		return HandoverView{}, ErrWrongCode
	}
	return s.handoverView(ctx, c, role)
}

// Confirm: the owner confirms receiving the item. The handover is complete
// and the listings are closed as returned.
func (s *Service) Confirm(ctx context.Context, p auth.Principal, claimID uuid.UUID) (HandoverView, error) {
	c, role, err := s.handoverTx(ctx, p, claimID, RoleOwner, false, func(q *sqlc.Queries, c claims.Parties, h sqlc.Handover) error {
		if h.Status != HandoverHandedOver {
			return ErrWrongState
		}
		if _, err := q.SetHandoverCompleted(ctx, h.ID); err != nil {
			return err
		}
		ids := []uuid.UUID{c.ListingID}
		if c.LostListingID != nil {
			ids = append(ids, *c.LostListingID)
		}
		if err := s.Listings.CloseReturned(ctx, q, ids); err != nil {
			return err
		}
		if err := s.chatEvent(ctx, q, c.ID, SysCompleted); err != nil {
			return err
		}
		if err := s.Notifier.Create(ctx, q, c.FinderID, KindHandoverCompleted, map[string]any{"claim_id": c.ID, "listing_title": c.ListingTitle}); err != nil {
			return err
		}
		if err := s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.HandoverCompleted, TargetType: "handover", TargetID: h.ID.String(),
			Metadata: map[string]any{"claim_id": c.ID, "closed_listings": ids}}); err != nil {
			return err
		}
		return s.handoverChanged(ctx, q, c)
	})
	if err != nil {
		return HandoverView{}, err
	}
	return s.handoverView(ctx, c, role)
}

// chatEvent adds a system message to the claim's conversation, if any.
func (s *Service) chatEvent(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID, key string) error {
	conv, err := q.GetConversationByClaim(ctx, claimID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.system(ctx, q, conv, key)
}
