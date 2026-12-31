// Package listings manages lost and found item listings and their photos.
package listings

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/catalog"
	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
	"github.com/topamiz/topamiz/backend/internal/platform/imaging"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
	"github.com/topamiz/topamiz/backend/internal/platform/secretbox"
	"github.com/topamiz/topamiz/backend/internal/platform/storage"
	"github.com/topamiz/topamiz/backend/internal/platform/textnorm"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
	"github.com/topamiz/topamiz/backend/internal/users"
)

const (
	KindLost  = "lost"
	KindFound = "found"

	StatusActive  = "active"
	StatusClosed  = "closed"
	StatusRemoved = "removed"

	// TTL is how long a listing stays in the public feed before it must be renewed.
	TTL       = 60 * 24 * time.Hour
	MaxImages = 6
	// MaxAge rejects event dates older than this (typos like 1925).
	MaxAge = 3 * 365 * 24 * time.Hour

	maxPerDay = 20
	pageSize  = 24
	maxPage   = 48
)

var closeReasons = map[string]bool{"returned": true, "self_resolved": true, "not_relevant": true}

var imageOpts = imaging.Options{MaxBytes: 10 << 20, MinSide: 200}
var imageVariants = []imaging.Variant{{MaxSide: 1600, Quality: 82}, {MaxSide: 480, Quality: 78}}

// ChangeHook is told, inside the same transaction, that a listing was
// created or changed so it can be (re)matched. Implemented by matching.
type ChangeHook interface {
	ListingChanged(ctx context.Context, q *sqlc.Queries, id uuid.UUID) error
}

// ClosedHook is told, inside the same transaction, that a listing was
// closed or deleted, so open ownership claims can be wound up. Implemented
// by claims; set with SetClosedHook because claims depends on listings.
type ClosedHook interface {
	ListingClosed(ctx context.Context, q *sqlc.Queries, id uuid.UUID) error
}

// SetClosedHook must be called before serving requests.
func (s *Service) SetClosedHook(h ClosedHook) { s.closedHook = h }

func (s *Service) closed(ctx context.Context, q *sqlc.Queries, id uuid.UUID) error {
	if s.closedHook == nil {
		return nil
	}
	return s.closedHook.ListingClosed(ctx, q, id)
}

// Profiles is the slice of the users module that listings needs.
type Profiles interface {
	PublicProfiles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]users.PublicProfile, error)
}

type Deps struct {
	Pool     *pgxpool.Pool
	Catalog  *catalog.Service
	Profiles Profiles
	Storage  storage.Storage
	Audit    *audit.Recorder
	Limits   ratelimit.Store
	Secret   []byte // signs image URLs
	Hook     ChangeHook
	Notifier Notifier
	Box      *secretbox.Box // private details at rest
	Log      *slog.Logger
	Now      func() time.Time
}

// Notifier tells owners about moderation decisions (notifications module).
type Notifier interface {
	Create(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, kind string, data any) error
}

type Service struct {
	pool       *pgxpool.Pool
	q          *sqlc.Queries
	cat        *catalog.Service
	profiles   Profiles
	store      storage.Storage
	audit      *audit.Recorder
	limits     ratelimit.Store
	sign       signer
	hook       ChangeHook
	closedHook ClosedHook
	notifier   Notifier
	box        *secretbox.Box
	log        *slog.Logger
	now        func() time.Time
}

func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &Service{
		pool: d.Pool, q: sqlc.New(d.Pool), cat: d.Catalog, profiles: d.Profiles, store: d.Storage,
		audit: d.Audit, limits: d.Limits, sign: newSigner(d.Secret), hook: d.Hook, notifier: d.Notifier, box: d.Box, log: d.Log, now: d.Now,
	}
}

// ------------------------------------------------------------------ input

type Input struct {
	Kind           string // create only
	Title          string
	Description    string
	Category       string // slug
	Region         string // slug
	Place          string
	OccurredOn     string // YYYY-MM-DD
	Color          *string
	Brand          *string
	PrivateDetails string
}

type cleanInput struct {
	title, description, place, private string
	categoryID, regionID               int16
	occurredOn                         time.Time
	color, brand                       *string
}

