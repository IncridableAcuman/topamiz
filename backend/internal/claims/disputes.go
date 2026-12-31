package claims

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

// Dispute statuses and outcomes.
const (
	DisputeOpen          = "open"
	DisputeInvestigating = "investigating"
	DisputeResolved      = "resolved"
	DisputeDismissed     = "dismissed"
	OutcomeUpheld        = "upheld"     // the decision stands
	OutcomeOverturned    = "overturned" // staff reverse the decision
)

// Which reasons each party may give.
var disputeReasons = map[string]map[string]bool{
	RoleClaimant: {"wrongly_rejected": true, "fraud": true, "other": true},
	RoleFinder:   {"false_claim": true, "fraud": true, "other": true},
}

// DisputeView: the description is visible to whoever wrote it and to staff;
// the other party sees the reason, progress and outcome.
type DisputeView struct {
	ID          uuid.UUID  `json:"id"`
	ClaimID     uuid.UUID  `json:"claim_id"`
	OpenerRole  string     `json:"opener_role"`
	Mine        bool       `json:"mine"`
	Reason      string     `json:"reason"`
	Description *string    `json:"description"`
	Status      string     `json:"status"`
	Outcome     *string    `json:"outcome"`
	Resolution  *string    `json:"resolution"`
	ResolvedAt  *time.Time `json:"resolved_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (s *Service) disputeView(d sqlc.Dispute, viewer *auth.Principal, role string) DisputeView {
	mine := viewer != nil && viewer.UserID == d.OpenedBy
	v := DisputeView{
		ID: d.ID, ClaimID: d.ClaimID, OpenerRole: d.OpenerRole, Mine: mine, Reason: d.Reason, Status: d.Status,
		Outcome: d.Outcome, Resolution: d.Resolution, ResolvedAt: d.ResolvedAt, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
	if mine || role == RoleStaff {
		v.Description = ptr(d.Description)
	}
	return v
}

// OpenDispute contests a decided claim (either party).
func (s *Service) OpenDispute(ctx context.Context, p auth.Principal, claimID uuid.UUID, reason, description string) (DisputeView, error) {
	c, role, err := s.load(ctx, p, claimID)
	if err != nil {
		return DisputeView{}, err
	}
	description = strings.TrimSpace(description)
	v := validate.New()
	v.Check(disputeReasons[role][reason], "reason", "Noto'g'ri qiymat")
	v.Length("description", description, 20, 2000)
	v.NoContact("description", description)
	if err := v.Err(); err != nil {
		return DisputeView{}, err
	}
	if c.Status != Approved && c.Status != Rejected {
		return DisputeView{}, ErrNotDisputable
	}
	rec, err := s.Listings.MatchRecord(ctx, c.ListingID)
	if err != nil {
		return DisputeView{}, err
	}
	fd := found{rec: rec, title: rec.Title}
	var d sqlc.Dispute
	err = database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		d, err = q.CreateDispute(ctx, sqlc.CreateDisputeParams{ClaimID: c.ID, OpenedBy: p.UserID, OpenerRole: role, Reason: reason, Description: description})
		if isUnique(err) {
			return ErrDisputeExists
		}
		if err != nil {
			return err
		}
		if err := s.event(ctx, q, c.ID, &p.UserID, role, "dispute_opened", map[string]any{"dispute_id": d.ID, "reason": reason}); err != nil {
			return err
		}
		if err := s.decided(func(h DecisionHook) error { return h.DisputeOpened(ctx, q, c.ID) }); err != nil {
			return err
		}
		other := c.FinderID
		if role == RoleFinder {
			other = c.ClaimantID
		}
		if err := s.Notifier.Create(ctx, q, other, KindDisputeOpened, map[string]any{"claim_id": c.ID, "dispute_id": d.ID, "listing_id": c.ListingID, "listing_title": fd.title}); err != nil {
			return err
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.DisputeOpened, TargetType: "dispute", TargetID: d.ID.String(),
			Metadata: map[string]any{"claim_id": c.ID, "reason": reason, "role": role}})
	})
	if err != nil {
		return DisputeView{}, err
	}
	return s.disputeView(d, &p, role), nil
}

// MyDisputes lists disputes on claims p takes part in.
func (s *Service) MyDisputes(ctx context.Context, p auth.Principal) ([]DisputeView, error) {
	rows, err := s.q.ListDisputesForUser(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	out := make([]DisputeView, len(rows))
	for i, d := range rows {
		out[i] = s.disputeView(d, &p, "")
	}
	return out, nil
}

// --------------------------------------------------------------- staff

// StaffDispute is everything an investigator needs: the dispute and the full
// claim, including answers, proof and the finder's private details.
type StaffDispute struct {
	Dispute DisputeView `json:"dispute"`
	Claim   View        `json:"claim"`
}

func (s *Service) staffDispute(ctx context.Context, d sqlc.Dispute) (StaffDispute, error) {
	c, err := s.q.GetClaim(ctx, d.ClaimID)
	if err != nil {
		return StaffDispute{}, err
	}
	cv, err := s.view(ctx, nil, c, RoleStaff)
	if err != nil {
		return StaffDispute{}, err
	}
	return StaffDispute{Dispute: s.disputeView(d, nil, RoleStaff), Claim: cv}, nil
}

func (s *Service) StaffList(ctx context.Context, status string, page int) ([]DisputeView, bool, error) {
	statuses := []string{}
	switch status {
	case "":
	case "active":
		statuses = []string{DisputeOpen, DisputeInvestigating}
	case DisputeOpen, DisputeInvestigating, DisputeResolved, DisputeDismissed:
		statuses = []string{status}
	default:
		v := validate.New()
		v.Fail("status", "Noto'g'ri qiymat")
		return nil, false, v.Err()
	}
	page = max(page, 1)
	const size = 30
	rows, err := s.q.ListDisputesByStatus(ctx, sqlc.ListDisputesByStatusParams{Statuses: statuses, Lim: size + 1, Off: int32((page - 1) * size)})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > size
	if more {
		rows = rows[:size]
	}
	out := make([]DisputeView, len(rows))
	for i, d := range rows {
		out[i] = s.disputeView(d, nil, RoleStaff)
	}
	return out, more, nil
}

// StaffGet opens a dispute for investigation. Every opening is audited
// because it reveals verification answers.
func (s *Service) StaffGet(ctx context.Context, p auth.Principal, id uuid.UUID) (StaffDispute, error) {
	d, err := s.q.GetDispute(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return StaffDispute{}, ErrDisputeNotFound
	}
	if err != nil {
		return StaffDispute{}, err
	}
	if err := s.notParty(ctx, s.q, p, d.ClaimID); err != nil {
		return StaffDispute{}, err
	}
	if err := s.Audit.Record(ctx, s.q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ClaimViewedByStaff, TargetType: "claim", TargetID: d.ClaimID.String(),
		Metadata: map[string]any{"dispute_id": d.ID}}); err != nil {
		return StaffDispute{}, err
	}
	return s.staffDispute(ctx, d)
}

// notParty refuses staff who are the claimant or the finder of the claim.
func (s *Service) notParty(ctx context.Context, q *sqlc.Queries, p auth.Principal, claimID uuid.UUID) error {
	c, err := q.GetClaim(ctx, claimID)
	if err != nil {
		return err
	}
	if c.ClaimantID == p.UserID || c.FinderID == p.UserID {
		return auth.ErrOwnCase
	}
	return nil
}

// StaffFlagged lists claims with fraud signals for review.
func (s *Service) StaffFlagged(ctx context.Context) ([]Summary, error) {
	rows, err := s.q.ListFlaggedClaims(ctx)
	if err != nil {
		return nil, err
	}
	return s.summaries(ctx, nil, rows, RoleStaff)
}

func (s *Service) staffMutate(ctx context.Context, p auth.Principal, id uuid.UUID, f func(q *sqlc.Queries, d sqlc.Dispute) (sqlc.Dispute, error)) (StaffDispute, error) {
	var d sqlc.Dispute
	err := database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		cur, err := q.GetDisputeForUpdate(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrDisputeNotFound
		}
		if err != nil {
			return err
		}
		if err := s.notParty(ctx, q, p, cur.ClaimID); err != nil {
			return err
		}
		if cur.Status != DisputeOpen && cur.Status != DisputeInvestigating {
			return ErrDisputeClosed
		}
		d, err = f(q, cur)
		return err
	})
	if err != nil {
		return StaffDispute{}, err
	}
	return s.staffDispute(ctx, d)
}

// Investigate takes a dispute on (open → investigating).
func (s *Service) Investigate(ctx context.Context, p auth.Principal, id uuid.UUID) (StaffDispute, error) {
	return s.staffMutate(ctx, p, id, func(q *sqlc.Queries, d sqlc.Dispute) (sqlc.Dispute, error) {
		d, err := q.UpdateDispute(ctx, sqlc.UpdateDisputeParams{ID: d.ID, Status: DisputeInvestigating, AssigneeID: &p.UserID})
		if err != nil {
			return d, err
		}
		if err := s.event(ctx, q, d.ClaimID, &p.UserID, RoleStaff, "dispute_investigating", map[string]any{"dispute_id": d.ID}); err != nil {
			return d, err
		}
		return d, s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.DisputeInvestigating, TargetType: "dispute", TargetID: d.ID.String()})
	})
}

// Resolve closes a dispute: "upheld" keeps the decision, "overturned"
// reverses it (approved ↔ rejected), "dismissed" closes it without review
// of the merits (e.g. abusive or duplicate).
func (s *Service) Resolve(ctx context.Context, p auth.Principal, id uuid.UUID, outcome, resolution string) (StaffDispute, error) {
	resolution = strings.TrimSpace(resolution)
	v := validate.New()
	v.Check(outcome == OutcomeUpheld || outcome == OutcomeOverturned || outcome == DisputeDismissed, "outcome", "Noto'g'ri qiymat")
	v.Length("resolution", resolution, 10, 2000)
	if err := v.Err(); err != nil {
		return StaffDispute{}, err
	}
	var notify []uuid.UUID
	var title string
	out, err := s.staffMutate(ctx, p, id, func(q *sqlc.Queries, d sqlc.Dispute) (sqlc.Dispute, error) {
		c, err := q.GetClaimForUpdate(ctx, d.ClaimID)
		if err != nil {
			return d, err
		}
		rec, err := s.Listings.MatchRecord(ctx, c.ListingID)
		if err != nil {
			return d, err
		}
		fd := found{rec: rec, title: rec.Title}
		title = fd.title
		if outcome == OutcomeOverturned {
			switch c.Status {
			case Approved:
				if _, err := s.reject(ctx, q, c, fd, &p.UserID, RoleStaff, "other", "Nizo natijasida bekor qilindi"); err != nil {
					return d, err
				}
				if err := s.decided(func(h DecisionHook) error { return h.ClaimReversed(ctx, q, c.ID) }); err != nil {
					return d, err
				}
			case Rejected:
				if _, _, err := s.approve(ctx, q, c, fd, &p.UserID, RoleStaff, ""); err != nil {
					return d, err
				}
			default:
				return d, ErrWrongState
			}
		}
		now := s.Now()
		status, oc := DisputeResolved, &outcome
		if outcome == DisputeDismissed {
			status, oc = DisputeDismissed, nil
		}
		d, err = q.UpdateDispute(ctx, sqlc.UpdateDisputeParams{ID: d.ID, Status: status, Outcome: oc, Resolution: &resolution,
			AssigneeID: d.AssigneeID, ResolvedBy: &p.UserID, ResolvedAt: &now})
		if err != nil {
			return d, err
		}
		if err := s.event(ctx, q, c.ID, &p.UserID, RoleStaff, "dispute_resolved", map[string]any{"dispute_id": d.ID, "outcome": outcome}); err != nil {
			return d, err
		}
		if !(outcome == OutcomeOverturned && c.Status == Approved) {
			if err := s.decided(func(h DecisionHook) error { return h.DisputeClosed(ctx, q, c.ID) }); err != nil {
				return d, err
			}
		}
		notify = []uuid.UUID{c.ClaimantID, c.FinderID}
		for _, to := range notify {
			if err := s.Notifier.Create(ctx, q, to, KindDisputeResolved, map[string]any{"claim_id": c.ID, "dispute_id": d.ID, "listing_id": c.ListingID, "listing_title": title, "outcome": outcome}); err != nil {
				return d, err
			}
		}
		return d, s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.DisputeResolved, TargetType: "dispute", TargetID: d.ID.String(),
			Metadata: map[string]any{"claim_id": c.ID, "outcome": outcome, "claim_status_before": c.Status}})
	})
	return out, err
}
