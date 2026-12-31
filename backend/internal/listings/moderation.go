package listings

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

// Report reasons (also the reasons a moderator gives for a removal).
var ReportReasons = map[string]bool{
	"spam": true, "fake": true, "scam": true, "prohibited": true, "offensive": true,
	"contact_info": true, "duplicate": true, "other": true,
}

// Report statuses.
const (
	ReportOpen      = "open"
	ReportActioned  = "actioned"
	ReportDismissed = "dismissed"
)

// Notification kinds.
const (
	KindRemoved  = "listing.removed"
	KindRestored = "listing.restored"
)

var (
	ErrOwnListing = httpx.NewError(http.StatusUnprocessableEntity, "cannot_report", "O'z e'loningiz ustidan shikoyat qila olmaysiz")
	ErrNotRemoved = httpx.NewError(http.StatusConflict, "listing_not_removed", "E'lon olib tashlanmagan")
)

// Report flags a listing for moderators. A second report by the same person
// is accepted once.
func (s *Service) Report(ctx context.Context, p auth.Principal, id uuid.UUID, reason, note string) error {
	v := validate.New()
	v.Check(ReportReasons[reason], "reason", "Noto'g'ri qiymat")
	v.Length("note", note, 0, 500)
	if err := v.Err(); err != nil {
		return err
	}
	row, err := s.q.GetListing(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.Status == StatusRemoved) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if row.OwnerID == p.UserID {
		return ErrOwnListing
	}
	return database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		n, err := q.CreateListingReport(ctx, sqlc.CreateListingReportParams{ListingID: id, ReporterID: &p.UserID, Reason: reason, Note: optionalText(note)})
		if err != nil || n == 0 {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingReported, TargetType: "listing", TargetID: id.String(),
			Metadata: map[string]any{"reason": reason}})
	})
}

