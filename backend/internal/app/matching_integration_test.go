package app

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"
)

const lostSecret = "IMEI oxiri 4821, ekran fonida mushuk rasmi" // listingBody's private_details

func (c *client) post(body map[string]any) map[string]any {
	c.e.t.Helper()
	return c.mustStatus(c.do("POST", "/api/v1/listings", body), 201).Body
}

func with(b map[string]any, kv ...any) map[string]any {
	for i := 0; i+1 < len(kv); i += 2 {
		b[kv[i].(string)] = kv[i+1]
	}
	return b
}

func items(r resp) []map[string]any {
	raw, _ := r.Body["items"].([]any)
	out := make([]map[string]any, len(raw))
	for i, x := range raw {
		out[i] = x.(map[string]any)
	}
	return out
}

func TestAutomaticMatchingNotifiesBothSidesWithoutLeakingSecrets(t *testing.T) {
	e := newEnv(t)
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali Valiyev")
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali Aliyev")
	other := e.registerAndLogin("other@topamiz.uz", "Boshqa Odam")

	lost := ali.post(listingBody("lost", "Qora Samsung Galaxy S23"))
	// Unrelated found item and the owner's own found item never match.
	vali.post(with(listingBody("found", "Oq mushuk"), "category", "pets", "region", "khorezm", "color", "oq", "brand", nil, "description", ""))
	ali.post(listingBody("found", "Qora Samsung Galaxy S23"))
	found := vali.post(with(listingBody("found", "Чёрный Samsung S23 topildi"), "color", "чёрный", "private_details", "Ekranida chiziq bor"))
	e.drainMatching()

	mine := items(ali.mustStatus(ali.do("GET", "/api/v1/me/matches", nil), 200))
	if len(mine) != 1 {
		t.Fatalf("ali has %d matches, want 1", len(mine))
	}
	m := mine[0]
	if m["side"] != "lost" || m["confirmed"] != false || m["status"] != "suggested" {
		t.Fatalf("match %v", m)
	}
	if m["other"].(map[string]any)["id"] != found["id"] || m["listing"].(map[string]any)["id"] != lost["id"] {
		t.Fatalf("wrong pair: %v", m)
	}
	if score := m["score"].(float64); score < 70 {
		t.Fatalf("score %v, want a strong match", score)
	}
	factors := m["factors"].([]any)
	if len(factors) != 8 {
		t.Fatalf("%d factors", len(factors))
	}
	verdicts := map[string]string{}
	for _, f := range factors {
		ff := f.(map[string]any)
		verdicts[ff["key"].(string)] = ff["verdict"].(string)
	}
	if verdicts["color"] != "match" || verdicts["brand"] != "match" || verdicts["model"] != "match" || verdicts["category"] != "match" {
		t.Fatalf("verdicts %v", verdicts)
	}

	// The finder sees the same suggestion from the other side.
	vm := items(vali.mustStatus(vali.do("GET", "/api/v1/listings/"+found["id"].(string)+"/matches", nil), 200))
	if len(vm) != 1 || vm[0]["side"] != "found" {
		t.Fatalf("vali matches %v", vm)
	}

	// Each side may see its own private details, never the other side's.
	for _, r := range []resp{
		ali.do("GET", "/api/v1/me/matches", nil), ali.do("GET", "/api/v1/matches/"+m["id"].(string), nil),
		ali.do("GET", "/api/v1/listings/"+lost["id"].(string)+"/matches", nil), ali.do("GET", "/api/v1/me/notifications", nil),
	} {
		if strings.Contains(string(r.Raw), "Ekranida chiziq") {
			t.Fatalf("finder's secret leaked to the owner: %s", r.Raw)
		}
	}
	for _, r := range []resp{
		vali.do("GET", "/api/v1/me/matches", nil), vali.do("GET", "/api/v1/matches/"+m["id"].(string), nil),
		vali.do("GET", "/api/v1/listings/"+found["id"].(string)+"/matches", nil), vali.do("GET", "/api/v1/me/notifications", nil),
	} {
		if strings.Contains(string(r.Raw), lostSecret) {
			t.Fatalf("owner's secret leaked to the finder: %s", r.Raw)
		}
	}

	// Strangers cannot see the match at all.
	if r := other.do("GET", "/api/v1/matches/"+m["id"].(string), nil); r.Status != 404 {
		t.Fatalf("stranger got %d", r.Status)
	}
	if r := other.do("GET", "/api/v1/listings/"+lost["id"].(string)+"/matches", nil); r.Status != 404 {
		t.Fatalf("stranger listing matches %d", r.Status)
	}

	// In-app notifications for both owners, plus one email each (strong match).
	for _, c := range []*client{ali, vali} {
		n := c.mustStatus(c.do("GET", "/api/v1/me/notifications/unread-count", nil), 200).Body["unread"].(float64)
		if n != 1 {
			t.Fatalf("unread = %v", n)
		}
	}
	if msg, ok := e.mail.Last("ali@topamiz.uz"); !ok || !strings.Contains(msg.Subject, "o'xshash") || !strings.Contains(msg.Text, "/matches/"+m["id"].(string)) {
		t.Fatalf("ali email %+v", msg)
	}
	if msg, ok := e.mail.Last("vali@topamiz.uz"); !ok || !strings.Contains(msg.Subject, "egasi") {
		t.Fatalf("vali email %+v", msg)
	}

	// Re-running matching does not duplicate matches or notifications.
	ali.mustStatus(ali.do("PATCH", "/api/v1/listings/"+lost["id"].(string), with(listingBody("", "Qora Samsung Galaxy S23"), "kind", nil)), 200)
	e.drainMatching()
	if n := ali.mustStatus(ali.do("GET", "/api/v1/me/notifications/unread-count", nil), 200).Body["unread"].(float64); n != 1 {
		t.Fatalf("unread after rematch = %v", n)
	}
}

