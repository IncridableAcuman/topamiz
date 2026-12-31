package app

import (
	"strings"
	"testing"
)

func TestRemovalAppealLifecycle(t *testing.T) {
	e := newEnv(t)
	owner := e.registerAndLogin("egasi@topamiz.uz", "Egasi Bek")
	other := e.registerAndLogin("boshqa@topamiz.uz", "Boshqa")
	mod1 := e.registerAndLogin("mod1@topamiz.uz", "Moderator Bir")
	mod2 := e.registerAndLogin("mod2@topamiz.uz", "Moderator Ikki")
	e.setRole("mod1@topamiz.uz", "moderator")
	e.setRole("mod2@topamiz.uz", "moderator")
	id := owner.createListing("lost", "Qora hamyon")["id"].(string)
	reason := map[string]string{"reason": "Bu haqiqiy e'lon, hamyonimni metroda yo'qotdim. Chekni ham ko'rsata olaman.", "evidence": "Xarid cheki raqami 00123"}

	// Nothing to appeal before a removal.
	if r := owner.do("POST", "/api/v1/listings/"+id+"/appeal", reason); r.Status != 409 {
		t.Fatalf("appeal before removal: %d", r.Status)
	}
	mod1.mustStatus(mod1.do("POST", "/api/v1/admin/listings/"+id+"/remove", map[string]string{"reason": "fake"}), 200)

	// Reason is mandatory; only the owner may appeal.
	if r := owner.do("POST", "/api/v1/listings/"+id+"/appeal", map[string]string{"reason": "qisqa"}); r.Status != 422 {
		t.Fatalf("short reason: %d", r.Status)
	}
	if r := other.do("POST", "/api/v1/listings/"+id+"/appeal", reason); r.Status != 404 {
		t.Fatalf("stranger appeal: %d", r.Status)
	}
	a := owner.mustStatus(owner.do("POST", "/api/v1/listings/"+id+"/appeal", reason), 201).Body
	if a["status"] != "open" || a["evidence"] != "Xarid cheki raqami 00123" {
		t.Fatalf("appeal %v", a)
	}
	// One appeal per removal.
	if r := owner.do("POST", "/api/v1/listings/"+id+"/appeal", reason); r.Status != 409 {
		t.Fatalf("duplicate appeal: %d", r.Status)
	}
	if got := owner.mustStatus(owner.do("GET", "/api/v1/listings/"+id+"/appeal", nil), 200).Body["status"]; got != "open" {
		t.Fatalf("my appeal %v", got)
	}

	// Queue: moderators only.
	if r := owner.do("GET", "/api/v1/admin/appeals", nil); r.Status != 403 {
		t.Fatalf("user sees appeals queue: %d", r.Status)
	}
	q := items(mod2.mustStatus(mod2.do("GET", "/api/v1/admin/appeals", nil), 200))
	if len(q) != 1 || q[0]["listing"].(map[string]any)["id"] != id {
		t.Fatalf("queue %v", q)
	}
	aid := a["id"].(string)
	// The moderator who removed it does not judge the appeal.
	if r := mod1.do("POST", "/api/v1/admin/appeals/"+aid+"/resolve", map[string]string{"outcome": "accepted"}); r.Status != 403 {
		t.Fatalf("same moderator: %d", r.Status)
	}
	// A rejection must say why.
	if r := mod2.do("POST", "/api/v1/admin/appeals/"+aid+"/resolve", map[string]string{"outcome": "rejected"}); r.Status != 422 {
		t.Fatalf("rejection without note: %d", r.Status)
	}
	res := mod2.mustStatus(mod2.do("POST", "/api/v1/admin/appeals/"+aid+"/resolve", map[string]string{"outcome": "accepted", "note": "Chek tasdiqlandi"}), 200).Body
	if res["status"] != "accepted" || res["listing"].(map[string]any)["status"] != "active" {
		t.Fatalf("resolve %v", res)
	}
	if r := mod2.do("POST", "/api/v1/admin/appeals/"+aid+"/resolve", map[string]string{"outcome": "rejected", "note": "qayta urinish"}); r.Status != 409 {
		t.Fatalf("resolve twice: %d", r.Status)
	}
	// Public again, owner notified, both steps audited.
	if r := other.do("GET", "/api/v1/listings/"+id, nil); r.Status != 200 {
		t.Fatalf("restored listing: %d", r.Status)
	}
	if n := e.count("SELECT count(*) FROM notifications n JOIN users u ON u.id = n.user_id WHERE u.email = 'egasi@topamiz.uz' AND n.kind = 'listing.appeal_resolved'"); n != 1 {
		t.Fatalf("notifications %d", n)
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action IN ('listing.appealed', 'listing.appeal_resolved') AND target_id = $1", id); n != 2 {
		t.Fatalf("audits %d", n)
	}
}

