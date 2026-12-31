package claims

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/listings"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/users"
)

func jsonb(m map[string]any) ([]byte, error) {
	if m == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(m)
}

// QA is one verification question and, once given, its answer.
type QA struct {
	Position   int16      `json:"position"`
	Round      int16      `json:"round"` // 0 = the listing's questions, 1–3 = follow-ups
	Question   string     `json:"question"`
	Answer     *string    `json:"answer"`
	AskedAt    time.Time  `json:"asked_at"`
	AnsweredAt *time.Time `json:"answered_at"`
}

// Event is one step of the claim history. Staff are never named.
type Event struct {
	Kind      string          `json:"kind"`
	ActorRole string          `json:"actor_role"`
	Data      json.RawMessage `json:"data"`
	CreatedAt time.Time       `json:"created_at"`
}

type Actions struct {
	Approve bool `json:"approve"`
	Reject  bool `json:"reject"`
	Ask     bool `json:"ask"`
	Answer  bool `json:"answer"`
	Cancel  bool `json:"cancel"`
	Dispute bool `json:"dispute"`
}

// View is a claim as seen by one of its two parties. Answers and proof are
// private to the claimant, the finder and investigating staff; fraud flags
// are shown to the finder and staff only.
type View struct {
	ID             uuid.UUID            `json:"id"`
	Status         string               `json:"status"`
	Role           string               `json:"role"` // the viewer's: claimant | finder | staff
	Listing        *listings.Listing    `json:"listing"`
	LostListing    *listings.Listing    `json:"lost_listing"`
	Claimant       *users.PublicProfile `json:"claimant"`
	Questions      []QA                 `json:"questions"`
	Proof          string               `json:"proof"`
	Flags          []string             `json:"flags"`
	MatchID        *uuid.UUID           `json:"match_id"`
	MatchScore     *int                 `json:"match_score"`
	DecisionReason *string              `json:"decision_reason"`
	DecisionNote   *string              `json:"decision_note"`
	DecidedAt      *time.Time           `json:"decided_at"`
	ExpiresAt      *time.Time           `json:"expires_at"` // while open
	Events         []Event              `json:"events"`
	Disputes       []DisputeView        `json:"disputes"`
	Can            Actions              `json:"can"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
}

// Summary is a claim in a list.
type Summary struct {
	ID          uuid.UUID            `json:"id"`
	Status      string               `json:"status"`
	Role        string               `json:"role"`
	Listing     *listings.Listing    `json:"listing"`
	Claimant    *users.PublicProfile `json:"claimant"`
	Flags       []string             `json:"flags"`
	OpenDispute bool                 `json:"open_dispute"`
	ExpiresAt   *time.Time           `json:"expires_at"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

func isOpen(status string) bool { return status == Pending || status == InfoRequested }

func ptr[T any](v T) *T { return &v }

func (s *Service) view(ctx context.Context, viewer *auth.Principal, c sqlc.Claim, role string) (View, error) {
	ids := []uuid.UUID{c.ListingID}
	if c.LostListingID != nil {
		ids = append(ids, *c.LostListingID)
	}
	var ls map[uuid.UUID]listings.Listing
	var err error
	if role == RoleStaff {
		ls, err = s.Listings.StaffViews(ctx, ids)
	} else {
		ls, err = s.Listings.Views(ctx, viewer, ids)
	}
	if err != nil {
		return View{}, err
	}
	profs, err := s.Profiles.PublicProfiles(ctx, []uuid.UUID{c.ClaimantID})
	if err != nil {
		return View{}, err
	}
	answers, err := s.q.ListClaimAnswers(ctx, c.ID)
	if err != nil {
		return View{}, err
	}
	events, err := s.q.ListClaimEvents(ctx, c.ID)
	if err != nil {
		return View{}, err
	}
	disputes, err := s.q.ListDisputesForClaim(ctx, c.ID)
	if err != nil {
		return View{}, err
	}

	v := View{
		ID: c.ID, Status: c.Status, Role: role, Proof: s.open(c.ProofEnc, proofAD(c.ID)), Flags: []string{},
		MatchID: c.MatchID, DecisionReason: c.DecisionReason, DecisionNote: c.DecisionNote, DecidedAt: c.DecidedAt,
		Questions: []QA{}, Events: []Event{}, Disputes: []DisputeView{}, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
	if l, ok := ls[c.ListingID]; ok {
		v.Listing = &l
	}
	if c.LostListingID != nil {
		if l, ok := ls[*c.LostListingID]; ok {
			v.LostListing = &l
		}
		if sc, _, ok, err := s.Matches.PairScore(ctx, *c.LostListingID, c.ListingID); err == nil && ok {
			v.MatchScore = &sc
		}
	}
	if pr, ok := profs[c.ClaimantID]; ok {
		v.Claimant = &pr
	}
	if role != RoleClaimant {
		v.Flags = append(v.Flags, c.Flags...)
	}
	if isOpen(c.Status) {
		v.ExpiresAt = &c.ExpiresAt
	}
	unanswered, round := 0, int16(0)
	for _, a := range answers {
		qa := QA{Position: a.Position, Round: a.Round, Question: a.Question, AskedAt: a.AskedAt, AnsweredAt: a.AnsweredAt}
		if a.AnswerEnc != nil {
			qa.Answer = ptr(s.open(a.AnswerEnc, answerAD(c.ID, a.Position)))
		} else {
			unanswered++
		}
		round = max(round, a.Round)
		v.Questions = append(v.Questions, qa)
	}
	for _, e := range events {
		v.Events = append(v.Events, Event{Kind: e.Kind, ActorRole: e.ActorRole, Data: e.Data, CreatedAt: e.CreatedAt})
	}
	openDispute := false
	for _, d := range disputes {
		v.Disputes = append(v.Disputes, s.disputeView(d, viewer, role))
		openDispute = openDispute || d.Status == DisputeOpen || d.Status == DisputeInvestigating
	}
	switch role {
	case RoleFinder:
		v.Can = Actions{Approve: isOpen(c.Status), Reject: isOpen(c.Status), Ask: c.Status == Pending && round < maxFollowUps}
	case RoleClaimant:
		v.Can = Actions{Answer: c.Status == InfoRequested && unanswered > 0, Cancel: isOpen(c.Status)}
	}
	if role != RoleStaff {
		v.Can.Dispute = (c.Status == Approved || c.Status == Rejected) && !openDispute
	}
	return v, nil
}

func (s *Service) summaries(ctx context.Context, viewer *auth.Principal, rows []sqlc.Claim, role string) ([]Summary, error) {
	out := []Summary{}
	if len(rows) == 0 {
		return out, nil
	}
	lids, uids := []uuid.UUID{}, []uuid.UUID{}
	for _, c := range rows {
		lids = append(lids, c.ListingID)
		uids = append(uids, c.ClaimantID)
	}
	var ls map[uuid.UUID]listings.Listing
	var err error
	if role == RoleStaff {
		ls, err = s.Listings.StaffViews(ctx, lids)
	} else {
		ls, err = s.Listings.Views(ctx, viewer, lids)
	}
	if err != nil {
		return nil, err
	}
	profs, err := s.Profiles.PublicProfiles(ctx, uids)
	if err != nil {
		return nil, err
	}
	for _, c := range rows {
		sm := Summary{ID: c.ID, Status: c.Status, Role: role, Flags: []string{}, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}
		if viewer != nil && role != RoleStaff {
			sm.Role = RoleClaimant
			if c.FinderID == viewer.UserID {
				sm.Role = RoleFinder
			}
		}
		if l, ok := ls[c.ListingID]; ok {
			sm.Listing = &l
		}
		if pr, ok := profs[c.ClaimantID]; ok {
			sm.Claimant = &pr
		}
		if sm.Role != RoleClaimant {
			sm.Flags = append(sm.Flags, c.Flags...)
		}
		if isOpen(c.Status) {
			sm.ExpiresAt = ptr(c.ExpiresAt)
		}
		out = append(out, sm)
	}
	return out, nil
}