func TestMatchFeedbackAndLifecycle(t *testing.T) {
	e := newEnv(t)
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali Valiyev")
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali Aliyev")
	lost := ali.post(listingBody("lost", "Qora Samsung Galaxy S23"))
	found := vali.post(listingBody("found", "Samsung Galaxy S23 qora"))
	e.drainMatching()
	mid := items(ali.do("GET", "/api/v1/me/matches", nil))[0]["id"].(string)

	// Dismiss hides it for Ali only; restore brings it back.
	ali.mustStatus(ali.do("POST", "/api/v1/matches/"+mid+"/dismiss", nil), 200)
	if n := len(items(ali.do("GET", "/api/v1/me/matches", nil))); n != 0 {
		t.Fatalf("visible after dismiss: %d", n)
	}
	if h := items(ali.do("GET", "/api/v1/me/matches?view=hidden", nil)); len(h) != 1 || h[0]["feedback"] != "dismissed" {
		t.Fatalf("hidden %v", h)
	}
	if n := len(items(vali.do("GET", "/api/v1/me/matches", nil))); n != 1 {
		t.Fatalf("vali lost the match: %d", n)
	}
	ali.mustStatus(ali.do("POST", "/api/v1/matches/"+mid+"/restore", nil), 200)

	// Report: validated, recorded with an audit entry, hidden for the reporter.
	if r := ali.do("POST", "/api/v1/matches/"+mid+"/report", map[string]string{"reason": "nope"}); r.Status != 422 {
		t.Fatalf("bad reason %d", r.Status)
	}
	r := ali.mustStatus(ali.do("POST", "/api/v1/matches/"+mid+"/report", map[string]string{"reason": "different_item", "comment": "Meniki emas"}), 200)
	if r.Body["feedback"] != "reported" {
		t.Fatalf("report %v", r.Body)
	}
	var reports, audits int
	ctx := context.Background()
	e.pool.QueryRow(ctx, "SELECT count(*) FROM match_reports WHERE reason='different_item'").Scan(&reports)
	e.pool.QueryRow(ctx, "SELECT count(*) FROM audit_logs WHERE action='match.reported'").Scan(&audits)
	if reports != 1 || audits != 1 {
		t.Fatalf("reports=%d audits=%d", reports, audits)
	}
	// Reported matches survive rematching (people acted on them).
	vali.mustStatus(vali.do("PATCH", "/api/v1/listings/"+found["id"].(string), with(listingBody("", "Oq mushuk"), "kind", nil, "category", "pets", "color", "oq", "brand", nil)), 200)
	e.drainMatching()
	if h := items(ali.do("GET", "/api/v1/me/matches?view=hidden", nil)); len(h) != 1 {
		t.Fatalf("reported match removed: %v", h)
	}
	// …but untouched stale suggestions are removed: Vali saw it and did nothing.
	if n := len(items(vali.do("GET", "/api/v1/me/matches", nil))); n != 0 {
		t.Fatalf("stale suggestion still shown to vali: %d", n)
	}

	// A new pair, then closing the found listing hides the suggestion.
	found2 := vali.post(listingBody("found", "Qora Samsung S23"))
	e.drainMatching()
	if n := len(items(ali.do("GET", "/api/v1/listings/"+lost["id"].(string)+"/matches", nil))); n != 1 {
		t.Fatalf("new pair: %d", n)
	}
	vali.mustStatus(vali.do("POST", "/api/v1/listings/"+found2["id"].(string)+"/close", map[string]string{"reason": "returned"}), 200)
	if n := len(items(ali.do("GET", "/api/v1/listings/"+lost["id"].(string)+"/matches", nil))); n != 0 {
		t.Fatalf("closed listing still suggested: %d", n)
	}
}