// searchText is the folded public text used by keyword search. It never
// includes private_details.
func (c cleanInput) searchText() string {
	parts := []string{c.title, c.place, c.description}
	if c.brand != nil {
		parts = append(parts, *c.brand)
	}
	if c.color != nil {
		parts = append(parts, *c.color)
	}
	return textnorm.Fold(strings.Join(parts, " "))
}

func squash(s string) string { return strings.Join(strings.Fields(s), " ") }

func optional(p *string) *string {
	if p == nil {
		return nil
	}
	v := squash(*p)
	if v == "" {
		return nil
	}
	return &v
}

func (s *Service) validate(ctx context.Context, in Input, create bool) (cleanInput, error) {
	v := validate.New()
	c := cleanInput{
		title: squash(in.Title), description: strings.TrimSpace(in.Description), place: squash(in.Place),
		private: strings.TrimSpace(in.PrivateDetails), color: optional(in.Color), brand: optional(in.Brand),
	}
	if create {
		v.Check(in.Kind == KindLost || in.Kind == KindFound, "kind", "Noto'g'ri qiymat")
	}
	v.Required("title", c.title)
	v.Length("title", c.title, 3, 120)
	v.Length("description", c.description, 0, 4000)
	v.Length("place", c.place, 0, 200)
	// Public text: no card or phone numbers (D7, business rule 1).
	v.NoContact("title", c.title)
	v.NoContact("description", c.description)
	v.NoContact("place", c.place)
	v.Length("private_details", c.private, 0, 2000)
	if c.color != nil {
		v.Length("color", *c.color, 1, 40)
	}
	if c.brand != nil {
		v.Length("brand", *c.brand, 1, 60)
	}
	if cat, ok := s.cat.CategoryBySlug(ctx, in.Category); ok {
		c.categoryID = cat.ID
	} else {
		v.Fail("category", "Noto'g'ri qiymat")
	}
	if reg, ok := s.cat.RegionBySlug(ctx, in.Region); ok {
		c.regionID = reg.ID
	} else {
		v.Fail("region", "Noto'g'ri qiymat")
	}
	if d, err := time.Parse(time.DateOnly, in.OccurredOn); err != nil {
		v.Fail("occurred_on", "Noto'g'ri sana")
	} else {
		now := s.now()
		switch {
		case d.After(now.Add(24 * time.Hour)): // a day of slack for time zones
			v.Fail("occurred_on", "Sana kelajakda bo'lishi mumkin emas")
		case d.Before(now.Add(-MaxAge)):
			v.Fail("occurred_on", "Noto'g'ri sana")
		}
		c.occurredOn = d
	}
	return c, v.Err()
}

// ------------------------------------------------------------------ commands

func (s *Service) Create(ctx context.Context, p auth.Principal, in Input) (Listing, error) {
	c, err := s.validate(ctx, in, true)
	if err != nil {
		return Listing{}, err
	}
	profs, err := s.profiles.PublicProfiles(ctx, []uuid.UUID{p.UserID})
	if err != nil {
		return Listing{}, err
	}
	if prof, ok := profs[p.UserID]; !ok || !prof.EmailVerified {
		return Listing{}, ErrEmailNotVerified
	}
	if n, _, err := s.limits.Hit(ctx, "listing-create:"+p.UserID.String(), 24*time.Hour); err == nil && n > maxPerDay {
		return Listing{}, ErrTooManyListings
	}

	newID := uuid.New()
	enc, err := s.sealPrivate(newID, c.private)
	if err != nil {
		return Listing{}, err
	}
	var row sqlc.Listing
	err = database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		row, err = q.CreateListing(ctx, sqlc.CreateListingParams{
			ID: newID, OwnerID: p.UserID, Kind: in.Kind, Title: c.title, Description: c.description,
			CategoryID: c.categoryID, RegionID: c.regionID, Place: c.place, OccurredOn: c.occurredOn,
			Color: c.color, Brand: c.brand, PrivateDetailsEnc: enc, ExpiresAt: s.now().Add(TTL), SearchText: c.searchText(),
		})
		if err != nil {
			return err
		}
		if err := s.changed(ctx, q, row.ID); err != nil {
			return err
		}
		if err := s.screen(ctx, q, row.ID, c); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingCreated, TargetType: "listing", TargetID: row.ID.String(),
			Metadata: map[string]any{"kind": row.Kind}})
	})
	if err != nil {
		return Listing{}, err
	}
	return s.render(ctx, &p, row)
}

