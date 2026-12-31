package matching

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/catalog"
	"github.com/topamiz/topamiz/backend/internal/listings"
	"github.com/topamiz/topamiz/backend/internal/notifications"
	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
	"github.com/topamiz/topamiz/backend/internal/platform/mailer"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
	"github.com/topamiz/topamiz/backend/internal/users"
)

const (
	candidateLimit = 300
	// Lost and found dates: an item is found from a day before it was lost
	// (slack) up to half a year later.
	before = 24 * time.Hour
	after  = 180 * 24 * time.Hour

	similarLimit    = 6
	similarMinScore = 40
	listLimit       = 200
	maxAttempts     = 5
	emailEvery      = 12 * time.Hour
)

// Feedback values.
const (
	Dismissed = "dismissed"
	Reported  = "reported"
)

var reportReasons = map[string]bool{"different_item": true, "different_place": true, "different_time": true, "other": true}

// Listings is the slice of the listings module matching uses.
type Listings interface {
	MatchRecord(ctx context.Context, id uuid.UUID) (listings.MatchRecord, error)
	MatchCandidates(ctx context.Context, q listings.CandidateQuery) ([]listings.MatchRecord, error)
	Views(ctx context.Context, viewer *auth.Principal, ids []uuid.UUID) (map[uuid.UUID]listings.Listing, error)
	OwnedIDs(ctx context.Context, owner uuid.UUID) ([]uuid.UUID, error)
}

type Recipients interface {
	Recipients(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]users.Recipient, error)
}

type Notifier interface {
	Create(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, kind string, data any) error
}

type Config struct {
	Weights    Weights
	MinScore   int
	EmailScore int
	AppBaseURL string
}

type Deps struct {
	Pool       *pgxpool.Pool
	Queue      *Queue
	Listings   Listings
	Catalog    *catalog.Service
	Recipients Recipients
	Notifier   Notifier
	Mailer     mailer.Mailer
	Limits     ratelimit.Store
	Audit      *audit.Recorder
	Log        *slog.Logger
	Config     Config
	SyncEmail  bool // tests
}

type Service struct {
	Deps
	q      *sqlc.Queries
	sendBg func(func())
}

func NewService(d Deps) *Service {
	if d.Config.Weights == nil {
		d.Config.Weights, _ = DefaultWeights.normalized()
	}
	s := &Service{Deps: d, q: sqlc.New(d.Pool), sendBg: func(f func()) { go f() }}
	if d.SyncEmail {
		s.sendBg = func(f func()) { f() }
	}
	return s
}

// ---------------------------------------------------------------- worker

