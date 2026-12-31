// Package claims verifies ownership of found items: a claimant answers the
// finder's private questions and describes the item; the finder approves or
// rejects; either side may dispute a decision and staff investigate.
//
// A matching score never decides ownership on its own: it is only shown to
// the finder as one signal next to the answers.
package claims

import (
	"context"
	"encoding/binary"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/listings"
	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
	"github.com/topamiz/topamiz/backend/internal/platform/mailer"
	"github.com/topamiz/topamiz/backend/internal/platform/secretbox"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
	"github.com/topamiz/topamiz/backend/internal/users"
)

// Claim statuses.
const (
	Pending       = "pending"
	InfoRequested = "info_requested"
	Approved      = "approved"
	Rejected      = "rejected"
	Cancelled     = "cancelled"
	Expired       = "expired"
)

// Notification kinds.
const (
	KindNew             = "claim.new"
	KindInfoRequested   = "claim.info_requested"
	KindAnswered        = "claim.answered"
	KindApproved        = "claim.approved"
	KindRejected        = "claim.rejected"
	KindCancelled       = "claim.cancelled"
	KindExpired         = "claim.expired"
	KindDisputeOpened   = "dispute.opened"
	KindDisputeResolved = "dispute.resolved"
)

// Roles in a claim.
const (
	RoleClaimant = "claimant"
	RoleFinder   = "finder"
	RoleStaff    = "staff"
	RoleSystem   = "system"
)

// Fraud signals shown to the finder. They warn; they never decide.
const (
	FlagNewAccount     = "new_account"     // account younger than newAccountAge
	FlagManyRejections = "many_rejections" // several rejected claims recently
	FlagManyClaims     = "many_claims"     // many claims in a short time
	FlagNoLostListing  = "no_lost_listing" // no lost-item listing linked
	FlagWeakMatch      = "weak_match"      // linked listing is not a stored suggestion
	FlagBusyListing    = "busy_listing"    // several open claims on this item
)

const (
	MaxQuestions     = 5
	maxFollowUps     = 3 // rounds of follow-up questions
	maxPerRound      = 3
	maxAttempts      = 2 // claims per person per listing (cancelled ones count)
	recentWindow     = 7 * 24 * time.Hour
	maxRecent        = 5 // claims per person per recentWindow
	rejectWindow     = 30 * 24 * time.Hour
	flagRejections   = 3
	blockRejections  = 5
	flagRecentClaims = 3
	busyListing      = 3
	newAccountAge    = 3 * 24 * time.Hour
)

var rejectReasons = map[string]bool{"wrong_answers": true, "insufficient_proof": true, "suspicious": true, "other": true}

type Listings interface {
	MatchRecord(ctx context.Context, id uuid.UUID) (listings.MatchRecord, error)
	MatchRecordTx(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (listings.MatchRecord, error)
	Views(ctx context.Context, viewer *auth.Principal, ids []uuid.UUID) (map[uuid.UUID]listings.Listing, error)
	StaffViews(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]listings.Listing, error)
	OwnedIDs(ctx context.Context, owner uuid.UUID) ([]uuid.UUID, error)
}

type Profiles interface {
	PublicProfiles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]users.PublicProfile, error)
	Recipients(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]users.Recipient, error)
}

type Notifier interface {
	Create(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, kind string, data any) error
}

// Matches is the slice of matching that claims uses.
type Matches interface {
	PairScore(ctx context.Context, lost, found uuid.UUID) (int, uuid.UUID, bool, error)
	SetPairStatus(ctx context.Context, q *sqlc.Queries, lost, found uuid.UUID, status string) error
}

type Config struct {
	ReviewTTL  time.Duration
	AnswerTTL  time.Duration
	AppBaseURL string
}

type Deps struct {
	Pool      *pgxpool.Pool
	Box       *secretbox.Box
	Listings  Listings
	Profiles  Profiles
	Notifier  Notifier
	Matches   Matches
	Mailer    mailer.Mailer
	Audit     *audit.Recorder
	Log       *slog.Logger
	Config    Config
	SyncEmail bool
	Now       func() time.Time
}

type Service struct {
	Deps
	q     *sqlc.Queries
	hooks []DecisionHook
}

// DecisionHook lets other modules (rewards, messaging) follow claim
// outcomes. Each method runs inside the claims transaction.
type DecisionHook interface {
	// ClaimApproved: the claim was approved (by the finder or, on appeal, by staff).
	ClaimApproved(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) error
	// ClaimReversed: staff overturned an approval (the claim is now rejected).
	ClaimReversed(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) error
	// DisputeOpened / DisputeClosed: a dispute on the claim started or ended
	// without reversing an approval.
	DisputeOpened(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) error
	DisputeClosed(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) error
}