// screen flags a listing whose public text names a prohibited item for
// moderator review. It never blocks or hides the listing: a lost hunting
// rifle licence or a found pill box are legitimate.
func (s *Service) screen(ctx context.Context, q *sqlc.Queries, id uuid.UUID, c cleanInput) error {
	word := ProhibitedMatch(c.title, c.description)
	if word == "" {
		return nil
	}
	if err := q.FlagListing(ctx, sqlc.FlagListingParams{ListingID: id, Note: optionalText("auto: " + word)}); err != nil {
		return err
	}
	return s.audit.Record(ctx, q, audit.Entry{Action: audit.ListingAutoFlagged, TargetType: "listing", TargetID: id.String(), Metadata: map[string]any{"word": word}})
}

func (s *Service) changed(ctx context.Context, q *sqlc.Queries, id uuid.UUID) error {
	if s.hook == nil {
		return nil
	}
	return s.hook.ListingChanged(ctx, q, id)
}

// owned loads a listing that p may manage.
func (s *Service) owned(ctx context.Context, p auth.Principal, id uuid.UUID) (sqlc.Listing, error) {
	row, err := s.q.GetListing(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.Listing{}, ErrNotFound
	}
	if err != nil {
		return sqlc.Listing{}, err
	}
	if row.OwnerID != p.UserID {
		// Removed listings stay hidden; others reveal nothing more than "not yours".
		if row.Status == StatusRemoved {
			return sqlc.Listing{}, ErrNotFound
		}
		return sqlc.Listing{}, ErrNotOwner
	}
	return row, nil
}

func (s *Service) Update(ctx context.Context, p auth.Principal, id uuid.UUID, in Input) (Listing, error) {
	row, err := s.owned(ctx, p, id)
	if err != nil {
		return Listing{}, err
	}
	if row.Status == StatusRemoved {
		return Listing{}, ErrNotEditable
	}
	c, err := s.validate(ctx, in, false)
	if err != nil {
		return Listing{}, err
	}
	enc, err := s.sealPrivate(id, c.private)
	if err != nil {
		return Listing{}, err
	}
	err = database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		row, err = q.UpdateListing(ctx, sqlc.UpdateListingParams{
			ID: id, Title: c.title, Description: c.description, CategoryID: c.categoryID, RegionID: c.regionID,
			Place: c.place, OccurredOn: c.occurredOn, Color: c.color, Brand: c.brand, PrivateDetailsEnc: enc, SearchText: c.searchText(),
		})
		if err != nil {
			return err
		}
		if err := s.changed(ctx, q, id); err != nil {
			return err
		}
		if err := s.screen(ctx, q, id, c); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingUpdated, TargetType: "listing", TargetID: id.String()})
	})
	if err != nil {
		return Listing{}, err
	}
	return s.render(ctx, &p, row)
}

func (s *Service) Close(ctx context.Context, p auth.Principal, id uuid.UUID, reason string) (Listing, error) {
	v := validate.New()
	v.Check(closeReasons[reason], "reason", "Noto'g'ri qiymat")
	if err := v.Err(); err != nil {
		return Listing{}, err
	}
	if _, err := s.owned(ctx, p, id); err != nil {
		return Listing{}, err
	}
	var row sqlc.Listing
	err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		row, err = q.CloseListing(ctx, sqlc.CloseListingParams{ID: id, CloseReason: &reason})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotActive
		}
		if err != nil {
			return err
		}
		if err := s.closed(ctx, q, id); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingClosed, TargetType: "listing", TargetID: id.String(),
			Metadata: map[string]any{"reason": reason}})
	})
	if err != nil {
		return Listing{}, err
	}
	return s.render(ctx, &p, row)
}