// Run drains the queue until ctx ends: on a wake-up from the outbox and
// every few seconds otherwise.
func (s *Service) Run(ctx context.Context) {
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	for {
		if err := s.Drain(ctx); err != nil && ctx.Err() == nil {
			s.Log.Warn("matching: drain failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-s.Queue.wake:
		}
	}
}

// Drain processes every due job. Failed jobs are retried with backoff.
func (s *Service) Drain(ctx context.Context) error {
	for {
		jobs, err := s.q.ClaimMatchQueue(ctx, 20)
		if err != nil {
			return err
		}
		if len(jobs) == 0 {
			return nil
		}
		for _, j := range jobs {
			if err := s.process(ctx, j.ListingID); err != nil {
				s.Log.Warn("matching: listing failed", "listing", j.ListingID, "attempt", j.Attempts+1, "err", err)
				if j.Attempts+1 < maxAttempts {
					delay := time.Duration(10<<j.Attempts) * time.Second
					_ = s.q.RetryMatch(ctx, sqlc.RetryMatchParams{ListingID: j.ListingID, EnqueuedAt: time.Now().Add(delay), Attempts: j.Attempts + 1})
				}
			}
		}
	}
}

func (s *Service) item(ctx context.Context, r listings.MatchRecord) Item {
	return Item{
		ID: r.ID, OwnerID: r.OwnerID, Kind: r.Kind, Title: r.Title, Description: r.Description, Place: r.Place,
		Category: s.Catalog.Category(ctx, r.CategoryID), Region: s.Catalog.Region(ctx, r.RegionID),
		OccurredOn: r.OccurredOn, Color: r.Color, Brand: r.Brand,
	}
}

type newMatch struct {
	id          uuid.UUID
	lost, found Item
	score       int
}

// process (re)matches one listing against active listings of the other kind.
func (s *Service) process(ctx context.Context, id uuid.UUID) error {
	rec, err := s.Listings.MatchRecord(ctx, id)
	if errors.Is(err, listings.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if !rec.Active {
		return nil // closed/expired/deleted: suggestions are hidden on read
	}
	me := s.item(ctx, rec)
	all, err := s.Catalog.Categories(ctx)
	if err != nil {
		return err
	}
	cq := listings.CandidateQuery{ExcludeID: me.ID, ExcludeOwner: me.OwnerID, Categories: CandidateCategories(me.Category, all), Limit: candidateLimit}
	if me.Kind == listings.KindLost {
		cq.Kind, cq.From, cq.To = listings.KindFound, me.OccurredOn.Add(-before), me.OccurredOn.Add(after)
	} else {
		cq.Kind, cq.From, cq.To = listings.KindLost, me.OccurredOn.Add(-after), me.OccurredOn.Add(before)
	}
	cands, err := s.Listings.MatchCandidates(ctx, cq)
	if err != nil {
		return err
	}

	var created []newMatch
	err = database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		created = created[:0]
		keep := []uuid.UUID{}
		for _, c := range cands {
			other := s.item(ctx, c)
			lost, found := me, other
			if me.Kind == listings.KindFound {
				lost, found = other, me
			}
			r := Score(lost, found, s.Config.Weights)
			if r.Score < s.Config.MinScore {
				continue
			}
			b, err := json.Marshal(r.Factors)
			if err != nil {
				return err
			}
			row, err := q.UpsertMatch(ctx, sqlc.UpsertMatchParams{LostID: lost.ID, FoundID: found.ID, Score: int16(r.Score), Breakdown: b, Algorithm: Algorithm})
			if err != nil {
				return err
			}
			keep = append(keep, row.ID)
			if row.Inserted {
				created = append(created, newMatch{id: row.ID, lost: lost, found: found, score: r.Score})
			}
		}
		if err := q.DeleteStaleMatches(ctx, sqlc.DeleteStaleMatchesParams{ListingID: me.ID, Keep: keep}); err != nil {
			return err
		}
		if err := q.MarkOutdatedMatches(ctx, sqlc.MarkOutdatedMatchesParams{ListingID: me.ID, Keep: keep}); err != nil {
			return err
		}
		for _, m := range created {
			for _, side := range []struct {
				owner       uuid.UUID
				mine, other Item
			}{{m.lost.OwnerID, m.lost, m.found}, {m.found.OwnerID, m.found, m.lost}} {
				if err := s.Notifier.Create(ctx, q, side.owner, notifications.KindMatchNew, map[string]any{
					"match_id": m.id, "listing_id": side.mine.ID, "listing_title": side.mine.Title,
					"other_title": side.other.Title, "other_kind": side.other.Kind, "score": m.score,
				}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.emailNew(ctx, created)
	return nil
}

// emailNew emails strong new suggestions, at most one per listing every
// emailEvery so a busy listing does not flood its owner.
func (s *Service) emailNew(ctx context.Context, ms []newMatch) {
	var owners []uuid.UUID
	for _, m := range ms {
		if m.score >= s.Config.EmailScore {
			owners = append(owners, m.lost.OwnerID, m.found.OwnerID)
		}
	}
	if len(owners) == 0 {
		return
	}
	rcpts, err := s.Recipients.Recipients(ctx, owners)
	if err != nil {
		s.Log.Warn("matching: recipients", "err", err)
		return
	}
	for _, m := range ms {
		if m.score < s.Config.EmailScore {
			continue
		}
		link := s.Config.AppBaseURL + "/matches/" + m.id.String()
		for _, side := range []struct {
			mine, other Item
		}{{m.lost, m.found}, {m.found, m.lost}} {
			rc, ok := rcpts[side.mine.OwnerID]
			if !ok {
				continue
			}
			if n, _, err := s.Limits.Hit(ctx, "match-email:"+side.mine.ID.String(), emailEvery); err != nil || n > 1 {
				continue
			}
			lang := i18n.UZ
			if i18n.Valid(rc.Locale) {
				lang = i18n.Lang(rc.Locale)
			}
			msg := matchEmail(lang, rc.Email, rc.FullName, side.mine.Kind, side.mine.Title, side.other.Title, m.score, link)
			s.sendBg(func() {
				sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
				defer cancel()
				if err := s.Mailer.Send(sctx, msg); err != nil {
					s.Log.Warn("matching: email failed", "err", err)
				}
			})
		}
	}
}

// ---------------------------------------------------------------- reads

// View is one suggestion as seen by one of its two owners.
type View struct {
	ID        uuid.UUID        `json:"id"`
	Score     int              `json:"score"`
	Status    string           `json:"status"`    // suggested | confirmed | rejected
	Confirmed bool             `json:"confirmed"` // verified through claims (Phase 4), not just scored
	Side      string           `json:"side"`      // the viewer's listing kind
	Feedback  *string          `json:"feedback"`  // the viewer's: dismissed | reported
	Algorithm string           `json:"algorithm"`
	Factors   []Factor         `json:"factors"`
	Outdated  bool             `json:"outdated"` // no longer passes after an edit; kept as history
	Listing   listings.Listing `json:"listing"`  // the viewer's listing
	Other     listings.Listing `json:"other"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

// side tells which listing of m belongs to p ("lost" / "found").
func side(m sqlc.Match, mine map[uuid.UUID]bool) (string, uuid.UUID, uuid.UUID, bool) {
	switch {
	case mine[m.LostID]:
		return listings.KindLost, m.LostID, m.FoundID, true
	case mine[m.FoundID]:
		return listings.KindFound, m.FoundID, m.LostID, true
	}
	return "", uuid.Nil, uuid.Nil, false
}

// views renders matches for p. With hidden=false, dismissed/reported ones
// and ones whose other listing is no longer active are left out.
func (s *Service) views(ctx context.Context, p auth.Principal, rows []sqlc.Match, mine map[uuid.UUID]bool, hidden bool) ([]View, error) {
	ids := map[uuid.UUID]bool{}
	for _, m := range rows {
		ids[m.LostID], ids[m.FoundID] = true, true
	}
	idList := make([]uuid.UUID, 0, len(ids))
	for id := range ids {
		idList = append(idList, id)
	}
	ls, err := s.Listings.Views(ctx, &p, idList)
	if err != nil {
		return nil, err
	}
	out := []View{}
	for _, m := range rows {
		sd, myID, otherID, ok := side(m, mine)
		if !ok {
			continue
		}
		my, ok1 := ls[myID]
		other, ok2 := ls[otherID]
		if !ok1 || !ok2 || m.Status == "rejected" {
			continue
		}
		fb := m.LostFeedback
		if sd == listings.KindFound {
			fb = m.FoundFeedback
		}
		live := other.Status == listings.StatusActive && !other.Expired
		if !hidden && (fb != nil || ((!live || m.Outdated) && m.Status != "confirmed")) {
			continue
		}
		if hidden && fb == nil {
			continue
		}
		var factors []Factor
		if err := json.Unmarshal(m.Breakdown, &factors); err != nil {
			return nil, err
		}
		out = append(out, View{
			ID: m.ID, Score: int(m.Score), Status: m.Status, Confirmed: m.Status == "confirmed", Side: sd, Feedback: fb,
			Algorithm: m.Algorithm, Factors: factors, Outdated: m.Outdated, Listing: my, Other: other, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
		})
	}
	return out, nil
}

// ForListing lists suggestions for one of p's listings.
func (s *Service) ForListing(ctx context.Context, p auth.Principal, listingID uuid.UUID, hidden bool) ([]View, error) {
	rec, err := s.Listings.MatchRecord(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if rec.OwnerID != p.UserID {
		return nil, listings.ErrNotFound
	}
	rows, err := s.q.ListMatchesForListings(ctx, sqlc.ListMatchesForListingsParams{Ids: []uuid.UUID{listingID}, Lim: listLimit})
	if err != nil {
		return nil, err
	}
	return s.views(ctx, p, rows, map[uuid.UUID]bool{listingID: true}, hidden)
}

// Mine lists suggestions across all of p's listings, newest first.
func (s *Service) Mine(ctx context.Context, p auth.Principal, hidden bool) ([]View, error) {
	ids, err := s.Listings.OwnedIDs(ctx, p.UserID)
	if err != nil || len(ids) == 0 {
		return []View{}, err
	}
	rows, err := s.q.ListMatchesForListings(ctx, sqlc.ListMatchesForListingsParams{Ids: ids, Lim: listLimit})
	if err != nil {
		return nil, err
	}
	mine := map[uuid.UUID]bool{}
	for _, id := range ids {
		mine[id] = true
	}
	out, err := s.views(ctx, p, rows, mine, hidden)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// load returns a match that p takes part in, and p's side.
func (s *Service) load(ctx context.Context, p auth.Principal, id uuid.UUID) (sqlc.Match, string, error) {
	m, err := s.q.GetMatch(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return m, "", ErrNotFound
	}
	if err != nil {
		return m, "", err
	}
	for _, sd := range []struct {
		kind string
		id   uuid.UUID
	}{{listings.KindLost, m.LostID}, {listings.KindFound, m.FoundID}} {
		rec, err := s.Listings.MatchRecord(ctx, sd.id)
		if err != nil && !errors.Is(err, listings.ErrNotFound) {
			return m, "", err
		}
		if err == nil && rec.OwnerID == p.UserID {
			return m, sd.kind, nil
		}
	}
	return m, "", ErrNotFound // others' matches do not exist for p
}

func (s *Service) Get(ctx context.Context, p auth.Principal, id uuid.UUID) (View, error) {
	m, sd, err := s.load(ctx, p, id)
	if err != nil {
		return View{}, err
	}
	mine := map[uuid.UUID]bool{m.LostID: sd == listings.KindLost, m.FoundID: sd == listings.KindFound}
	vs, err := s.views(ctx, p, []sqlc.Match{m}, mine, false)
	if err == nil && len(vs) == 0 {
		vs, err = s.views(ctx, p, []sqlc.Match{m}, mine, true)
	}
	if err != nil {
		return View{}, err
	}
	if len(vs) == 0 {
		// The other listing is closed or gone: still show it to explain why.
		ls, err := s.Listings.Views(ctx, &p, []uuid.UUID{m.LostID, m.FoundID})
		if err != nil {
			return View{}, err
		}
		myID, otherID := m.LostID, m.FoundID
		if sd == listings.KindFound {
			myID, otherID = otherID, myID
		}
		my, ok1 := ls[myID]
		other, ok2 := ls[otherID]
		if !ok1 || !ok2 {
			return View{}, ErrNotFound
		}
		var factors []Factor
		_ = json.Unmarshal(m.Breakdown, &factors)
		fb := m.LostFeedback
		if sd == listings.KindFound {
			fb = m.FoundFeedback
		}
		return View{ID: m.ID, Score: int(m.Score), Status: m.Status, Confirmed: m.Status == "confirmed", Side: sd, Feedback: fb,
			Algorithm: m.Algorithm, Factors: factors, Outdated: m.Outdated, Listing: my, Other: other, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}, nil
	}
	return vs[0], nil
}

func (s *Service) setFeedback(ctx context.Context, q *sqlc.Queries, m sqlc.Match, sd string, fb *string) error {
	var err error
	if sd == listings.KindLost {
		_, err = q.SetLostFeedback(ctx, sqlc.SetLostFeedbackParams{ID: m.ID, LostFeedback: fb})
	} else {
		_, err = q.SetFoundFeedback(ctx, sqlc.SetFoundFeedbackParams{ID: m.ID, FoundFeedback: fb})
	}
	return err
}

// Dismiss hides a suggestion for p only; Restore shows it again.
func (s *Service) Dismiss(ctx context.Context, p auth.Principal, id uuid.UUID) (View, error) {
	return s.feedback(ctx, p, id, ptr(Dismissed))
}

func (s *Service) Restore(ctx context.Context, p auth.Principal, id uuid.UUID) (View, error) {
	return s.feedback(ctx, p, id, nil)
}

func (s *Service) feedback(ctx context.Context, p auth.Principal, id uuid.UUID, fb *string) (View, error) {
	m, sd, err := s.load(ctx, p, id)
	if err != nil {
		return View{}, err
	}
	if err := s.setFeedback(ctx, s.q, m, sd, fb); err != nil {
		return View{}, err
	}
	return s.Get(ctx, p, id)
}

// Report flags a suggestion as wrong: it is hidden for p and recorded,
// with its score, for tuning the weights.
func (s *Service) Report(ctx context.Context, p auth.Principal, id uuid.UUID, reason, comment string) (View, error) {
	v := validate.New()
	v.Check(reportReasons[reason], "reason", "Noto'g'ri qiymat")
	v.Length("comment", comment, 0, 500)
	if err := v.Err(); err != nil {
		return View{}, err
	}
	m, sd, err := s.load(ctx, p, id)
	if err != nil {
		return View{}, err
	}
	err = database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		if _, err := q.CreateMatchReport(ctx, sqlc.CreateMatchReportParams{MatchID: m.ID, ReporterID: p.UserID, Reason: reason, Comment: comment, Score: m.Score}); err != nil {
			return err
		}
		if err := s.setFeedback(ctx, q, m, sd, ptr(Reported)); err != nil {
			return err
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.MatchReported, TargetType: "match", TargetID: m.ID.String(),
			Metadata: map[string]any{"reason": reason, "score": m.Score, "algorithm": m.Algorithm}})
	})
	if err != nil {
		return View{}, err
	}
	return s.Get(ctx, p, id)
}

// Similar is one "similar items" entry: same kind, public.
type Similar struct {
	Score   int              `json:"score"`
	Listing listings.Listing `json:"listing"`
}

// SimilarTo finds active listings of the same kind that resemble id.
func (s *Service) SimilarTo(ctx context.Context, viewer *auth.Principal, id uuid.UUID) ([]Similar, error) {
	base, err := s.Listings.Views(ctx, viewer, []uuid.UUID{id})
	if err != nil {
		return nil, err
	}
	if _, ok := base[id]; !ok {
		return nil, listings.ErrNotFound
	}
	rec, err := s.Listings.MatchRecord(ctx, id)
	if err != nil {
		return nil, err
	}
	me := s.item(ctx, rec)
	all, err := s.Catalog.Categories(ctx)
	if err != nil {
		return nil, err
	}
	window := 60 * 24 * time.Hour
	cands, err := s.Listings.MatchCandidates(ctx, listings.CandidateQuery{
		Kind: rec.Kind, ExcludeID: id, Categories: CandidateCategories(me.Category, all),
		From: rec.OccurredOn.Add(-window), To: rec.OccurredOn.Add(window), Limit: candidateLimit,
	})
	if err != nil {
		return nil, err
	}
	type scored struct {
		id    uuid.UUID
		score int
	}
	var top []scored
	for _, c := range cands {
		if r := Similarity(me, s.item(ctx, c), s.Config.Weights); r.Score >= similarMinScore {
			top = append(top, scored{c.ID, r.Score})
		}
	}
	sort.SliceStable(top, func(i, j int) bool { return top[i].score > top[j].score })
	if len(top) > similarLimit {
		top = top[:similarLimit]
	}
	ids := make([]uuid.UUID, len(top))
	for i, t := range top {
		ids[i] = t.id
	}
	ls, err := s.Listings.Views(ctx, viewer, ids)
	if err != nil {
		return nil, err
	}
	out := []Similar{}
	for _, t := range top {
		if l, ok := ls[t.id]; ok {
			out = append(out, Similar{Score: t.score, Listing: l})
		}
	}
	return out, nil
}

func ptr[T any](v T) *T { return &v }

// ------------------------------------------------------- claims bridge

// PairScore returns the stored suggestion for a lost/found pair, if any.
func (s *Service) PairScore(ctx context.Context, lost, found uuid.UUID) (score int, matchID uuid.UUID, ok bool, err error) {
	m, err := s.q.GetMatchByPair(ctx, sqlc.GetMatchByPairParams{LostID: lost, FoundID: found})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, uuid.Nil, false, nil
	}
	if err != nil {
		return 0, uuid.Nil, false, err
	}
	return int(m.Score), m.ID, true, nil
}

// SetPairStatus marks a pair confirmed (ownership verified through a claim)
// or rejected (the claim was rejected), inside the caller's transaction.
func (s *Service) SetPairStatus(ctx context.Context, q *sqlc.Queries, lost, found uuid.UUID, status string) error {
	_, err := q.SetMatchStatus(ctx, sqlc.SetMatchStatusParams{LostID: lost, FoundID: found, Status: status})
	return err
}

// Quality shows how suggestions per score band turned out, so staff can tune
// MATCH_WEIGHTS and the notify threshold with data.
type Quality struct {
	Buckets    []QualityBucket `json:"buckets"`
	Reasons    []ReportReason  `json:"reasons"`
	Weights    Weights         `json:"weights"`
	MinScore   int             `json:"min_score"`   // suggestions below are not stored
	EmailScore int             `json:"email_score"` // suggestions from here are emailed
}

type QualityBucket struct {
	From        int `json:"from"`
	Suggestions int `json:"suggestions"`
	Confirmed   int `json:"confirmed"`
	Reported    int `json:"reported"`
}

type ReportReason struct {
	Reason   string `json:"reason"`
	Reports  int    `json:"reports"`
	AvgScore int    `json:"avg_score"`
}

func (s *Service) Quality(ctx context.Context) (Quality, error) {
	bs, err := s.q.MatchScoreBuckets(ctx)
	if err != nil {
		return Quality{}, err
	}
	rs, err := s.q.MatchReportReasons(ctx)
	if err != nil {
		return Quality{}, err
	}
	out := Quality{Buckets: make([]QualityBucket, len(bs)), Reasons: make([]ReportReason, len(rs)), Weights: s.Config.Weights, MinScore: s.Config.MinScore, EmailScore: s.Config.EmailScore}
	for i, b := range bs {
		out.Buckets[i] = QualityBucket{From: int(b.Bucket), Suggestions: int(b.Suggestions), Confirmed: int(b.Confirmed), Reported: int(b.Reported)}
	}
	for i, r := range rs {
		out.Reasons[i] = ReportReason{Reason: r.Reason, Reports: int(r.Reports), AvgScore: int(r.AvgScore)}
	}
	return out, nil
}