// LockApproved locks the claim row inside the caller's transaction and
// confirms it is still approved: a dispute overturn racing a handover or a
// payment cannot slip in between the check and the write.
func LockApproved(ctx context.Context, q *sqlc.Queries, id uuid.UUID) error {
	c, err := q.GetClaimForUpdate(ctx, id)
	if err != nil {
		return err
	}
	if c.Status != Approved {
		return ErrNotApprovedNow
	}
	return nil
}

// AddDecisionHook must be called before serving requests.
func (s *Service) AddDecisionHook(h DecisionHook) { s.hooks = append(s.hooks, h) }

// decided calls f on every hook in order, stopping at the first error.
func (s *Service) decided(f func(h DecisionHook) error) error {
	for _, h := range s.hooks {
		if err := f(h); err != nil {
			return err
		}
	}
	return nil
}

// Parties is what other modules need to know about a claim.
type Parties struct {
	ID           uuid.UUID
	ListingID    uuid.UUID
	ListingTitle string
	ClaimantID   uuid.UUID
	FinderID     uuid.UUID
	Status       string
	// LostListingID is the claimant's own lost-item listing, if linked.
	LostListingID *uuid.UUID
}

// Parties returns a claim's participants and status (ErrNotFound if absent).
func (s *Service) Parties(ctx context.Context, id uuid.UUID) (Parties, error) {
	return s.PartiesTx(ctx, s.q, id)
}

// PartiesTx is Parties through the caller's transaction (for hooks and
// ledgers that hold row locks; see listings.MatchRecordTx).
func (s *Service) PartiesTx(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (Parties, error) {
	c, err := q.GetClaim(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Parties{}, ErrNotFound
	}
	if err != nil {
		return Parties{}, err
	}
	rec, err := s.Listings.MatchRecordTx(ctx, q, c.ListingID)
	if err != nil && !errors.Is(err, listings.ErrNotFound) {
		return Parties{}, err
	}
	return Parties{ID: c.ID, ListingID: c.ListingID, ListingTitle: rec.Title, ClaimantID: c.ClaimantID, FinderID: c.FinderID, Status: c.Status, LostListingID: c.LostListingID}, nil
}

// HasDispute reports whether a dispute was ever opened on the claim; staff
// may read the claim's chat only then.
func (s *Service) HasDispute(ctx context.Context, claimID uuid.UUID) (bool, error) {
	return s.q.ClaimHasDispute(ctx, claimID)
}

// Stats counts the claim and dispute workload for the admin dashboard.
type Stats struct {
	OpenClaims   int `json:"open_claims"`
	Approved     int `json:"approved"`
	Flagged      int `json:"flagged"`
	OpenDisputes int `json:"open_disputes"`
}

func (s *Service) Stats(ctx context.Context) (Stats, error) {
	r, err := s.q.ClaimStats(ctx)
	return Stats{OpenClaims: int(r.OpenClaims), Approved: int(r.Approved), Flagged: int(r.Flagged), OpenDisputes: int(r.OpenDisputes)}, err
}

func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Config.ReviewTTL == 0 {
		d.Config.ReviewTTL = 14 * 24 * time.Hour
	}
	if d.Config.AnswerTTL == 0 {
		d.Config.AnswerTTL = 7 * 24 * time.Hour
	}
	return &Service{Deps: d, q: sqlc.New(d.Pool)}
}

// ------------------------------------------------------------- encryption

// ProofAD / AnswerAD bind claim ciphertexts to their row (exported for key rotation).
func ProofAD(id uuid.UUID) []byte { return append(id[:], "proof"...) }

func proofAD(id uuid.UUID) []byte { return ProofAD(id) }

func AnswerAD(id uuid.UUID, pos int16) []byte { return answerAD(id, pos) }

func answerAD(id uuid.UUID, pos int16) []byte {
	b := append(id[:], "answer"...)
	return binary.BigEndian.AppendUint16(b, uint16(pos))
}

func (s *Service) open(sealed, ad []byte) string {
	v, err := s.Box.Open(sealed, ad)
	if err != nil {
		s.Log.Error("claims: cannot decrypt a stored value", "err", err)
		return ""
	}
	return v
}

// --------------------------------------------------------------- questions

// Questions returns the finder's questions for a found listing (owner only).
func (s *Service) Questions(ctx context.Context, p auth.Principal, listingID uuid.UUID) ([]string, error) {
	rec, err := s.Listings.MatchRecord(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if rec.OwnerID != p.UserID {
		return nil, listings.ErrNotFound
	}
	return s.questions(ctx, listingID)
}

func (s *Service) questions(ctx context.Context, listingID uuid.UUID) ([]string, error) {
	rows, err := s.q.ListListingQuestions(ctx, listingID)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Question
	}
	return out, nil
}