// CloseReturned closes the given listings as "returned" after a completed
// handover, inside the caller's transaction. Listings that are no longer
// active are skipped.
func (s *Service) CloseReturned(ctx context.Context, q *sqlc.Queries, ids []uuid.UUID) error {
	reason := "returned"
	for _, id := range ids {
		if _, err := q.CloseListing(ctx, sqlc.CloseListingParams{ID: id, CloseReason: &reason}); errors.Is(err, pgx.ErrNoRows) {
			continue
		} else if err != nil {
			return err
		}
		if err := s.closed(ctx, q, id); err != nil {
			return err
		}
		if err := s.audit.Record(ctx, q, audit.Entry{Action: audit.ListingClosed, TargetType: "listing", TargetID: id.String(),
			Metadata: map[string]any{"reason": reason, "by": "handover"}}); err != nil {
			return err
		}
	}
	return nil
}

// Reopen reactivates a closed listing, or renews an expired one, for another TTL.
func (s *Service) Reopen(ctx context.Context, p auth.Principal, id uuid.UUID) (Listing, error) {
	if _, err := s.owned(ctx, p, id); err != nil {
		return Listing{}, err
	}
	var row sqlc.Listing
	err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		row, err = q.ReopenListing(ctx, sqlc.ReopenListingParams{ID: id, ExpiresAt: s.now().Add(TTL)})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotEditable
		}
		if err != nil {
			return err
		}
		if err := s.changed(ctx, q, id); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingReopened, TargetType: "listing", TargetID: id.String()})
	})
	if err != nil {
		return Listing{}, err
	}
	return s.render(ctx, &p, row)
}

// Delete hides the listing for good. Rows and photos are kept for
// moderation and disputes; image URLs stop working immediately.
func (s *Service) Delete(ctx context.Context, p auth.Principal, id uuid.UUID) error {
	if _, err := s.owned(ctx, p, id); err != nil {
		return err
	}
	return database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if _, err := q.SoftDeleteListing(ctx, id); err != nil {
			return err
		}
		if err := s.closed(ctx, q, id); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.ListingDeleted, TargetType: "listing", TargetID: id.String()})
	})
}

// ------------------------------------------------------------------ images

func (s *Service) AddImage(ctx context.Context, p auth.Principal, id uuid.UUID, r io.Reader) (Image, error) {
	row, err := s.owned(ctx, p, id)
	if err != nil {
		return Image{}, err
	}
	if row.Status == StatusRemoved {
		return Image{}, ErrNotEditable
	}
	if n, err := s.q.CountListingImages(ctx, id); err != nil {
		return Image{}, err
	} else if n >= MaxImages {
		return Image{}, ErrTooManyImages
	}
	out, err := imaging.Process(r, imageOpts, imageVariants)
	if err != nil {
		if errors.Is(err, imaging.ErrTooLarge) || errors.Is(err, imaging.ErrUnsupported) || errors.Is(err, imaging.ErrDimensions) {
			return Image{}, ErrBadImage
		}
		return Image{}, err
	}
	base := "listings/" + id.String() + "/" + uuid.NewString()
	full, thumb := base+".jpg", base+"_thumb.jpg"
	if err := s.store.Put(ctx, full, bytes.NewReader(out[0].Data), int64(len(out[0].Data)), "image/jpeg"); err != nil {
		return Image{}, err
	}
	if err := s.store.Put(ctx, thumb, bytes.NewReader(out[1].Data), int64(len(out[1].Data)), "image/jpeg"); err != nil {
		_ = s.store.Delete(ctx, full)
		return Image{}, err
	}
	img, err := s.q.AddListingImage(ctx, sqlc.AddListingImageParams{
		ListingID: id, KeyFull: full, KeyThumb: thumb, Width: int32(out[0].Width), Height: int32(out[0].Height),
	})
	if err != nil {
		_ = s.store.Delete(ctx, full)
		_ = s.store.Delete(ctx, thumb)
		return Image{}, err
	}
	// Re-check the cap after insert: two concurrent uploads could both pass the first check.
	if n, err := s.q.CountListingImages(ctx, id); err == nil && n > MaxImages {
		_ = s.removeImage(ctx, id, img.ID)
		return Image{}, ErrTooManyImages
	}
	return s.image(img), nil
}