func TestSimilarItems(t *testing.T) {
	e := newEnv(t)
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali Valiyev")
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali Aliyev")
	a := ali.post(listingBody("lost", "Qora Samsung Galaxy S23"))
	vali.post(listingBody("lost", "Samsung S23 qora rangli"))
	vali.post(with(listingBody("lost", "Oq mushuk"), "category", "pets", "color", "oq", "brand", nil))
	vali.post(listingBody("found", "Qora Samsung Galaxy S23")) // other kind: not "similar"
	anon := e.client()
	res := items(anon.mustStatus(anon.do("GET", "/api/v1/listings/"+a["id"].(string)+"/similar", nil), 200))
	if len(res) != 1 || res[0]["listing"].(map[string]any)["title"] != "Samsung S23 qora rangli" {
		t.Fatalf("similar %v", res)
	}
	if strings.Contains(string(anon.do("GET", "/api/v1/listings/"+a["id"].(string)+"/similar", nil).Raw), "IMEI") {
		t.Fatal("secret in similar items")
	}
}

func TestAdvancedSearch(t *testing.T) {
	e := newEnv(t)
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali Valiyev")
	day := func(n int) string { return time.Now().AddDate(0, 0, -n).Format(time.DateOnly) }
	ali.post(with(listingBody("found", "Samsung telefon"), "occurred_on", day(1), "color", "qora", "description", ""))
	ali.post(with(listingBody("found", "Телефон Самсунг"), "occurred_on", day(10), "color", "чёрный", "brand", nil, "region", "samarkand", "description", ""))
	ali.post(with(listingBody("found", "Oq iPhone"), "occurred_on", day(20), "color", "oq", "brand", "Apple", "description", ""))
	anon := e.client()
	titles := func(q string) []string {
		r := anon.mustStatus(anon.do("GET", "/api/v1/listings?kind=found&"+q, nil), 200)
		var out []string
		for _, it := range items(r) {
			out = append(out, it["title"].(string))
		}
		return out
	}
	cases := map[string]int{
		"q=" + url.QueryEscape("самсунг"): 2, // Cyrillic query finds Latin text and vice versa
		"q=samsung":                       2,
		"color=black":                     2, // "qora" and "чёрный"
		"color=white":                     1,
		"brand=apple":                     1,
		"date_from=" + day(12):            2,
		"date_from=" + day(15) + "&date_to=" + day(5): 1,
		"q=samsung&color=black&region=samarkand":      1,
	}
	for q, want := range cases {
		if got := titles(q); len(got) != want {
			t.Errorf("%s → %v, want %d", q, got, want)
		}
	}
	if got := titles("sort=oldest"); len(got) != 3 || got[0] != "Samsung telefon" {
		// all created now; oldest = first created
		t.Errorf("oldest %v", got)
	}
	if got := titles("sort=occurred"); got[0] != "Samsung telefon" || got[2] != "Oq iPhone" {
		t.Errorf("occurred %v", got)
	}
	if got := titles("sort=relevance&q=samsung+telefon"); got[0] != "Samsung telefon" {
		t.Errorf("relevance %v", got)
	}
	for _, bad := range []string{"date_from=31-12-2026", "sort=random", "color=plaid"} {
		if r := anon.do("GET", "/api/v1/listings?"+bad, nil); r.Status != 422 {
			t.Errorf("%s → %d", bad, r.Status)
		}
	}
	stats := items(anon.mustStatus(anon.do("GET", "/api/v1/listings/stats/regions?kind=found&q=samsung", nil), 200))
	got := map[string]float64{}
	for _, s := range stats {
		got[s["region"].(map[string]any)["slug"].(string)] = s["count"].(float64)
		if s["lat"].(float64) == 0 {
			t.Errorf("no coordinates: %v", s)
		}
	}
	if got["tashkent-city"] != 1 || got["samarkand"] != 1 || len(got) != 2 {
		t.Fatalf("region stats %v", got)
	}
}