// SetQuestions replaces the questions of p's found listing. Claims already
// submitted keep the questions they were answered with.
func (s *Service) SetQuestions(ctx context.Context, p auth.Principal, listingID uuid.UUID, qs []string) ([]string, error) {
	rec, err := s.Listings.MatchRecord(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if rec.OwnerID != p.UserID {
		return nil, listings.ErrNotFound
	}
	if rec.Kind != listings.KindFound {
		return nil, ErrNotClaimable
	}
	v := validate.New()
	clean := make([]string, 0, len(qs))
	for _, q := range qs {
		if q = strings.TrimSpace(q); q != "" {
			clean = append(clean, q)
		}
	}
	v.Check(len(clean) <= MaxQuestions, "questions", "Juda ko'p qiymat")
	for _, q := range clean {
		v.Length("questions", q, 5, 200)
		v.NoContact("questions", q)
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	err = database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		if err := q.DeleteListingQuestions(ctx, listingID); err != nil {
			return err
		}
		for i, text := range clean {
			if err := q.InsertListingQuestion(ctx, sqlc.InsertListingQuestionParams{ListingID: listingID, Position: int16(i), Question: text}); err != nil {
				return err
			}
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingQuestionsSet, TargetType: "listing", TargetID: listingID.String(),
			Metadata: map[string]any{"count": len(clean)}})
	})
	if err != nil {
		return nil, err
	}
	return clean, nil
}

// ------------------------------------------------------------- eligibility

// LostOption is one of the claimant's own lost-item listings to link.
type LostOption struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
	Score *int      `json:"score"` // stored suggestion score with this found listing
}

type Eligibility struct {
	CanClaim     bool         `json:"can_claim"`
	Reason       string       `json:"reason,omitempty"` // error code when CanClaim is false
	OpenClaimID  *uuid.UUID   `json:"open_claim_id,omitempty"`
	Questions    []string     `json:"questions"`
	LostListings []LostOption `json:"lost_listings"`
}

type found struct {
	rec   listings.MatchRecord
	title string
}

// check applies every rule that decides whether p may claim the listing.
func (s *Service) check(ctx context.Context, p auth.Principal, listingID uuid.UUID) (found, sqlc.ClaimantHistoryRow, error) {
	var h sqlc.ClaimantHistoryRow
	rec, err := s.Listings.MatchRecord(ctx, listingID)
	if err != nil {
		return found{}, h, err
	}
	f := found{rec: rec, title: rec.Title}
	if rec.OwnerID == p.UserID {
		return f, h, ErrOwnListing
	}
	if rec.Kind != listings.KindFound || !rec.Active {
		return f, h, ErrNotClaimable
	}
	profs, err := s.Profiles.PublicProfiles(ctx, []uuid.UUID{p.UserID})
	if err != nil {
		return f, h, err
	}
	if pr, ok := profs[p.UserID]; !ok || !pr.EmailVerified {
		return f, h, listings.ErrEmailNotVerified
	}
	if taken, err := s.q.HasApprovedClaim(ctx, listingID); err != nil {
		return f, h, err
	} else if taken {
		return f, h, ErrItemClaimed
	}
	now := s.Now()
	win := now.Add(-rejectWindow)
	h, err = s.q.ClaimantHistory(ctx, sqlc.ClaimantHistoryParams{Recent: now.Add(-recentWindow), Window: &win, ListingID: listingID, ClaimantID: p.UserID})
	if err != nil {
		return f, h, err
	}
	switch {
	case h.RecentRejections >= blockRejections:
		return f, h, ErrBlocked
	case h.RejectedOnListing > 0:
		return f, h, ErrRejectedBefore
	case h.OnListing >= maxAttempts:
		return f, h, ErrNoAttempts
	case h.RecentClaims >= maxRecent:
		return f, h, ErrTooManyClaims
	}
	return f, h, nil
}

func (s *Service) Eligibility(ctx context.Context, p auth.Principal, listingID uuid.UUID) (Eligibility, error) {
	out := Eligibility{Questions: []string{}, LostListings: []LostOption{}}
	_, _, err := s.check(ctx, p, listingID)
	var he *httpx.Error
	if err != nil {
		if errors.Is(err, listings.ErrNotFound) {
			return out, err
		}
		if !errors.As(err, &he) {
			return out, err
		}
		out.Reason = he.Code
		if errors.Is(err, ErrOpenClaimExists) || errors.Is(err, ErrNoAttempts) {
			out.OpenClaimID = s.openClaimOf(ctx, p.UserID, listingID)
		}
		return out, nil
	}
	if id := s.openClaimOf(ctx, p.UserID, listingID); id != nil {
		out.Reason, out.OpenClaimID = "claim_exists", id
		return out, nil
	}
	out.CanClaim = true
	if out.Questions, err = s.questions(ctx, listingID); err != nil {
		return out, err
	}
	out.LostListings, err = s.lostOptions(ctx, p, listingID)
	return out, err
}

