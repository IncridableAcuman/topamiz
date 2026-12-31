package app

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func photo(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 640, 480))
	for x := 0; x < 640; x++ {
		img.Set(x, x%480, color.NRGBA{B: 200, A: 255})
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func listingBody(kind, title string) map[string]any {
	return map[string]any{
		"kind": kind, "title": title, "description": "Qora g'ilofda, orqasida tirnalgan joyi bor",
		"category": "phones", "region": "tashkent-city", "place": "Chilonzor metro bekati",
		"occurred_on": time.Now().AddDate(0, 0, -2).Format(time.DateOnly), "color": "qora", "brand": "Samsung",
		"private_details": "IMEI oxiri 4821, ekran fonida mushuk rasmi",
	}
}

func (c *client) createListing(kind, title string) map[string]any {
	c.e.t.Helper()
	return c.mustStatus(c.do("POST", "/api/v1/listings", listingBody(kind, title)), 201).Body
}

func TestCatalogReferenceData(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	cats := c.mustStatus(c.do("GET", "/api/v1/categories", nil), 200).Body["items"].([]any)
	regs := c.mustStatus(c.do("GET", "/api/v1/regions", nil), 200).Body["items"].([]any)
	if len(cats) != 13 || len(regs) != 14 {
		t.Fatalf("categories=%d regions=%d", len(cats), len(regs))
	}
	first := cats[0].(map[string]any)
	if first["slug"] != "phones" || first["names"].(map[string]any)["ru"] != "Телефоны" {
		t.Fatalf("unexpected first category %v", first)
	}
}

func TestListingCreateRules(t *testing.T) {
	e := newEnv(t)
	anon := e.client()
	if r := anon.do("POST", "/api/v1/listings", listingBody("lost", "Telefon")); r.Status != 401 {
		t.Fatalf("anonymous create: %d", r.Status)
	}

	// Signed in (registration does that) but email not verified yet.
	u := e.client()
	reg := u.mustStatus(u.do("POST", "/api/v1/auth/register", map[string]string{"email": "nv@topamiz.uz", "password": testPassword, "full_name": "Nodir Valiyev"}), 201)
	u.access = reg.Body["access_token"].(string)
	if r := u.do("POST", "/api/v1/listings", listingBody("lost", "Telefon")); r.Status != 403 || r.errCode() != "email_not_verified" {
		t.Fatalf("unverified create: %d %s", r.Status, r.Raw)
	}

	a := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	bad := listingBody("stolen", "x")
	bad["category"], bad["region"] = "spaceships", "mars"
	bad["occurred_on"] = time.Now().AddDate(0, 0, 5).Format(time.DateOnly)
	r := a.do("POST", "/api/v1/listings", bad)
	if r.Status != 422 {
		t.Fatalf("expected 422, got %d %s", r.Status, r.Raw)
	}
	for _, f := range []string{"kind", "title", "category", "region", "occurred_on"} {
		if r.field(f) == "" {
			t.Errorf("missing field error %q in %s", f, r.Raw)
		}
	}
	// Messages follow Accept-Language.
	ru := a.do("POST", "/api/v1/listings", bad, "Accept-Language", "ru-RU,ru;q=0.9")
	if ru.field("occurred_on") != "Дата не может быть в будущем" || ru.field("title") != "Слишком коротко" {
		t.Fatalf("russian messages: %s", ru.Raw)
	}
	en := a.do("POST", "/api/v1/listings", bad, "Accept-Language", "en-US")
	if en.field("category") != "Invalid value" {
		t.Fatalf("english messages: %s", en.Raw)
	}
}

func TestListingPrivacyAndOwnership(t *testing.T) {
	e := newEnv(t)
	a := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	b := e.registerAndLogin("b@topamiz.uz", "Botir Karimov")
	l := a.createListing("lost", "Qora Samsung Galaxy S23")
	id := l["id"].(string)
	if l["private_details"] != "IMEI oxiri 4821, ekran fonida mushuk rasmi" || l["is_owner"] != true {
		t.Fatalf("owner should see private details: %v", l)
	}

	for name, c := range map[string]*client{"anonymous": e.client(), "other user": b} {
		r := c.mustStatus(c.do("GET", "/api/v1/listings/"+id, nil), 200)
		raw := string(r.Raw)
		if strings.Contains(raw, "private_details") || strings.Contains(raw, "4821") {
			t.Fatalf("%s sees private details: %s", name, raw)
		}
		if strings.Contains(raw, "a@topamiz.uz") || r.Body["is_owner"] != false {
			t.Fatalf("%s sees owner contact/ownership: %s", name, raw)
		}
		if r.Body["owner"].(map[string]any)["display_name"] != "Ali V." {
			t.Fatalf("display name: %s", raw)
		}
	}
	// Category name follows the request language.
	if r := b.do("GET", "/api/v1/listings/"+id, nil, "Accept-Language", "en"); r.Body["category"].(map[string]any)["name"] != "Phones" {
		t.Fatalf("localized category: %s", r.Raw)
	}

	upd := listingBody("lost", "Hacked")
	if r := b.do("PATCH", "/api/v1/listings/"+id, upd); r.Status != 403 || r.errCode() != "not_listing_owner" {
		t.Fatalf("foreign update: %d %s", r.Status, r.Raw)
	}
	if r := b.do("DELETE", "/api/v1/listings/"+id, nil); r.Status != 403 {
		t.Fatalf("foreign delete: %d", r.Status)
	}
	if r := b.do("POST", "/api/v1/listings/"+id+"/close", map[string]string{"reason": "returned"}); r.Status != 403 {
		t.Fatalf("foreign close: %d", r.Status)
	}

	upd["title"] = "Qora Samsung Galaxy S23 Ultra"
	if r := a.mustStatus(a.do("PATCH", "/api/v1/listings/"+id, upd), 200); r.Body["title"] != "Qora Samsung Galaxy S23 Ultra" || r.Body["kind"] != "lost" {
		t.Fatalf("update: %s", r.Raw)
	}
	if r := a.do("POST", "/api/v1/listings/"+id+"/close", map[string]string{"reason": "lost-interest"}); r.Status != 422 {
		t.Fatalf("bad close reason: %d", r.Status)
	}
	closed := a.mustStatus(a.do("POST", "/api/v1/listings/"+id+"/close", map[string]string{"reason": "returned"}), 200)
	if closed.Body["status"] != "closed" || closed.Body["close_reason"] != "returned" {
		t.Fatalf("close: %s", closed.Raw)
	}
	if r := a.do("POST", "/api/v1/listings/"+id+"/close", map[string]string{"reason": "returned"}); r.Status != 409 {
		t.Fatalf("double close: %d", r.Status)
	}
	if r := a.mustStatus(a.do("POST", "/api/v1/listings/"+id+"/reopen", nil), 200); r.Body["status"] != "active" {
		t.Fatalf("reopen: %s", r.Raw)
	}
	a.mustStatus(a.do("DELETE", "/api/v1/listings/"+id, nil), 204)
	if r := e.client().do("GET", "/api/v1/listings/"+id, nil); r.Status != 404 {
		t.Fatalf("deleted listing visible: %d", r.Status)
	}

	var n int
	if err := e.pool.QueryRow(context.Background(), "SELECT count(*) FROM audit_logs WHERE target_id=$1 AND action LIKE 'listing.%'", id).Scan(&n); err != nil || n != 5 {
		t.Fatalf("audit rows=%d err=%v (created, updated, closed, reopened, deleted)", n, err)
	}
}

func TestListingSearchFeed(t *testing.T) {
	e := newEnv(t)
	a := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	a.createListing("lost", "Qora Samsung telefon")
	found := a.createListing("found", "Kalitlar to'plami 100% topildi")
	other := listingBody("found", "Ko'k ryukzak")
	other["category"], other["region"] = "bags", "samarkand"
	a.mustStatus(a.do("POST", "/api/v1/listings", other), 201)
	closed := a.createListing("lost", "Yopilgan e'lon")
	a.mustStatus(a.do("POST", "/api/v1/listings/"+closed["id"].(string)+"/close", map[string]string{"reason": "self_resolved"}), 200)

	c := e.client()
	count := func(q string) int {
		t.Helper()
		return len(c.mustStatus(c.do("GET", "/api/v1/listings"+q, nil), 200).Body["items"].([]any))
	}
	if n := count(""); n != 3 {
		t.Fatalf("feed should hold 3 active listings, got %d", n)
	}
	if n := count("?kind=found"); n != 2 {
		t.Fatalf("kind=found: %d", n)
	}
	if n := count("?kind=found&region=samarkand&category=bags"); n != 1 {
		t.Fatalf("region+category: %d", n)
	}
	if n := count("?q=TELEFON"); n != 1 {
		t.Fatalf("q=TELEFON (case-insensitive): %d", n)
	}
	if n := count("?q=samsung"); n != 3 { // the brand field is searched too: all three active listings use it
		t.Fatalf("q=samsung (brand): %d", n)
	}
	// Punctuation is folded away, so "%" and "_" can never act as ILIKE
	// wildcards: "%" alone is an empty query, "100%" searches for "100".
	if n := count("?q=%25"); n != 3 {
		t.Fatalf("q=%%: %d (punctuation-only query should not filter)", n)
	}
	if n := count("?q=100%25"); n != 1 {
		t.Fatalf("q=100%%: %d", n)
	}

	if n := count("?category=unknown"); n != 0 {
		t.Fatalf("unknown category: %d", n)
	}
	page := c.mustStatus(c.do("GET", "/api/v1/listings?limit=2", nil), 200).Body
	if page["has_more"] != true || len(page["items"].([]any)) != 2 {
		t.Fatalf("pagination: %v", page)
	}
	mine := a.mustStatus(a.do("GET", "/api/v1/me/listings", nil), 200).Body["items"].([]any)
	if len(mine) != 4 { // includes the closed one
		t.Fatalf("my listings: %d", len(mine))
	}
	_ = found
}

func TestListingImages(t *testing.T) {
	e := newEnv(t)
	a := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	b := e.registerAndLogin("b@topamiz.uz", "Botir Karimov")
	id := a.createListing("lost", "Qora Samsung")["id"].(string)

	if r := a.uploadWith("POST", "/api/v1/listings/"+id+"/images", "file", []byte("<svg onload=alert(1)>")); r.Status != 422 {
		t.Fatalf("svg accepted: %d", r.Status)
	}
	if r := b.uploadWith("POST", "/api/v1/listings/"+id+"/images", "file", photo(t)); r.Status != 403 {
		t.Fatalf("foreign upload: %d", r.Status)
	}
	img := a.mustStatus(a.uploadWith("POST", "/api/v1/listings/"+id+"/images", "file", photo(t)), 201).Body
	url, thumb := img["url"].(string), img["thumb_url"].(string)

	get := func(u string) (*http.Response, []byte) {
		t.Helper()
		res, err := http.Get(e.srv.URL + u)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		return res, body
	}
	res, body := get(thumb)
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/jpeg" || len(body) == 0 {
		t.Fatalf("thumb: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	if res, _ := get(strings.Replace(url, "sig=", "sig=00", 1)); res.StatusCode != 404 {
		t.Fatalf("tampered signature accepted: %d", res.StatusCode)
	}
	if res, _ := get(strings.Replace(url, "/full?", "/thumb?", 1)); res.StatusCode != 404 {
		t.Fatalf("signature reused for another size: %d", res.StatusCode)
	}

	for i := 1; i < 6; i++ {
		a.mustStatus(a.uploadWith("POST", "/api/v1/listings/"+id+"/images", "file", photo(t)), 201)
	}
	if r := a.uploadWith("POST", "/api/v1/listings/"+id+"/images", "file", photo(t)); r.Status != 409 || r.errCode() != "too_many_images" {
		t.Fatalf("7th image: %d %s", r.Status, r.Raw)
	}
	a.mustStatus(a.do("DELETE", "/api/v1/listings/"+id+"/images/"+img["id"].(string), nil), 204)
	if res, _ := get(url); res.StatusCode != 404 {
		t.Fatalf("deleted image still served: %d", res.StatusCode)
	}

	// Found documents: photos stay with the finder.
	doc := listingBody("found", "Pasport topildi")
	doc["category"] = "documents"
	docID := a.mustStatus(a.do("POST", "/api/v1/listings", doc), 201).Body["id"].(string)
	a.mustStatus(a.uploadWith("POST", "/api/v1/listings/"+docID+"/images", "file", photo(t)), 201)
	pub := e.client().mustStatus(e.client().do("GET", "/api/v1/listings/"+docID, nil), 200).Body
	if pub["images_hidden"] != true || len(pub["images"].([]any)) != 0 {
		t.Fatalf("sensitive found photos exposed: %v", pub)
	}
	own := a.mustStatus(a.do("GET", "/api/v1/listings/"+docID, nil), 200).Body
	if len(own["images"].([]any)) != 1 {
		t.Fatalf("finder should see own photos: %v", own)
	}

	// Deleting the listing kills its image URLs.
	ownImg := own["images"].([]any)[0].(map[string]any)["thumb_url"].(string)
	a.mustStatus(a.do("DELETE", "/api/v1/listings/"+docID, nil), 204)
	if res, _ := get(ownImg); res.StatusCode != 404 {
		t.Fatalf("image of deleted listing served: %d", res.StatusCode)
	}
}

func TestLocaleDrivesEmails(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	c.mustStatus(c.do("POST", "/api/v1/auth/register", map[string]string{"email": "en@topamiz.uz", "password": testPassword, "full_name": "John Smith"}, "Accept-Language", "en-GB,en;q=0.9"), 201)
	if m, _ := e.mail.Last("en@topamiz.uz"); !strings.Contains(m.Subject, "Confirm your email") || !strings.Contains(m.Text, "Hello, John!") {
		t.Fatalf("english verification email: %q", m.Subject)
	}
	a := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	if r := a.do("PUT", "/api/v1/me/locale", map[string]string{"locale": "de"}); r.Status != 422 {
		t.Fatalf("unknown locale: %d", r.Status)
	}
	if r := a.mustStatus(a.do("PUT", "/api/v1/me/locale", map[string]string{"locale": "ru"}), 200); r.Body["locale"] != "ru" {
		t.Fatalf("locale: %s", r.Raw)
	}
	// Emails use the stored preference, whatever language this request uses.
	e.client().mustStatus(e.client().do("POST", "/api/v1/auth/forgot-password", map[string]string{"email": "a@topamiz.uz"}, "Accept-Language", "uz"), 202)
	if m, _ := e.mail.Last("a@topamiz.uz"); !strings.Contains(m.Subject, "Сброс пароля") {
		t.Fatalf("russian reset email: %q", m.Subject)
	}
}
