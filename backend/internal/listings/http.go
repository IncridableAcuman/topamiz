package listings

import (
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
)

type Handler struct {
	svc    *Service
	authn  *auth.Authenticator
	limits ratelimit.Store
}

func NewHandler(svc *Service, authn *auth.Authenticator, limits ratelimit.Store) *Handler {
	return &Handler{svc: svc, authn: authn, limits: limits}
}

// Routes mounts listing endpoints under /api/v1.
func (h *Handler) Routes(r chi.Router) {
	r.Get("/listings", h.search)
	r.Get("/listings/stats/regions", h.regionStats)
	r.With(h.authn.Optional).Get("/listings/{id}", h.get)
	r.Get("/listing-images/{imageID}/{size}", h.image)

	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required)
		r.Get("/me/listings", h.mine)
		r.Post("/listings", h.create)
		r.Patch("/listings/{id}", h.update)
		r.Post("/listings/{id}/close", h.close)
		r.Post("/listings/{id}/reopen", h.reopen)
		r.Delete("/listings/{id}", h.delete)
		r.With(ratelimit.PerIP(h.limits, "listing-images", 60, time.Hour)).Post("/listings/{id}/images", h.addImage)
		r.Delete("/listings/{id}/images/{imageID}", h.deleteImage)
		r.With(ratelimit.PerIP(h.limits, "listing-reports", 30, time.Hour)).Post("/listings/{id}/report", h.report)
		r.Get("/listings/{id}/appeal", h.myAppeal)
		r.With(ratelimit.PerIP(h.limits, "listing-appeals", 10, time.Hour)).Post("/listings/{id}/appeal", h.appeal)
	})
	r.Get("/policy/prohibited", h.policy)
	h.staffRoutes(r)
}

type body struct {
	Kind           string  `json:"kind"`
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	Category       string  `json:"category"`
	Region         string  `json:"region"`
	Place          string  `json:"place"`
	OccurredOn     string  `json:"occurred_on"`
	Color          *string `json:"color"`
	Brand          *string `json:"brand"`
	PrivateDetails string  `json:"private_details"`
}

func (h *Handler) staffRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required, auth.RequireRole(auth.RoleAdmin, auth.RoleModerator))
		r.Get("/admin/listings/reported", h.staffReported)
		r.Get("/admin/listings/{id}", h.staffGet)
		r.Post("/admin/listings/{id}/remove", h.staffRemove)
		r.Post("/admin/listings/{id}/restore", h.staffRestore)
		r.Post("/admin/listings/{id}/dismiss-reports", h.staffDismiss)
		r.Get("/admin/appeals", h.staffAppeals)
		r.Post("/admin/appeals/{id}/resolve", h.staffResolveAppeal)
	})
}

func (h *Handler) policy(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]any{"items": Prohibited})
}

func (h *Handler) myAppeal(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r, "id")
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	a, err := h.svc.MyAppeal(r.Context(), auth.MustPrincipal(r.Context()), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, a)
}

func (h *Handler) appeal(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r, "id")
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	var in struct {
		Reason   string `json:"reason"`
		Evidence string `json:"evidence"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	a, err := h.svc.SubmitAppeal(r.Context(), auth.MustPrincipal(r.Context()), id, in.Reason, in.Evidence)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, a)
}

func (h *Handler) staffAppeals(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	items, more, err := h.svc.StaffAppeals(r.Context(), r.URL.Query().Get("status"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items, "page": max(page, 1), "has_more": more})
}

func (h *Handler) staffResolveAppeal(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r, "id")
	if !ok {
		httpx.WriteError(w, r, ErrAppealNotFound)
		return
	}
	var in struct {
		Outcome string `json:"outcome"`
		Note    string `json:"note"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.svc.ResolveAppeal(r.Context(), auth.MustPrincipal(r.Context()), id, in.Outcome, in.Note)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) report(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r, "id")
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	var in struct {
		Reason string `json:"reason"`
		Note   string `json:"note"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := h.svc.Report(r.Context(), auth.MustPrincipal(r.Context()), id, in.Reason, in.Note); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) staffReported(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	items, more, err := h.svc.StaffReported(r.Context(), r.URL.Query().Get("status"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items, "page": max(page, 1), "has_more": more})
}

func (h *Handler) staffAction(w http.ResponseWriter, r *http.Request, f func(id uuid.UUID) (StaffListing, error)) {
	id, ok := idParam(r, "id")
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	out, err := f(id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) staffGet(w http.ResponseWriter, r *http.Request) {
	h.staffAction(w, r, func(id uuid.UUID) (StaffListing, error) { return h.svc.StaffGet(r.Context(), id) })
}

func (h *Handler) staffRemove(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Reason string `json:"reason"`
		Note   string `json:"note"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.staffAction(w, r, func(id uuid.UUID) (StaffListing, error) {
		return h.svc.Remove(r.Context(), auth.MustPrincipal(r.Context()), id, in.Reason, in.Note)
	})
}