func (s *Service) openClaimOf(ctx context.Context, claimant, listingID uuid.UUID) *uuid.UUID {
	rows, err := s.q.ListClaimsByClaimant(ctx, claimant)
	if err != nil {
		return nil
	}
	for _, c := range rows {
		if c.ListingID == listingID && (c.Status == Pending || c.Status == InfoRequested) {
			id := c.ID
			return &id
		}
	}
	return nil
}

// lostOptions lists p's active lost listings, best stored suggestion first.
func (s *Service) lostOptions(ctx context.Context, p auth.Principal, foundID uuid.UUID) ([]LostOption, error) {
	ids, err := s.Listings.OwnedIDs(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	ls, err := s.Listings.Views(ctx, &p, ids)
	if err != nil {
		return nil, err
	}
	out := []LostOption{}
	for _, l := range ls {
		if l.Kind != listings.KindLost || l.Status != listings.StatusActive {
			continue
		}
		o := LostOption{ID: l.ID, Title: l.Title}
		if sc, _, ok, err := s.Matches.PairScore(ctx, l.ID, foundID); err == nil && ok {
			o.Score = &sc
		}
		out = append(out, o)
	}
	sortOptions(out)
	return out, nil
}

func sortOptions(o []LostOption) {
	score := func(x LostOption) int {
		if x.Score == nil {
			return -1
		}
		return *x.Score
	}
	for i := 1; i < len(o); i++ {
		for j := i; j > 0 && score(o[j]) > score(o[j-1]); j-- {
			o[j], o[j-1] = o[j-1], o[j]
		}
	}
}

// --------------------------------------------------------------- submit

type SubmitInput struct {
	Answers       []string   `json:"answers"`
	Proof         string     `json:"proof"`
	LostListingID *uuid.UUID `json:"lost_listing_id"`
}

func (s *Service) Submit(ctx context.Context, p auth.Principal, listingID uuid.UUID, in SubmitInput) (View, error) {
	f, hist, err := s.check(ctx, p, listingID)
	if err != nil {
		return View{}, err
	}
	qs, err := s.questions(ctx, listingID)
	if err != nil {
		return View{}, err
	}
	in.Proof = strings.TrimSpace(in.Proof)
	v := validate.New()
	v.Length("proof", in.Proof, 20, 2000)
	v.NoContact("proof", in.Proof)
	v.Check(len(in.Answers) == len(qs), "answers", "Barcha savollarga javob bering")
	for i := range in.Answers {
		in.Answers[i] = strings.TrimSpace(in.Answers[i])
		if i < len(qs) {
			v.Length("answers", in.Answers[i], 1, 500)
			v.NoCard("answers", in.Answers[i])
		}
	}
	if err := v.Err(); err != nil {
		return View{}, err
	}

	// Signals for the finder.
	flags := []string{}
	profs, err := s.Profiles.PublicProfiles(ctx, []uuid.UUID{p.UserID})
	if err != nil {
		return View{}, err
	}
	if pr := profs[p.UserID]; s.Now().Sub(pr.MemberSince) < newAccountAge {
		flags = append(flags, FlagNewAccount)
	}
	if hist.RecentRejections >= flagRejections {
		flags = append(flags, FlagManyRejections)
	}
	if hist.RecentClaims >= flagRecentClaims {
		flags = append(flags, FlagManyClaims)
	}
	var matchID *uuid.UUID
	if in.LostListingID == nil {
		flags = append(flags, FlagNoLostListing)
	} else {
		ls, err := s.Listings.Views(ctx, &p, []uuid.UUID{*in.LostListingID})
		if err != nil {
			return View{}, err
		}
		if l, ok := ls[*in.LostListingID]; !ok || !l.IsOwner || l.Kind != listings.KindLost {
			v.Fail("lost_listing_id", "Noto'g'ri qiymat")
			return View{}, v.Err()
		}
		if _, mid, ok, err := s.Matches.PairScore(ctx, *in.LostListingID, listingID); err != nil {
			return View{}, err
		} else if ok {
			matchID = &mid
		} else {
			flags = append(flags, FlagWeakMatch)
		}
	}
	if n, err := s.q.CountOpenClaimsOnListing(ctx, listingID); err != nil {
		return View{}, err
	} else if n+1 >= busyListing {
		flags = append(flags, FlagBusyListing)
	}

	id := uuid.New()
	proof, err := s.Box.Seal(in.Proof, proofAD(id))
	if err != nil {
		return View{}, err
	}
	now := s.Now()
	err = database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		_, err := q.CreateClaim(ctx, sqlc.CreateClaimParams{
			ID: id, ListingID: listingID, ClaimantID: p.UserID, FinderID: f.rec.OwnerID, LostListingID: in.LostListingID,
			MatchID: matchID, ProofEnc: proof, Flags: flags, ExpiresAt: now.Add(s.Config.ReviewTTL),
		})
		if isUnique(err) {
			return ErrOpenClaimExists
		}
		if err != nil {
			return err
		}
		for i, question := range qs {
			sealed, err := s.Box.Seal(in.Answers[i], answerAD(id, int16(i)))
			if err != nil {
				return err
			}
			if err := q.InsertClaimAnswer(ctx, sqlc.InsertClaimAnswerParams{
				ClaimID: id, Position: int16(i), Round: 0, Question: question, AnswerEnc: sealed, AnsweredAt: &now,
			}); err != nil {
				return err
			}
		}
		if err := s.event(ctx, q, id, &p.UserID, RoleClaimant, "submitted", map[string]any{"flags": flags}); err != nil {
			return err
		}
		if err := s.notify(ctx, q, f.rec.OwnerID, KindNew, id, f); err != nil {
			return err
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ClaimSubmitted, TargetType: "claim", TargetID: id.String(),
			Metadata: map[string]any{"listing_id": listingID, "flags": flags}})
	})
	if err != nil {
		return View{}, err
	}
	s.email(ctx, f.rec.OwnerID, KindNew, id, f.title)
	return s.Get(ctx, p, id)
}

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

