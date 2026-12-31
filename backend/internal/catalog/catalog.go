// Package catalog serves reference data: item categories and the regions
// of Uzbekistan, with names in every supported language.
package catalog

import (
	"context"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
)

type Names struct {
	UZ string `json:"uz"`
	RU string `json:"ru"`
	EN string `json:"en"`
}

func (n Names) In(l i18n.Lang) string {
	switch l {
	case i18n.RU:
		return n.RU
	case i18n.EN:
		return n.EN
	}
	return n.UZ
}

type Category struct {
	ID        int16  `json:"id"`
	Slug      string `json:"slug"`
	Icon      string `json:"icon"`
	Names     Names  `json:"names"`
	Sensitive bool   `json:"sensitive"`
}

type Region struct {
	ID    int16   `json:"id"`
	Slug  string  `json:"slug"`
	Names Names   `json:"names"`
	Lat   float64 `json:"lat"`
	Lng   float64 `json:"lng"`
}

// DistanceKm is the great-circle distance between two region centres.
func DistanceKm(a, b Region) float64 {
	const r = 6371.0
	rad := math.Pi / 180
	dLat, dLng := (b.Lat-a.Lat)*rad, (b.Lng-a.Lng)*rad
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * r * math.Asin(math.Sqrt(h))
}

// Service caches the (rarely changing) reference tables in memory.
type Service struct {
	q   *sqlc.Queries
	ttl time.Duration

	mu        sync.RWMutex
	loadedAt  time.Time
	cats      []Category
	regions   []Region
	catByID   map[int16]Category
	catBySlug map[string]Category
	regByID   map[int16]Region
	regBySlug map[string]Region
}

func NewService(q *sqlc.Queries) *Service { return &Service{q: q, ttl: 5 * time.Minute} }

func (s *Service) load(ctx context.Context) error {
	s.mu.RLock()
	fresh := !s.loadedAt.IsZero() && time.Since(s.loadedAt) < s.ttl
	s.mu.RUnlock()
	if fresh {
		return nil
	}
	cs, err := s.q.ListCategories(ctx)
	if err != nil {
		return err
	}
	rs, err := s.q.ListRegions(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cats, s.regions = make([]Category, 0, len(cs)), make([]Region, 0, len(rs))
	s.catByID, s.catBySlug = map[int16]Category{}, map[string]Category{}
	s.regByID, s.regBySlug = map[int16]Region{}, map[string]Region{}
	for _, c := range cs {
		v := Category{ID: c.ID, Slug: c.Slug, Icon: c.Icon, Names: Names{c.NameUz, c.NameRu, c.NameEn}, Sensitive: c.Sensitive}
		s.cats = append(s.cats, v)
		s.catByID[v.ID], s.catBySlug[v.Slug] = v, v
	}
	for _, r := range rs {
		v := Region{ID: r.ID, Slug: r.Slug, Names: Names{r.NameUz, r.NameRu, r.NameEn}, Lat: r.Lat, Lng: r.Lng}
		s.regions = append(s.regions, v)
		s.regByID[v.ID], s.regBySlug[v.Slug] = v, v
	}
	s.loadedAt = time.Now()
	return nil
}

func (s *Service) Categories(ctx context.Context) ([]Category, error) {
	if err := s.load(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cats, nil
}

func (s *Service) Regions(ctx context.Context) ([]Region, error) {
	if err := s.load(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.regions, nil
}

func (s *Service) CategoryBySlug(ctx context.Context, slug string) (Category, bool) {
	if s.load(ctx) != nil {
		return Category{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.catBySlug[slug]
	return c, ok
}

func (s *Service) RegionBySlug(ctx context.Context, slug string) (Region, bool) {
	if s.load(ctx) != nil {
		return Region{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.regBySlug[slug]
	return r, ok
}

func (s *Service) Category(ctx context.Context, id int16) Category {
	_ = s.load(ctx)
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.catByID[id]
}

func (s *Service) Region(ctx context.Context, id int16) Region {
	_ = s.load(ctx)
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.regByID[id]
}

// ---------------------------------------------------------------- HTTP

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Routes(r chi.Router) {
	r.Get("/categories", h.categories)
	r.Get("/regions", h.regions)
}

type listResponse[T any] struct {
	Items []T `json:"items"`
}

func (h *Handler) categories(w http.ResponseWriter, r *http.Request) {
	cs, err := h.svc.Categories(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	httpx.JSON(w, http.StatusOK, listResponse[Category]{cs})
}

func (h *Handler) regions(w http.ResponseWriter, r *http.Request) {
	rs, err := h.svc.Regions(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	httpx.JSON(w, http.StatusOK, listResponse[Region]{rs})
}