func (h *Handler) staffRestore(w http.ResponseWriter, r *http.Request) {
	h.staffAction(w, r, func(id uuid.UUID) (StaffListing, error) {
		return h.svc.Restore(r.Context(), auth.MustPrincipal(r.Context()), id)
	})
}

func (h *Handler) staffDismiss(w http.ResponseWriter, r *http.Request) {
	h.staffAction(w, r, func(id uuid.UUID) (StaffListing, error) {
		return h.svc.DismissReports(r.Context(), auth.MustPrincipal(r.Context()), id)
	})
}

func (b body) input() Input {
	return Input{Kind: b.Kind, Title: b.Title, Description: b.Description, Category: b.Category, Region: b.Region,
		Place: b.Place, OccurredOn: b.OccurredOn, Color: b.Color, Brand: b.Brand, PrivateDetails: b.PrivateDetails}
}

func idParam(r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	return id, err == nil
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	f := filterFrom(r)
	f.Page, f.Limit = page, limit
	res, err := h.svc.Search(r.Context(), f)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func filterFrom(r *http.Request) Filter {
	q := r.URL.Query()
	return Filter{
		Kind: q.Get("kind"), Category: q.Get("category"), Region: q.Get("region"), Query: q.Get("q"),
		DateFrom: q.Get("date_from"), DateTo: q.Get("date_to"), Color: q.Get("color"), Brand: q.Get("brand"), Sort: q.Get("sort"),
	}
}

func (h *Handler) regionStats(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.RegionCounts(r.Context(), filterFrom(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": res})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r, "id")
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	var viewer *auth.Principal
	if p, ok := auth.PrincipalFrom(r.Context()); ok {
		viewer = &p
	}
	l, err := h.svc.Get(r.Context(), viewer, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

func (h *Handler) mine(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	res, err := h.svc.Mine(r.Context(), auth.MustPrincipal(r.Context()), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var b body
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	l, err := h.svc.Create(r.Context(), auth.MustPrincipal(r.Context()), b.input())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, l)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r, "id")
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	var b body
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	l, err := h.svc.Update(r.Context(), auth.MustPrincipal(r.Context()), id, b.input())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

func (h *Handler) close(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r, "id")
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	var b struct {
		Reason string `json:"reason"`
	}
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	l, err := h.svc.Close(r.Context(), auth.MustPrincipal(r.Context()), id, b.Reason)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

func (h *Handler) reopen(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r, "id")
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	l, err := h.svc.Reopen(r.Context(), auth.MustPrincipal(r.Context()), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r, "id")
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	if err := h.svc.Delete(r.Context(), auth.MustPrincipal(r.Context()), id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) addImage(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r, "id")
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, imageOpts.MaxBytes+1<<20)
	file, err := formFile(r)
	if err != nil {
		httpx.WriteError(w, r, ErrBadImage)
		return
	}
	defer file.Close()
	img, err := h.svc.AddImage(r.Context(), auth.MustPrincipal(r.Context()), id, file)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, img)
}

func formFile(r *http.Request) (multipart.File, error) {
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		return nil, err
	}
	f, _, err := r.FormFile("file")
	return f, err
}

func (h *Handler) deleteImage(w http.ResponseWriter, r *http.Request) {
	id, ok1 := idParam(r, "id")
	imageID, ok2 := idParam(r, "imageID")
	if !ok1 || !ok2 {
		httpx.WriteError(w, r, ErrImageNotFound)
		return
	}
	if err := h.svc.DeleteImage(r.Context(), auth.MustPrincipal(r.Context()), id, imageID); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) image(w http.ResponseWriter, r *http.Request) {
	imageID, ok := idParam(r, "imageID")
	if !ok {
		httpx.WriteError(w, r, ErrImageNotFound)
		return
	}
	q := r.URL.Query()
	obj, err := h.svc.OpenImage(r.Context(), imageID, chi.URLParam(r, "size"), q.Get("exp"), q.Get("sig"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	defer obj.Body.Close()
	etag := `"` + obj.ETag + `"`
	if obj.ETag != "" && r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	hd := w.Header()
	hd.Set("Content-Type", "image/jpeg") // always our own re-encoded JPEG
	hd.Set("Content-Length", strconv.FormatInt(obj.Size, 10))
	hd.Set("Cache-Control", "private, max-age=3600")
	if obj.ETag != "" {
		hd.Set("ETag", etag)
	}
	hd.Set("Cross-Origin-Resource-Policy", "cross-origin")
	_, _ = io.Copy(w, obj.Body)
}