func (s *Service) event(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID, actor *uuid.UUID, role, kind string, data map[string]any) error {
	b, err := jsonb(data)
	if err != nil {
		return err
	}
	return q.InsertClaimEvent(ctx, sqlc.InsertClaimEventParams{ClaimID: claimID, ActorID: actor, ActorRole: role, Kind: kind, Data: b})
}

func (s *Service) notify(ctx context.Context, q *sqlc.Queries, to uuid.UUID, kind string, claimID uuid.UUID, f found) error {
	return s.Notifier.Create(ctx, q, to, kind, map[string]any{"claim_id": claimID, "listing_id": f.rec.ID, "listing_title": f.title})
}

// email sends a localized notice after the transaction commits.
func (s *Service) email(ctx context.Context, to uuid.UUID, kind string, claimID uuid.UUID, title string) {
	rc, err := s.Profiles.Recipients(ctx, []uuid.UUID{to})
	if err != nil {
		s.Log.Warn("claims: recipients", "err", err)
		return
	}
	r, ok := rc[to]
	if !ok {
		return
	}
	lang := i18n.UZ
	if i18n.Valid(r.Locale) {
		lang = i18n.Lang(r.Locale)
	}
	msg, ok := claimEmail(lang, r.Email, r.FullName, kind, title, s.Config.AppBaseURL+"/claims/"+claimID.String())
	if !ok {
		return
	}
	send := func() {
		sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if err := s.Mailer.Send(sctx, msg); err != nil {
			s.Log.Warn("claims: email failed", "err", err)
		}
	}
	if s.SyncEmail {
		send()
	} else {
		go send()
	}
}

// ------------------------------------------------------------- reading

// load returns a claim and p's role in it; others get ErrNotFound.
func (s *Service) load(ctx context.Context, p auth.Principal, id uuid.UUID) (sqlc.Claim, string, error) {
	c, err := s.q.GetClaim(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, "", ErrNotFound
	}
	if err != nil {
		return c, "", err
	}
	switch p.UserID {
	case c.ClaimantID:
		return c, RoleClaimant, nil
	case c.FinderID:
		return c, RoleFinder, nil
	}
	return c, "", ErrNotFound
}

func (s *Service) Get(ctx context.Context, p auth.Principal, id uuid.UUID) (View, error) {
	c, role, err := s.load(ctx, p, id)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, &p, c, role)
}