func TestNotificationsReadState(t *testing.T) {
	e := newEnv(t)
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali Valiyev")
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali Aliyev")
	ali.post(listingBody("lost", "Qora Samsung Galaxy S23"))
	vali.post(listingBody("found", "Qora Samsung Galaxy S23"))
	vali.post(with(listingBody("found", "Samsung S23 telefon"), "region", "tashkent"))
	e.drainMatching()
	r := ali.mustStatus(ali.do("GET", "/api/v1/me/notifications", nil), 200)
	ns := items(r)
	if len(ns) != 2 || r.Body["unread"].(float64) != 2 || ns[0]["kind"] != "match.new" {
		t.Fatalf("notifications %v", r.Body)
	}
	data := ns[0]["data"].(map[string]any)
	if data["match_id"] == nil || data["listing_title"] != "Qora Samsung Galaxy S23" {
		t.Fatalf("data %v", data)
	}
	ali.mustStatus(ali.do("POST", "/api/v1/me/notifications/read", map[string]any{"ids": []string{ns[0]["id"].(string)}}), 204)
	if n := ali.do("GET", "/api/v1/me/notifications/unread-count", nil).Body["unread"].(float64); n != 1 {
		t.Fatalf("unread %v", n)
	}
	// Someone else's id does nothing; empty list marks all.
	vali.mustStatus(vali.do("POST", "/api/v1/me/notifications/read", map[string]any{"ids": []string{ns[1]["id"].(string)}}), 204)
	if n := ali.do("GET", "/api/v1/me/notifications/unread-count", nil).Body["unread"].(float64); n != 1 {
		t.Fatalf("other user marked ali's notification: %v", n)
	}
	ali.mustStatus(ali.do("POST", "/api/v1/me/notifications/read", map[string]any{}), 204)
	if n := ali.do("GET", "/api/v1/me/notifications/unread-count", nil).Body["unread"].(float64); n != 0 {
		t.Fatalf("unread %v", n)
	}
	if r := e.client().do("GET", "/api/v1/me/notifications", nil); r.Status != 401 {
		t.Fatalf("anon %d", r.Status)
	}
}