type ReportView struct {
	ID         uuid.UUID  `json:"id"`
	ReporterID *uuid.UUID `json:"reporter_id"` // null: automatic flag
	Reason     string     `json:"reason"`
	Note       *string    `json:"note"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	ReviewedAt *time.Time `json:"reviewed_at"`
}

// QueueItem is a listing with reports, for the moderation queue.
type QueueItem struct {
	Listing Listing   `json:"listing"`
	Reports int       `json:"reports"`
	Reasons []string  `json:"reasons"`
	FirstAt time.Time `json:"first_at"`
	LastAt  time.Time `json:"last_at"`
	// Priority orders the queue (scam/prohibited weigh most); it never
	// hides a listing by itself. AutoFlagged: a system flag is among them.
	Priority    int  `json:"priority"`
	AutoFlagged bool `json:"auto_flagged"`
}

// StaffReported lists listings with reports in status (open by default),
// most reported first.
func (s *Service) StaffReported(ctx context.Context, status string, page int) ([]QueueItem, bool, error) {
	if status == "" {
		status = ReportOpen
	}
	if status != ReportOpen && status != ReportActioned && status != ReportDismissed {
		return nil, false, validationFail("status")
	}
	page = max(page, 1)
	const size = 30
	rows, err := s.q.ListReportedListings(ctx, sqlc.ListReportedListingsParams{Status: status, Lim: size + 1, Off: int32((page - 1) * size)})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > size
	if more {
		rows = rows[:size]
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.ListingID
	}
	ls, err := s.moderationViews(ctx, ids)
	if err != nil {
		return nil, false, err
	}
	out := make([]QueueItem, 0, len(rows))
	for _, r := range rows {
		l, ok := ls[r.ListingID]
		if !ok {
			continue // deleted by its owner meanwhile
		}
		out = append(out, QueueItem{Listing: l, Reports: int(r.Reports), Reasons: r.Reasons, FirstAt: r.FirstAt, LastAt: r.LastAt, Priority: int(r.Priority), AutoFlagged: r.AutoFlagged})
	}
	return out, more, nil
}

func (s *Service) moderationViews(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Listing, error) {
	out := map[uuid.UUID]Listing{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.ListListingsByIDsForStaff(ctx, ids)
	if err != nil {
		return nil, err
	}
	ls, err := s.renderAs(ctx, nil, rows, viewModerate)
	if err != nil {
		return nil, err
	}
	for _, l := range ls {
		out[l.ID] = l
	}
	return out, nil
}

type StaffListing struct {
	Listing Listing      `json:"listing"`
	Reports []ReportView `json:"reports"`
}

// StaffGet is the moderator's view: photos and reports, never private details.
func (s *Service) StaffGet(ctx context.Context, id uuid.UUID) (StaffListing, error) {
	ls, err := s.moderationViews(ctx, []uuid.UUID{id})
	if err != nil {
		return StaffListing{}, err
	}
	l, ok := ls[id]
	if !ok {
		return StaffListing{}, ErrNotFound
	}
	rs, err := s.q.ListReportsForListing(ctx, id)
	if err != nil {
		return StaffListing{}, err
	}
	out := StaffListing{Listing: l, Reports: make([]ReportView, len(rs))}
	for i, r := range rs {
		out.Reports[i] = ReportView{ID: r.ID, ReporterID: r.ReporterID, Reason: r.Reason, Note: r.Note, Status: r.Status, CreatedAt: r.CreatedAt, ReviewedAt: r.ReviewedAt}
	}
	return out, nil
}

// Remove takes a listing down (moderator, audited). Open reports are marked
// actioned, open claims on it are wound up and the owner is told why.
func (s *Service) Remove(ctx context.Context, p auth.Principal, id uuid.UUID, reason, note string) (StaffListing, error) {
	v := validate.New()
	v.Check(ReportReasons[reason], "reason", "Noto'g'ri qiymat")
	v.Length("note", note, 0, 500)
	if err := v.Err(); err != nil {
		return StaffListing{}, err
	}
	if err := s.notOwner(ctx, p, id); err != nil {
		return StaffListing{}, err
	}
	err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		row, err := q.RemoveListing(ctx, sqlc.RemoveListingParams{ID: id, RemovedReason: &reason, RemovedNote: optionalText(note), RemovedBy: &p.UserID})
		if errors.Is(err, pgx.ErrNoRows) {
			if _, err := q.GetListing(ctx, id); errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return ErrNotEditable // already removed
		}
		if err != nil {
			return err
		}
		n, err := q.ReviewListingReports(ctx, sqlc.ReviewListingReportsParams{Status: ReportActioned, ReviewedBy: &p.UserID, ListingID: id})
		if err != nil {
			return err
		}
		if err := s.closed(ctx, q, id); err != nil {
			return err
		}
		if s.notifier != nil {
			if err := s.notifier.Create(ctx, q, row.OwnerID, KindRemoved, map[string]any{"listing_id": id, "listing_title": row.Title, "reason": reason}); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingRemoved, TargetType: "listing", TargetID: id.String(),
			Metadata: map[string]any{"reason": reason, "note": note, "reports_actioned": n}})
	})
	if err != nil {
		return StaffListing{}, err
	}
	return s.StaffGet(ctx, id)
}

// Restore undoes a removal (moderator, audited); matching runs again.
func (s *Service) Restore(ctx context.Context, p auth.Principal, id uuid.UUID) (StaffListing, error) {
	if err := s.notOwner(ctx, p, id); err != nil {
		return StaffListing{}, err
	}
	err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		row, err := q.RestoreListing(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			if _, err := q.GetListing(ctx, id); errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return ErrNotRemoved
		}
		if err != nil {
			return err
		}
		if err := s.changed(ctx, q, id); err != nil {
			return err
		}
		if s.notifier != nil {
			if err := s.notifier.Create(ctx, q, row.OwnerID, KindRestored, map[string]any{"listing_id": id, "listing_title": row.Title}); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingRestored, TargetType: "listing", TargetID: id.String()})
	})
	if err != nil {
		return StaffListing{}, err
	}
	return s.StaffGet(ctx, id)
}

// DismissReports closes the open reports on a listing without action.
func (s *Service) DismissReports(ctx context.Context, p auth.Principal, id uuid.UUID) (StaffListing, error) {
	if err := s.notOwner(ctx, p, id); err != nil {
		return StaffListing{}, err
	}
	err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		n, err := q.ReviewListingReports(ctx, sqlc.ReviewListingReportsParams{Status: ReportDismissed, ReviewedBy: &p.UserID, ListingID: id})
		if err != nil || n == 0 {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingReportsDismissed, TargetType: "listing", TargetID: id.String(),
			Metadata: map[string]any{"reports": n}})
	})
	if err != nil {
		return StaffListing{}, err
	}
	return s.StaffGet(ctx, id)
}

// notOwner refuses moderators acting on their own listing.
func (s *Service) notOwner(ctx context.Context, p auth.Principal, id uuid.UUID) error {
	row, err := s.q.GetListing(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if row.OwnerID == p.UserID {
		return auth.ErrOwnCase
	}
	return nil
}

type Stats struct {
	ActiveLost  int `json:"active_lost"`
	ActiveFound int `json:"active_found"`
	Returned    int `json:"returned"`
	Removed     int `json:"removed"`
	New7d       int `json:"new_7d"`
	Reported    int `json:"reported"`
	OpenAppeals int `json:"open_appeals"`
}

func (s *Service) Stats(ctx context.Context) (Stats, error) {
	r, err := s.q.ListingStats(ctx)
	if err != nil {
		return Stats{}, err
	}
	appeals, err := s.q.CountOpenAppeals(ctx)
	return Stats{ActiveLost: int(r.ActiveLost), ActiveFound: int(r.ActiveFound), Returned: int(r.Returned), Removed: int(r.Removed), New7d: int(r.New7d),
		Reported: int(r.Reported), OpenAppeals: int(appeals)}, err
}

func validationFail(field string) error {
	v := validate.New()
	v.Fail(field, "Noto'g'ri qiymat")
	return v.Err()
}

func optionalText(s string) *string {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}
	return &s
}