// Sent lists p's own claims; Received lists claims on p's found listings.
func (s *Service) Sent(ctx context.Context, p auth.Principal) ([]Summary, error) {
	rows, err := s.q.ListClaimsByClaimant(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	return s.summaries(ctx, &p, rows, RoleClaimant)
}

func (s *Service) Received(ctx context.Context, p auth.Principal) ([]Summary, error) {
	rows, err := s.q.ListClaimsByFinder(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	return s.summaries(ctx, &p, rows, RoleFinder)
}

// ForListing lists the claims on one of p's found listings.
func (s *Service) ForListing(ctx context.Context, p auth.Principal, listingID uuid.UUID) ([]Summary, error) {
	rec, err := s.Listings.MatchRecord(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if rec.OwnerID != p.UserID {
		return nil, listings.ErrNotFound
	}
	rows, err := s.q.ListClaimsByListing(ctx, listingID)
	if err != nil {
		return nil, err
	}
	return s.summaries(ctx, &p, rows, RoleFinder)
}

// --------------------------------------------------------------- actions

// mutate locks a claim that p takes part in as want, checks its status and
// runs f in one transaction.
func (s *Service) mutate(ctx context.Context, p auth.Principal, id uuid.UUID, want string, statuses []string,
	f func(q *sqlc.Queries, c sqlc.Claim, fd found) (sqlc.Claim, error)) (sqlc.Claim, found, error) {
	c, role, err := s.load(ctx, p, id)
	if err != nil {
		return c, found{}, err
	}
	if role != want {
		return c, found{}, ErrNotFound // the other party's actions do not exist for p
	}
	rec, err := s.Listings.MatchRecord(ctx, c.ListingID)
	if err != nil {
		return c, found{}, err
	}
	fd := found{rec: rec, title: rec.Title}
	var out sqlc.Claim
	err = database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		c, err := q.GetClaimForUpdate(ctx, id)
		if err != nil {
			return err
		}
		ok := false
		for _, st := range statuses {
			ok = ok || c.Status == st
		}
		if !ok {
			return ErrWrongState
		}
		out, err = f(q, c, fd)
		return err
	})
	return out, fd, err
}

func (s *Service) setStatus(ctx context.Context, q *sqlc.Queries, c sqlc.Claim, status string, reason, note *string, ttl time.Duration) (sqlc.Claim, error) {
	now := s.Now()
	params := sqlc.SetClaimStatusParams{ID: c.ID, Status: status, DecisionReason: reason, DecisionNote: note, ExpiresAt: c.ExpiresAt}
	switch status {
	case Pending, InfoRequested:
		params.ExpiresAt = now.Add(ttl)
	default:
		params.DecidedAt = &now
	}
	return q.SetClaimStatus(ctx, params)
}

func optional(s string) *string {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}
	return &s
}

// Ask sends follow-up questions to the claimant (finder only).
func (s *Service) Ask(ctx context.Context, p auth.Principal, id uuid.UUID, qs []string) (View, error) {
	v := validate.New()
	clean := []string{}
	for _, q := range qs {
		if q = strings.TrimSpace(q); q != "" {
			clean = append(clean, q)
		}
	}
	v.Check(len(clean) >= 1 && len(clean) <= maxPerRound, "questions", "1 tadan 3 tagacha savol yozing")
	for _, q := range clean {
		v.Length("questions", q, 5, 200)
		v.NoContact("questions", q)
	}
	if err := v.Err(); err != nil {
		return View{}, err
	}
	c, fd, err := s.mutate(ctx, p, id, RoleFinder, []string{Pending}, func(q *sqlc.Queries, c sqlc.Claim, fd found) (sqlc.Claim, error) {
		answers, err := q.ListClaimAnswers(ctx, c.ID)
		if err != nil {
			return c, err
		}
		round, next := int16(0), int16(len(answers))
		for _, a := range answers {
			round = max(round, a.Round)
		}
		if round >= maxFollowUps {
			return c, ErrTooManyRounds
		}
		for _, text := range clean {
			if err := q.InsertClaimAnswer(ctx, sqlc.InsertClaimAnswerParams{ClaimID: c.ID, Position: next, Round: round + 1, Question: text}); err != nil {
				return c, err
			}
			next++
		}
		c, err = s.setStatus(ctx, q, c, InfoRequested, nil, nil, s.Config.AnswerTTL)
		if err != nil {
			return c, err
		}
		if err := s.event(ctx, q, c.ID, &p.UserID, RoleFinder, "info_requested", map[string]any{"count": len(clean), "round": round + 1}); err != nil {
			return c, err
		}
		if err := s.notify(ctx, q, c.ClaimantID, KindInfoRequested, c.ID, fd); err != nil {
			return c, err
		}
		return c, s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ClaimInfoRequested, TargetType: "claim", TargetID: c.ID.String()})
	})
	if err != nil {
		return View{}, err
	}
	s.email(ctx, c.ClaimantID, KindInfoRequested, c.ID, fd.title)
	return s.Get(ctx, p, id)
}

type AnswerInput struct {
	Position int16  `json:"position"`
	Answer   string `json:"answer"`
}

