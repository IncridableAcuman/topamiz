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

// Appeal statuses.
const (
	AppealOpen     = "open"
	AppealAccepted = "accepted" // the listing is restored
	AppealRejected = "rejected" // the removal stands
)

const KindAppealResolved = "listing.appeal_resolved"

var (
	ErrAppealExists   = httpx.NewError(http.StatusConflict, "appeal_exists", "Bu olib tashlash ustidan e'tiroz allaqachon yuborilgan")
	ErrAppealNotFound = httpx.NewError(http.StatusNotFound, "appeal_not_found", "E'tiroz topilmadi")
	ErrAppealClosed   = httpx.NewError(http.StatusConflict, "appeal_closed", "E'tiroz allaqachon ko'rib chiqilgan")
	ErrSameModerator  = httpx.NewError(http.StatusForbidden, "same_moderator", "E'tirozni e'lonni olib tashlagan moderator emas, boshqasi ko'rib chiqadi")
)

type Appeal struct {
	ID         uuid.UUID  `json:"id"`
	ListingID  uuid.UUID  `json:"listing_id"`
	Reason     string     `json:"reason"`
	Evidence   string     `json:"evidence"`
	Status     string     `json:"status"`
	Resolution *string    `json:"resolution"`
	CreatedAt  time.Time  `json:"created_at"`
	ReviewedAt *time.Time `json:"reviewed_at"`
}

func appealView(a sqlc.ListingAppeal) Appeal {
	return Appeal{ID: a.ID, ListingID: a.ListingID, Reason: a.Reason, Evidence: a.Evidence, Status: a.Status,
		Resolution: a.Resolution, CreatedAt: a.CreatedAt, ReviewedAt: a.ReviewedAt}
}

// SubmitAppeal: the owner of a removed listing contests the removal. One
// appeal per removal; the reason is mandatory, evidence optional.
func (s *Service) SubmitAppeal(ctx context.Context, p auth.Principal, id uuid.UUID, reason, evidence string) (Appeal, error) {
	reason, evidence = strings.TrimSpace(reason), strings.TrimSpace(evidence)
	v := validate.New()
	v.Length("reason", reason, 20, 2000)
	v.Length("evidence", evidence, 0, 2000)
	if err := v.Err(); err != nil {
		return Appeal{}, err
	}
	var out sqlc.ListingAppeal
	err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		row, err := q.GetListing(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.OwnerID != p.UserID) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if row.Status != StatusRemoved || row.RemovedAt == nil {
			return ErrNotRemoved
		}
		out, err = q.CreateAppeal(ctx, sqlc.CreateAppealParams{ListingID: id, OwnerID: p.UserID, RemovedAt: *row.RemovedAt, Reason: reason, Evidence: evidence})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAppealExists
		}
		if err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingAppealed, TargetType: "listing", TargetID: id.String(),
			Metadata: map[string]any{"appeal_id": out.ID}})
	})
	return appealView(out), err
}

// MyAppeal returns the latest appeal on the owner's listing.
func (s *Service) MyAppeal(ctx context.Context, p auth.Principal, id uuid.UUID) (Appeal, error) {
	if _, err := s.owned(ctx, p, id); err != nil {
		return Appeal{}, err
	}
	a, err := s.q.LatestAppealForListing(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Appeal{}, ErrAppealNotFound
	}
	if err != nil {
		return Appeal{}, err
	}
	return appealView(a), nil
}

// StaffAppeal is an appeal with the listing as moderators see it.
type StaffAppeal struct {
	Appeal
	Listing Listing `json:"listing"`
}

func (s *Service) StaffAppeals(ctx context.Context, status string, page int) ([]StaffAppeal, bool, error) {
	if status == "" {
		status = AppealOpen
	}
	if status != AppealOpen && status != AppealAccepted && status != AppealRejected {
		return nil, false, validationFail("status")
	}
	page = max(page, 1)
	const size = 30
	rows, err := s.q.ListAppeals(ctx, sqlc.ListAppealsParams{Status: status, Lim: size + 1, Off: int32((page - 1) * size)})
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
	out := make([]StaffAppeal, 0, len(rows))
	for _, r := range rows {
		if l, ok := ls[r.ListingID]; ok {
			out = append(out, StaffAppeal{Appeal: appealView(r), Listing: l})
		}
	}
	return out, more, nil
}

// ResolveAppeal: a moderator other than the one who removed the listing
// accepts (restores the listing) or rejects the appeal. Audited; the owner
// is notified either way.
func (s *Service) ResolveAppeal(ctx context.Context, p auth.Principal, appealID uuid.UUID, outcome, note string) (StaffAppeal, error) {
	note = strings.TrimSpace(note)
	v := validate.New()
	v.Check(outcome == AppealAccepted || outcome == AppealRejected, "outcome", "Noto'g'ri qiymat")
	v.Length("note", note, 0, 1000)
	if outcome == AppealRejected {
		v.Length("note", note, 10, 1000) // the owner is told why
	}
	if err := v.Err(); err != nil {
		return StaffAppeal{}, err
	}
	var a sqlc.ListingAppeal
	err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		cur, err := q.GetAppealForUpdate(ctx, appealID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAppealNotFound
		}
		if err != nil {
			return err
		}
		if cur.Status != AppealOpen {
			return ErrAppealClosed
		}
		row, err := q.GetListing(ctx, cur.ListingID)
		if err != nil {
			return err
		}
		if row.OwnerID == p.UserID {
			return auth.ErrOwnCase
		}
		if row.RemovedBy != nil && *row.RemovedBy == p.UserID {
			return ErrSameModerator
		}
		if a, err = q.ResolveAppeal(ctx, sqlc.ResolveAppealParams{ID: cur.ID, Status: outcome, Resolution: optionalText(note), ReviewedBy: &p.UserID}); err != nil {
			return err
		}
		if outcome == AppealAccepted && row.Status == StatusRemoved {
			if _, err := q.RestoreListing(ctx, row.ID); err != nil {
				return err
			}
			if err := s.changed(ctx, q, row.ID); err != nil {
				return err
			}
		}
		if s.notifier != nil {
			if err := s.notifier.Create(ctx, q, row.OwnerID, KindAppealResolved, map[string]any{
				"listing_id": row.ID, "listing_title": row.Title, "outcome": outcome, "note": note}); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingAppealResolved, TargetType: "listing", TargetID: row.ID.String(),
			Metadata: map[string]any{"appeal_id": a.ID, "outcome": outcome, "note": note}})
	})
	if err != nil {
		return StaffAppeal{}, err
	}
	ls, err := s.moderationViews(ctx, []uuid.UUID{a.ListingID})
	if err != nil {
		return StaffAppeal{}, err
	}
	return StaffAppeal{Appeal: appealView(a), Listing: ls[a.ListingID]}, nil
}

func (s *Service) OpenAppeals(ctx context.Context) (int, error) {
	n, err := s.q.CountOpenAppeals(ctx)
	return int(n), err
}