func TestAutomaticFlagsAndQueuePriority(t *testing.T) {
	e := newEnv(t)
	owner, finder, claimID := approvedClaim(e, "flag")
	mod := e.registerAndLogin("mod@topamiz.uz", "Moderator")
	e.setRole("mod@topamiz.uz", "moderator")
	convID := conversation(owner, claimID)["id"].(string)

	// Ordinary messages pass untouched; links and handles are delivered with a warning.
	plain := owner.mustStatus(send(owner, convID, "Ertaga soat 15:00 da metro yonida uchrashamiz"), 201).Body
	if plain["contact_warning"] != nil {
		t.Fatalf("ordinary message flagged: %v", plain)
	}
	flagged := owner.mustStatus(send(owner, convID, "Telegramdan yozing: t.me/egasi_bek"), 201).Body
	if flagged["contact_warning"] != "telegram" {
		t.Fatalf("link not flagged: %v", flagged)
	}
	seen := messages(finder, convID, "")
	if w := seen[len(seen)-1]["contact_warning"]; w != "telegram" {
		t.Fatalf("recipient sees no warning: %v", w)
	}
	// Card and phone numbers stay refused (D7).
	if r := send(owner, convID, "Raqamim +998 90 123 45 67"); r.Status != 422 {
		t.Fatalf("phone accepted: %d", r.Status)
	}
	q := items(mod.mustStatus(mod.do("GET", "/api/v1/admin/message-reports", nil), 200))
	if len(q) != 1 || q[0]["reason"] != "contact_detected" || q[0]["reporter_id"] != nil {
		t.Fatalf("auto flag queue %v", q)
	}

	// Listings naming prohibited items are flagged for review, never hidden.
	l := owner.createListing("lost", "Ov miltig'i va patron qutisi")
	lid := l["id"].(string)
	if r := finder.do("GET", "/api/v1/listings/"+lid, nil); r.Status != 200 {
		t.Fatalf("flagged listing hidden: %d", r.Status)
	}
	// Priority: a scam report outranks two duplicate reports.
	dup := owner.createListing("lost", "Kalitlar to'plami")["id"].(string)
	scam := owner.createListing("lost", "Kumush uzuk")["id"].(string)
	r1 := e.registerAndLogin("r1@topamiz.uz", "R Bir")
	r2 := e.registerAndLogin("r2@topamiz.uz", "R Ikki")
	r1.mustStatus(r1.do("POST", "/api/v1/listings/"+dup+"/report", map[string]string{"reason": "duplicate"}), 204)
	r2.mustStatus(r2.do("POST", "/api/v1/listings/"+dup+"/report", map[string]string{"reason": "duplicate"}), 204)
	r1.mustStatus(r1.do("POST", "/api/v1/listings/"+scam+"/report", map[string]string{"reason": "scam"}), 204)
	lq := mod.mustStatus(mod.do("GET", "/api/v1/admin/listings/reported", nil), 200)
	list := items(lq)
	if len(list) != 3 || list[0]["listing"].(map[string]any)["id"] != scam || list[1]["listing"].(map[string]any)["id"] != dup {
		t.Fatalf("priority order: %s", lq.Raw)
	}
	auto := list[2]
	if auto["listing"].(map[string]any)["id"] != lid || auto["auto_flagged"] != true {
		t.Fatalf("auto flag: %v", auto)
	}
	if strings.Contains(string(lq.Raw), "private_details\":\"") {
		t.Fatal("queue leaks private details")
	}
}