// Answer replies to every open follow-up question (claimant only).
func (s *Service) Answer(ctx context.Context, p auth.Principal, id uuid.UUID, in []AnswerInput) (View, error) {
	_, _, err := s.mutate(ctx, p, id, RoleClaimant, []string{InfoRequested}, func(q *sqlc.Queries, c sqlc.Claim, fd found) (sqlc.Claim, error) {
		answers, err := q.ListClaimAnswers(ctx, c.ID)
		if err != nil {
			return c, err
		}
		given := map[int16]string{}
		for _, a := range in {
			given[a.Position] = strings.TrimSpace(a.Answer)
		}
		v := validate.New()
		for _, a := range answers {
			if a.AnswerEnc != nil {
				continue
			}
			text := given[a.Position]
			v.Length("answers", text, 1, 500)
			v.NoCard("answers", text)
			if !v.OK() {
				return c, v.Err()
			}
			sealed, err := s.Box.Seal(text, answerAD(c.ID, a.Position))
			if err != nil {
				return c, err
			}
			if _, err := q.AnswerClaimQuestion(ctx, sqlc.AnswerClaimQuestionParams{ClaimID: c.ID, Position: a.Position, AnswerEnc: sealed}); err != nil {
				return c, err
			}
		}
		c, err = s.setStatus(ctx, q, c, Pending, nil, nil, s.Config.ReviewTTL)
		if err != nil {
			return c, err
		}
		if err := s.event(ctx, q, c.ID, &p.UserID, RoleClaimant, "answered", nil); err != nil {
			return c, err
		}
		if err := s.notify(ctx, q, c.FinderID, KindAnswered, c.ID, fd); err != nil {
			return c, err
		}
		return c, s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ClaimAnswered, TargetType: "claim", TargetID: c.ID.String()})
	})
	if err != nil {
		return View{}, err
	}
	return s.Get(ctx, p, id)
}

// approve marks c approved, winds up the other open claims on the item and
// confirms the matching suggestion between the two listings, in q's tx.
func (s *Service) approve(ctx context.Context, q *sqlc.Queries, c sqlc.Claim, fd found, actor *uuid.UUID, role, note string) (sqlc.Claim, []sqlc.Claim, error) {
	c, err := s.setStatus(ctx, q, c, Approved, nil, optional(note), 0)
	if isUnique(err) {
		return c, nil, ErrItemClaimed
	}
	if err != nil {
		return c, nil, err
	}
	if err := s.event(ctx, q, c.ID, actor, role, "approved", nil); err != nil {
		return c, nil, err
	}
	if err := s.notify(ctx, q, c.ClaimantID, KindApproved, c.ID, fd); err != nil {
		return c, nil, err
	}
	if c.LostListingID != nil {
		if err := s.Matches.SetPairStatus(ctx, q, *c.LostListingID, c.ListingID, "confirmed"); err != nil {
			return c, nil, err
		}
	}
	if err := s.decided(func(h DecisionHook) error { return h.ClaimApproved(ctx, q, c.ID) }); err != nil {
		return c, nil, err
	}
	others, err := q.OpenClaimsForListing(ctx, c.ListingID)
	if err != nil {
		return c, nil, err
	}
	reason := "other_approved"
	var closed []sqlc.Claim
	for _, o := range others {
		o, err := s.setStatus(ctx, q, o, Rejected, &reason, nil, 0)
		if err != nil {
			return c, nil, err
		}
		if err := s.event(ctx, q, o.ID, nil, RoleSystem, "rejected", map[string]any{"reason": reason}); err != nil {
			return c, nil, err
		}
		if err := s.notify(ctx, q, o.ClaimantID, KindRejected, o.ID, fd); err != nil {
			return c, nil, err
		}
		closed = append(closed, o)
	}
	return c, closed, nil
}

func (s *Service) Approve(ctx context.Context, p auth.Principal, id uuid.UUID, note string) (View, error) {
	v := validate.New()
	v.Length("note", note, 0, 500)
	v.NoContact("note", note)
	if err := v.Err(); err != nil {
		return View{}, err
	}
	var closed []sqlc.Claim
	c, fd, err := s.mutate(ctx, p, id, RoleFinder, []string{Pending, InfoRequested}, func(q *sqlc.Queries, c sqlc.Claim, fd found) (sqlc.Claim, error) {
		var err error
		c, closed, err = s.approve(ctx, q, c, fd, &p.UserID, RoleFinder, note)
		if err != nil {
			return c, err
		}
		return c, s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ClaimApproved, TargetType: "claim", TargetID: c.ID.String(),
			Metadata: map[string]any{"listing_id": c.ListingID, "flags": c.Flags, "auto_rejected": len(closed)}})
	})
	if err != nil {
		return View{}, err
	}
	s.email(ctx, c.ClaimantID, KindApproved, c.ID, fd.title)
	for _, o := range closed {
		s.email(ctx, o.ClaimantID, KindRejected, o.ID, fd.title)
	}
	return s.Get(ctx, p, id)
}