func (s *Service) DeleteImage(ctx context.Context, p auth.Principal, id, imageID uuid.UUID) error {
	if _, err := s.owned(ctx, p, id); err != nil {
		return err
	}
	return s.removeImage(ctx, id, imageID)
}

func (s *Service) removeImage(ctx context.Context, id, imageID uuid.UUID) error {
	img, err := s.q.DeleteListingImage(ctx, sqlc.DeleteListingImageParams{ID: imageID, ListingID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrImageNotFound
	}
	if err != nil {
		return err
	}
	for _, k := range []string{img.KeyFull, img.KeyThumb} {
		if err := s.store.Delete(ctx, k); err != nil {
			s.log.WarnContext(ctx, "listing image object not deleted", "key", k, "err", err)
		}
	}
	return nil
}

// OpenImage streams an image for a signed URL. The listing must still exist.
func (s *Service) OpenImage(ctx context.Context, imageID uuid.UUID, size, exp, sig string) (*storage.Object, error) {
	if (size != "full" && size != "thumb") || !s.sign.valid(imageID, size, exp, sig, s.now()) {
		return nil, ErrImageNotFound
	}
	img, err := s.q.GetListingImage(ctx, imageID)
	if err != nil {
		return nil, ErrImageNotFound
	}
	if _, err := s.q.GetListing(ctx, img.ListingID); err != nil {
		return nil, ErrImageNotFound
	}
	key := img.KeyFull
	if size == "thumb" {
		key = img.KeyThumb
	}
	obj, err := s.store.Get(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrImageNotFound
	}
	return obj, err
}

func (s *Service) image(img sqlc.ListingImage) Image {
	now := s.now()
	return Image{ID: img.ID, URL: s.sign.url(img.ID, "full", now), ThumbURL: s.sign.url(img.ID, "thumb", now), Width: int(img.Width), Height: int(img.Height)}
}

// ------------------------------------------------------------------ queries

// Get returns a listing for viewer (nil when anonymous).
func (s *Service) Get(ctx context.Context, viewer *auth.Principal, id uuid.UUID) (Listing, error) {
	row, err := s.q.GetListing(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Listing{}, ErrNotFound
	}
	if err != nil {
		return Listing{}, err
	}
	isOwner := viewer != nil && viewer.UserID == row.OwnerID
	if row.Status == StatusRemoved && !isOwner {
		return Listing{}, ErrNotFound
	}
	return s.render(ctx, viewer, row)
}

type Filter struct {
	Kind, Category, Region, Query string
	DateFrom, DateTo              string // YYYY-MM-DD
	Color                         string // canonical colour, e.g. "black"
	Brand                         string
	Sort                          string // newest (default) | oldest | occurred | relevance
	Page, Limit                   int
}

var sorts = map[string]bool{"": true, "newest": true, "oldest": true, "occurred": true, "relevance": true}

// searchParams turns a filter into the shared WHERE arguments. ok=false
// means the filter cannot match anything (unknown category or region).
type searchArgs struct {
	kind              *string
	categoryID        *int16
	regionID          *int16
	dateFrom, dateTo  pgtype.Date
	patterns, colours []string
	query             string
}

func (s *Service) searchArgs(ctx context.Context, f Filter) (searchArgs, bool, error) {
	v := validate.New()
	a := searchArgs{patterns: []string{}, colours: []string{}}
	if f.Kind == KindLost || f.Kind == KindFound {
		a.kind = &f.Kind
	}
	if f.Category != "" {
		c, ok := s.cat.CategoryBySlug(ctx, f.Category)
		if !ok {
			return a, false, nil
		}
		a.categoryID = &c.ID
	}
	if f.Region != "" {
		r, ok := s.cat.RegionBySlug(ctx, f.Region)
		if !ok {
			return a, false, nil
		}
		a.regionID = &r.ID
	}
	for name, raw := range map[string]string{"date_from": f.DateFrom, "date_to": f.DateTo} {
		if raw == "" {
			continue
		}
		d, err := time.Parse(time.DateOnly, raw)
		if err != nil {
			v.Fail(name, "Noto'g'ri sana")
			continue
		}
		if name == "date_from" {
			a.dateFrom = pgtype.Date{Time: d, Valid: true}
		} else {
			a.dateTo = pgtype.Date{Time: d, Valid: true}
		}
	}
	v.Check(sorts[f.Sort], "sort", "Noto'g'ri qiymat")
	if f.Color != "" {
		words := textnorm.ColourWords(f.Color)
		v.Check(len(words) > 0, "color", "Noto'g'ri qiymat")
		for _, w := range words {
			a.colours = append(a.colours, `\m`+w+`\M`)
		}
	}
	if err := v.Err(); err != nil {
		return a, false, err
	}
	q := textnorm.Fold(f.Query)
	if len([]rune(q)) > 100 {
		q = string([]rune(q)[:100])
	}
	a.query = q
	esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	words := strings.Fields(q + " " + textnorm.Fold(f.Brand))
	if len(words) > 8 {
		words = words[:8]
	}
	for _, w := range words {
		if len([]rune(w)) < 2 { // single letters would match nearly everything
			continue
		}
		a.patterns = append(a.patterns, "%"+esc.Replace(w)+"%")
	}
	return a, true, nil
}

func (s *Service) Search(ctx context.Context, f Filter) (Page, error) {
	page, limit := max(f.Page, 1), f.Limit
	if limit <= 0 {
		limit = pageSize
	}
	limit = min(limit, maxPage)
	a, ok, err := s.searchArgs(ctx, f)
	if err != nil {
		return Page{}, err
	}
	if !ok {
		return Page{Items: []Listing{}, Page: page}, nil
	}
	sort := f.Sort
	if sort == "relevance" && a.query == "" {
		sort = "newest"
	}
	rows, err := s.q.ListPublicListings(ctx, sqlc.ListPublicListingsParams{
		Kind: a.kind, CategoryID: a.categoryID, RegionID: a.regionID, DateFrom: a.dateFrom, DateTo: a.dateTo,
		Patterns: a.patterns, Colors: a.colours, Sort: sort, Query: a.query,
		Lim: int32(limit + 1), Off: int32((page - 1) * limit),
	})
	if err != nil {
		return Page{}, err
	}
	return s.page(ctx, nil, rows, page, limit)
}

// RegionCount is one bubble on the map view.
type RegionCount struct {
	Region RegionRef `json:"region"`
	Lat    float64   `json:"lat"`
	Lng    float64   `json:"lng"`
	Count  int       `json:"count"`
}

// RegionCounts applies the search filters (except region) and counts
// listings per region.
func (s *Service) RegionCounts(ctx context.Context, f Filter) ([]RegionCount, error) {
	f.Region = ""
	a, ok, err := s.searchArgs(ctx, f)
	if err != nil || !ok {
		return []RegionCount{}, err
	}
	rows, err := s.q.CountPublicListingsByRegion(ctx, sqlc.CountPublicListingsByRegionParams{
		Kind: a.kind, CategoryID: a.categoryID, DateFrom: a.dateFrom, DateTo: a.dateTo, Patterns: a.patterns, Colors: a.colours,
	})
	if err != nil {
		return nil, err
	}
	lang := i18n.From(ctx)
	out := make([]RegionCount, 0, len(rows))
	for _, r := range rows {
		reg := s.cat.Region(ctx, r.RegionID)
		out = append(out, RegionCount{Region: RegionRef{ID: reg.ID, Slug: reg.Slug, Name: reg.Names.In(lang), Names: reg.Names}, Lat: reg.Lat, Lng: reg.Lng, Count: int(r.N)})
	}
	return out, nil
}

func (s *Service) Mine(ctx context.Context, p auth.Principal, page int) (Page, error) {
	page = max(page, 1)
	rows, err := s.q.ListOwnerListings(ctx, sqlc.ListOwnerListingsParams{OwnerID: p.UserID, Lim: maxPage + 1, Off: int32((page - 1) * maxPage)})
	if err != nil {
		return Page{}, err
	}
	return s.page(ctx, &p, rows, page, maxPage)
}

func (s *Service) page(ctx context.Context, viewer *auth.Principal, rows []sqlc.Listing, page, limit int) (Page, error) {
	more := len(rows) > limit
	if more {
		rows = rows[:limit]
	}
	items, err := s.renderMany(ctx, viewer, rows)
	if err != nil {
		return Page{}, err
	}
	return Page{Items: items, Page: page, HasMore: more}, nil
}

// ------------------------------------------------------------------ render

func (s *Service) render(ctx context.Context, viewer *auth.Principal, row sqlc.Listing) (Listing, error) {
	out, err := s.renderMany(ctx, viewer, []sqlc.Listing{row})
	if err != nil {
		return Listing{}, err
	}
	return out[0], nil
}

// renderMany builds API views with two extra queries total (images and
// owner profiles), not per listing.
func (s *Service) renderMany(ctx context.Context, viewer *auth.Principal, rows []sqlc.Listing) ([]Listing, error) {
	return s.renderAs(ctx, viewer, rows, viewPublic)
}

// How much of a listing a view reveals.
type viewMode int

const (
	viewPublic      viewMode = iota // owners see their own fields
	viewInvestigate                 // audited dispute work: private details and hidden photos
	viewModerate                    // moderators: photos and removal details, never private details
)

// renderAs with viewInvestigate adds the owner-only fields (private details,
// hidden photos) for audited staff investigations; is_owner stays false.
func (s *Service) renderAs(ctx context.Context, viewer *auth.Principal, rows []sqlc.Listing, mode viewMode) ([]Listing, error) {
	staff := mode == viewInvestigate
	out := make([]Listing, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]uuid.UUID, len(rows))
	owners := make([]uuid.UUID, 0, len(rows))
	seen := map[uuid.UUID]bool{}
	for i, r := range rows {
		ids[i] = r.ID
		if !seen[r.OwnerID] {
			seen[r.OwnerID] = true
			owners = append(owners, r.OwnerID)
		}
	}
	imgs, err := s.q.ListImagesForListings(ctx, ids)
	if err != nil {
		return nil, err
	}
	byListing := map[uuid.UUID][]sqlc.ListingImage{}
	for _, im := range imgs {
		byListing[im.ListingID] = append(byListing[im.ListingID], im)
	}
	profs, err := s.profiles.PublicProfiles(ctx, owners)
	if err != nil {
		return nil, err
	}
	lang := i18n.From(ctx)
	now := s.now()
	for _, r := range rows {
		cat, reg := s.cat.Category(ctx, r.CategoryID), s.cat.Region(ctx, r.RegionID)
		isOwner := viewer != nil && viewer.UserID == r.OwnerID
		l := Listing{
			ID: r.ID, Kind: r.Kind, Status: r.Status, Expired: r.Status == StatusActive && !r.ExpiresAt.After(now),
			Title: r.Title, Description: r.Description,
			Category: CategoryRef{ID: cat.ID, Slug: cat.Slug, Icon: cat.Icon, Name: cat.Names.In(lang), Names: cat.Names, Sensitive: cat.Sensitive},
			Region:   RegionRef{ID: reg.ID, Slug: reg.Slug, Name: reg.Names.In(lang), Names: reg.Names},
			Place:    r.Place, OccurredOn: r.OccurredOn.Format(time.DateOnly), Color: r.Color, Brand: r.Brand,
			Images:    []Image{},
			CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, ExpiresAt: r.ExpiresAt, IsOwner: isOwner,
		}
		if p, ok := profs[r.OwnerID]; ok {
			l.Owner = &p
		}
		// Photos of found documents and cards could be used to impersonate the
		// owner or answer verification questions: only the finder sees them.
		hide := !isOwner && mode == viewPublic && r.Kind == KindFound && cat.Sensitive
		for _, im := range byListing[r.ID] {
			if hide {
				l.ImagesHidden = true
				continue
			}
			l.Images = append(l.Images, s.image(im))
		}
		if isOwner || staff {
			priv, err := s.openPrivate(r)
			if err != nil {
				return nil, err
			}
			l.Private, l.CloseReason, l.ClosedAt = &priv, r.CloseReason, r.ClosedAt
		}
		if isOwner || mode != viewPublic {
			l.CloseReason, l.ClosedAt = r.CloseReason, r.ClosedAt
			l.RemovedReason, l.RemovedNote, l.RemovedAt = r.RemovedReason, r.RemovedNote, r.RemovedAt
		}
		out = append(out, l)
	}
	return out, nil
}
