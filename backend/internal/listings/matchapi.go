package listings

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// MatchRecord is what the matching module may read about a listing:
// public attributes only — private verification details are not selected.
type MatchRecord struct {
	ID, OwnerID uuid.UUID
	Kind        string
	Active      bool // active, unexpired and not deleted
	Title       string
	Description string
	Place       string
	CategoryID  int16
	RegionID    int16
	OccurredOn  time.Time
	Color       string
	Brand       string
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// MatchRecord loads one listing for matching; ErrNotFound if it never existed.
func (s *Service) MatchRecord(ctx context.Context, id uuid.UUID) (MatchRecord, error) {
	return s.MatchRecordTx(ctx, s.q, id)
}

// MatchRecordTx reads through the caller's transaction. Code holding row
// locks must use it: a second pooled connection can starve the pool when
// many such transactions wait on the same lock.
func (s *Service) MatchRecordTx(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (MatchRecord, error) {
	r, err := q.GetListingForMatch(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return MatchRecord{}, ErrNotFound
	}
	if err != nil {
		return MatchRecord{}, err
	}
	return MatchRecord{
		ID: r.ID, OwnerID: r.OwnerID, Kind: r.Kind, Active: r.Live && r.Status == StatusActive && r.ExpiresAt.After(s.now()),
		Title: r.Title, Description: r.Description, Place: r.Place, CategoryID: r.CategoryID, RegionID: r.RegionID,
		OccurredOn: r.OccurredOn, Color: deref(r.Color), Brand: deref(r.Brand),
	}, nil
}

// CandidateQuery selects active listings to compare with one listing.
type CandidateQuery struct {
	Kind         string
	ExcludeID    uuid.UUID
	ExcludeOwner uuid.UUID // uuid.Nil to keep everyone's
	Categories   []int16
	From, To     time.Time
	Limit        int
}

func (s *Service) MatchCandidates(ctx context.Context, cq CandidateQuery) ([]MatchRecord, error) {
	rows, err := s.q.ListMatchCandidates(ctx, sqlc.ListMatchCandidatesParams{
		Kind: cq.Kind, ExcludeID: cq.ExcludeID, ExcludeOwner: cq.ExcludeOwner, Categories: cq.Categories,
		DateFrom: cq.From, DateTo: cq.To, Lim: int32(cq.Limit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]MatchRecord, len(rows))
	for i, r := range rows {
		out[i] = MatchRecord{
			ID: r.ID, OwnerID: r.OwnerID, Kind: r.Kind, Active: true, Title: r.Title, Description: r.Description, Place: r.Place,
			CategoryID: r.CategoryID, RegionID: r.RegionID, OccurredOn: r.OccurredOn, Color: deref(r.Color), Brand: deref(r.Brand),
		}
	}
	return out, nil
}

// Views renders listings for viewer, keyed by id. Deleted listings and
// others' removed listings are left out.
func (s *Service) Views(ctx context.Context, viewer *auth.Principal, ids []uuid.UUID) (map[uuid.UUID]Listing, error) {
	out := map[uuid.UUID]Listing{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.ListListingsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	keep := rows[:0]
	for _, r := range rows {
		if r.Status == StatusRemoved && (viewer == nil || viewer.UserID != r.OwnerID) {
			continue
		}
		keep = append(keep, r)
	}
	ls, err := s.renderMany(ctx, viewer, keep)
	if err != nil {
		return nil, err
	}
	for _, l := range ls {
		out[l.ID] = l
	}
	return out, nil
}

// OwnedIDs lists the ids of p's listings (not deleted).
func (s *Service) OwnedIDs(ctx context.Context, owner uuid.UUID) ([]uuid.UUID, error) {
	return s.q.ListOwnerListingIDs(ctx, owner)
}

// StaffViews renders listings with owner-only fields for a moderator's
// dispute investigation (callers must audit the access). Deleted listings
// are included.
func (s *Service) StaffViews(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Listing, error) {
	out := map[uuid.UUID]Listing{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.ListListingsByIDsForStaff(ctx, ids)
	if err != nil {
		return nil, err
	}
	ls, err := s.renderAs(ctx, nil, rows, viewInvestigate)
	if err != nil {
		return nil, err
	}
	for _, l := range ls {
		out[l.ID] = l
	}
	return out, nil
}