func (s *Service) reject(ctx context.Context, q *sqlc.Queries, c sqlc.Claim, fd found, actor *uuid.UUID, role, reason, note string) (sqlc.Claim, error) {
	c, err := s.setStatus(ctx, q, c, Rejected, &reason, optional(note), 0)
	if err != nil {
		return c, err
	}
	if c.LostListingID != nil {
		if err := s.Matches.SetPairStatus(ctx, q, *c.LostListingID, c.ListingID, "rejected"); err != nil {
			return c, err
		}
	}
	if err := s.event(ctx, q, c.ID, actor, role, "rejected", map[string]any{"reason": reason}); err != nil {
		return c, err
	}
	return c, s.notify(ctx, q, c.ClaimantID, KindRejected, c.ID, fd)
}

func (s *Service) Reject(ctx context.Context, p auth.Principal, id uuid.UUID, reason, note string) (View, error) {
	v := validate.New()
	v.Check(rejectReasons[reason], "reason", "Noto'g'ri qiymat")
	v.Length("note", note, 0, 500)
	v.NoContact("note", note)
	if err := v.Err(); err != nil {
		return View{}, err
	}
	c, fd, err := s.mutate(ctx, p, id, RoleFinder, []string{Pending, InfoRequested}, func(q *sqlc.Queries, c sqlc.Claim, fd found) (sqlc.Claim, error) {
		c, err := s.reject(ctx, q, c, fd, &p.UserID, RoleFinder, reason, note)
		if err != nil {
			return c, err
		}
		return c, s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ClaimRejected, TargetType: "claim", TargetID: c.ID.String(),
			Metadata: map[string]any{"reason": reason, "flags": c.Flags}})
	})
	if err != nil {
		return View{}, err
	}
	s.email(ctx, c.ClaimantID, KindRejected, c.ID, fd.title)
	return s.Get(ctx, p, id)
}

// Cancel withdraws an open claim (claimant only).
func (s *Service) Cancel(ctx context.Context, p auth.Principal, id uuid.UUID) (View, error) {
	_, _, err := s.mutate(ctx, p, id, RoleClaimant, []string{Pending, InfoRequested}, func(q *sqlc.Queries, c sqlc.Claim, fd found) (sqlc.Claim, error) {
		c, err := s.setStatus(ctx, q, c, Cancelled, nil, nil, 0)
		if err != nil {
			return c, err
		}
		if err := s.event(ctx, q, c.ID, &p.UserID, RoleClaimant, "cancelled", nil); err != nil {
			return c, err
		}
		if err := s.notify(ctx, q, c.FinderID, KindCancelled, c.ID, fd); err != nil {
			return c, err
		}
		return c, s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ClaimCancelled, TargetType: "claim", TargetID: c.ID.String()})
	})
	if err != nil {
		return View{}, err
	}
	return s.Get(ctx, p, id)
}

// ListingClosed rejects open claims when the finder closes or deletes the
// listing (listings.ClosedHook; runs in the listing's transaction).
func (s *Service) ListingClosed(ctx context.Context, q *sqlc.Queries, listingID uuid.UUID) error {
	open, err := q.OpenClaimsForListing(ctx, listingID)
	if err != nil || len(open) == 0 {
		return err
	}
	rec, err := s.Listings.MatchRecord(ctx, listingID)
	if err != nil {
		return err
	}
	fd := found{rec: rec, title: rec.Title}
	reason := "listing_closed"
	for _, c := range open {
		c, err := s.setStatus(ctx, q, c, Rejected, &reason, nil, 0)
		if err != nil {
			return err
		}
		if err := s.event(ctx, q, c.ID, nil, RoleSystem, "rejected", map[string]any{"reason": reason}); err != nil {
			return err
		}
		if err := s.notify(ctx, q, c.ClaimantID, KindRejected, c.ID, fd); err != nil {
			return err
		}
	}
	return nil
}

// Expire closes claims nobody acted on in time. Run periodically.
func (s *Service) Expire(ctx context.Context) (int, error) {
	n := 0
	err := database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		due, err := q.DueClaims(ctx, s.Now())
		if err != nil {
			return err
		}
		for _, c := range due {
			waiting := RoleFinder
			if c.Status == InfoRequested {
				waiting = RoleClaimant
			}
			c, err := s.setStatus(ctx, q, c, Expired, nil, nil, 0)
			if err != nil {
				return err
			}
			if err := s.event(ctx, q, c.ID, nil, RoleSystem, "expired", map[string]any{"waiting_for": waiting}); err != nil {
				return err
			}
			rec, err := s.Listings.MatchRecordTx(ctx, q, c.ListingID)
			if err != nil {
				return err
			}
			fd := found{rec: rec, title: rec.Title}
			for _, to := range []uuid.UUID{c.ClaimantID, c.FinderID} {
				if err := s.notify(ctx, q, to, KindExpired, c.ID, fd); err != nil {
					return err
				}
			}
			if err := s.Audit.Record(ctx, q, audit.Entry{Action: audit.ClaimExpired, TargetType: "claim", TargetID: c.ID.String(),
				Metadata: map[string]any{"waiting_for": waiting}}); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}
