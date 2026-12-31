package app

import (
	"context"
	"strings"
	"testing"
)

func TestListingReportsAndModeratorRemoval(t *testing.T) {
	e := newEnv(t)
	owner := e.registerAndLogin("egasi@topamiz.uz", "Egasi Bek")
	rep1 := e.registerAndLogin("r1@topamiz.uz", "Birinchi Shikoyatchi")
	rep2 := e.registerAndLogin("r2@topamiz.uz", "Ikkinchi Shikoyatchi")
	mod := e.registerAndLogin("mod@topamiz.uz", "Moderator Test")
	e.setRole("mod@topamiz.uz", "moderator")

	id := owner.postFound("Qora hamyon topildi")
	claimant := e.registerAndLogin("da@topamiz.uz", "Da'vogar")
	claimID := claimant.claim(id, "")["id"].(string)

	// Reports: validation, own listing refused, duplicates accepted once.
	if r := rep1.do("POST", "/api/v1/listings/"+id+"/report", map[string]any{"reason": "nonsense"}); r.Status != 422 {
		t.Fatalf("bad reason: %d", r.Status)
	}
	if r := owner.do("POST", "/api/v1/listings/"+id+"/report", map[string]any{"reason": "spam"}); r.Status != 422 || r.errCode() != "cannot_report" {
		t.Fatalf("own report: %d %s", r.Status, r.errCode())
	}
	if r := e.client().do("POST", "/api/v1/listings/"+id+"/report", map[string]any{"reason": "spam"}); r.Status != 401 {
		t.Fatalf("anonymous report: %d", r.Status)
	}
	rep1.mustStatus(rep1.do("POST", "/api/v1/listings/"+id+"/report", map[string]any{"reason": "scam", "note": "Pul so'rayapti"}), 204)
	rep1.mustStatus(rep1.do("POST", "/api/v1/listings/"+id+"/report", map[string]any{"reason": "scam"}), 204)
	rep2.mustStatus(rep2.do("POST", "/api/v1/listings/"+id+"/report", map[string]any{"reason": "fake"}), 204)
	if n := e.count("SELECT count(*) FROM listing_reports"); n != 2 {
		t.Fatalf("reports %d", n)
	}

	// Queue is staff only and never shows private details.
	if r := rep1.do("GET", "/api/v1/admin/listings/reported", nil); r.Status != 403 {
		t.Fatalf("user queue: %d", r.Status)
	}
	q := mod.mustStatus(mod.do("GET", "/api/v1/admin/listings/reported", nil), 200)
	list := items(q)
	if len(list) != 1 || list[0]["reports"].(float64) != 2 || len(strs(list[0]["reasons"])) != 2 {
		t.Fatalf("queue %s", q.Raw)
	}
	if strings.Contains(string(q.Raw), "private_details") || strings.Contains(string(q.Raw), "@topamiz.uz") {
		t.Fatalf("queue leaks private data: %s", q.Raw)
	}
	sg := mod.mustStatus(mod.do("GET", "/api/v1/admin/listings/"+id, nil), 200)
	if len(sg.Body["reports"].([]any)) != 2 || strings.Contains(string(sg.Raw), "private_details") {
		t.Fatalf("staff listing %s", sg.Raw)
	}

	// Removal needs a valid reason.
	if r := mod.do("POST", "/api/v1/admin/listings/"+id+"/remove", map[string]any{"reason": ""}); r.Status != 422 {
		t.Fatalf("removal without reason: %d", r.Status)
	}
	if r := rep1.do("POST", "/api/v1/admin/listings/"+id+"/remove", map[string]any{"reason": "scam"}); r.Status != 403 {
		t.Fatalf("user removed: %d", r.Status)
	}
	before := e.unread(owner)
	rm := mod.mustStatus(mod.do("POST", "/api/v1/admin/listings/"+id+"/remove", map[string]any{"reason": "scam", "note": "Firibgarlik belgilari"}), 200).Body
	if lv := rm["listing"].(map[string]any); lv["status"] != "removed" || lv["removed_reason"] != "scam" {
		t.Fatalf("removed %v", lv)
	}
	if r := mod.do("POST", "/api/v1/admin/listings/"+id+"/remove", map[string]any{"reason": "scam"}); r.Status != 409 {
		t.Fatalf("second removal: %d", r.Status)
	}
	// Gone for everyone but the owner, who sees the reason; reports actioned,
	// open claims rejected, owner notified, audited.
	if r := rep1.do("GET", "/api/v1/listings/"+id, nil); r.Status != 404 {
		t.Fatalf("public sees removed: %d", r.Status)
	}
	if ov := owner.mustStatus(owner.do("GET", "/api/v1/listings/"+id, nil), 200).Body; ov["removed_reason"] != "scam" || ov["removed_note"] != "Firibgarlik belgilari" {
		t.Fatalf("owner view %v", ov)
	}
	if n := e.count("SELECT count(*) FROM listing_reports WHERE status = 'actioned'"); n != 2 {
		t.Fatalf("actioned %d", n)
	}
	if st := claimant.do("GET", "/api/v1/claims/"+claimID, nil).Body["status"]; st != "rejected" {
		t.Fatalf("open claim after removal: %v", st)
	}
	if e.unread(owner) != before+1 {
		t.Fatal("owner not notified of removal")
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action = 'listing.removed'"); n != 1 {
		t.Fatalf("removal audits %d", n)
	}
	if r := owner.do("PATCH", "/api/v1/listings/"+id, listingBody("found", "Yangi nom")); r.Status != 409 {
		t.Fatalf("owner edited removed: %d", r.Status)
	}
	if r := rep2.do("POST", "/api/v1/listings/"+id+"/report", map[string]any{"reason": "spam"}); r.Status != 404 {
		t.Fatalf("report on removed: %d", r.Status)
	}
	if n := len(items(mod.do("GET", "/api/v1/admin/listings/reported?status=actioned", nil))); n != 1 {
		t.Fatalf("actioned queue %d", n)
	}

	// Restore brings it back publicly.
	rs := mod.mustStatus(mod.do("POST", "/api/v1/admin/listings/"+id+"/restore", nil), 200).Body["listing"].(map[string]any)
	if rs["status"] != "active" || rs["removed_reason"] != nil {
		t.Fatalf("restored %v", rs)
	}
	rep1.mustStatus(rep1.do("GET", "/api/v1/listings/"+id, nil), 200)
	if r := mod.do("POST", "/api/v1/admin/listings/"+id+"/restore", nil); r.Status != 409 {
		t.Fatalf("restore active: %d", r.Status)
	}

	// Dismissing reports.
	other := owner.createListing("lost", "Kalitlar yo'qoldi")["id"].(string)
	rep2.mustStatus(rep2.do("POST", "/api/v1/listings/"+other+"/report", map[string]any{"reason": "duplicate"}), 204)
	mod.mustStatus(mod.do("POST", "/api/v1/admin/listings/"+other+"/dismiss-reports", nil), 200)
	if n := len(items(mod.do("GET", "/api/v1/admin/listings/reported", nil))); n != 0 {
		t.Fatalf("open queue after dismiss %d", n)
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action IN ('listing.restored', 'listing.reports_dismissed')"); n != 2 {
		t.Fatalf("restore/dismiss audits %d", n)
	}
}

func TestMessageReportReviewAndStaffChatAccess(t *testing.T) {
	e := newEnv(t)
	owner, finder, claimID := approvedClaim(e, "mod")
	mod := e.registerAndLogin("mod@topamiz.uz", "Moderator Test")
	e.setRole("mod@topamiz.uz", "moderator")
	convID := conversation(owner, claimID)["id"].(string)
	for i := range 12 {
		owner.mustStatus(send(owner, convID, "Xabar "+string(rune('A'+i))), 201)
	}
	bad := owner.mustStatus(send(owner, convID, "Telegramda yozing, u yerda gaplashamiz"), 201).Body
	for _, s := range []string{"Bir", "Ikki", "Uch", "To'rt", "Besh", "Olti"} {
		finder.mustStatus(send(finder, convID, s), 201)
	}
	badID := jsonNum(bad["id"])
	finder.mustStatus(finder.do("POST", "/api/v1/messages/"+badID+"/report", map[string]any{"reason": "off_platform"}), 204)

	if r := finder.do("GET", "/api/v1/admin/message-reports", nil); r.Status != 403 {
		t.Fatalf("user report queue: %d", r.Status)
	}
	q := mod.mustStatus(mod.do("GET", "/api/v1/admin/message-reports", nil), 200)
	list := items(q)
	if len(list) != 1 || list[0]["message"].(map[string]any)["body"] != bad["body"] || list[0]["message"].(map[string]any)["sender_role"] != "owner" {
		t.Fatalf("queue %s", q.Raw)
	}
	if strings.Contains(string(q.Raw), "@topamiz.uz") || strings.Contains(string(q.Raw), "Xabar A") {
		t.Fatalf("queue shows more than the reported message: %s", q.Raw)
	}
	rid := list[0]["id"].(string)
	d := mod.mustStatus(mod.do("GET", "/api/v1/admin/message-reports/"+rid, nil), 200).Body
	ctxMsgs := d["context"].([]any)
	// Ten before, the message itself and five after.
	if len(ctxMsgs) != 16 || jsonNum(ctxMsgs[10].(map[string]any)["id"]) != badID || d["claim_id"] != claimID {
		t.Fatalf("context %d messages: %v", len(ctxMsgs), d)
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action = 'conversation.viewed_by_staff' AND metadata->>'scope' = 'report_context'"); n != 1 {
		t.Fatalf("context view audits %d", n)
	}
	if r := mod.do("POST", "/api/v1/admin/message-reports/"+rid+"/review", map[string]any{"outcome": "deleted"}); r.Status != 422 {
		t.Fatalf("bad outcome: %d", r.Status)
	}
	rv := mod.mustStatus(mod.do("POST", "/api/v1/admin/message-reports/"+rid+"/review", map[string]any{"outcome": "actioned", "note": "Ogohlantirildi"}), 200).Body
	if rv["status"] != "actioned" {
		t.Fatalf("reviewed %v", rv)
	}
	if r := mod.do("POST", "/api/v1/admin/message-reports/"+rid+"/review", map[string]any{"outcome": "dismissed"}); r.Status != 409 {
		t.Fatalf("second review: %d", r.Status)
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action = 'message.report_reviewed'"); n != 1 {
		t.Fatalf("review audits %d", n)
	}

	// The whole chat only with a dispute on the claim.
	if r := mod.do("GET", "/api/v1/admin/claims/"+claimID+"/conversation", nil); r.Status != 403 || r.errCode() != "chat_needs_dispute" {
		t.Fatalf("chat without dispute: %d %s", r.Status, r.errCode())
	}
	finder.mustStatus(finder.do("POST", "/api/v1/claims/"+claimID+"/disputes", map[string]any{"reason": "fraud", "description": "Egasi boshqa platformaga chaqiryapti, shubhali."}), 201)
	if r := owner.do("GET", "/api/v1/admin/claims/"+claimID+"/conversation", nil); r.Status != 403 {
		t.Fatalf("user staff chat: %d", r.Status)
	}
	sc := mod.mustStatus(mod.do("GET", "/api/v1/admin/claims/"+claimID+"/conversation", nil), 200)
	if n := len(sc.Body["messages"].([]any)); n < 20 || strings.Contains(string(sc.Raw), "@topamiz.uz") || strings.Contains(string(sc.Raw), "code") {
		t.Fatalf("staff chat %d messages: %s", n, sc.Raw)
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action = 'conversation.viewed_by_staff' AND metadata->>'scope' = 'dispute'"); n != 1 {
		t.Fatalf("dispute view audits %d", n)
	}
}

func TestStalledHandoverReminderAndStaffList(t *testing.T) {
	e := newEnv(t)
	owner, finder, claimID := approvedClaim(e, "stall")
	mod := e.registerAndLogin("mod@topamiz.uz", "Moderator Test")
	e.setRole("mod@topamiz.uz", "moderator")
	code := owner.mustStatus(owner.do("POST", "/api/v1/claims/"+claimID+"/handover/code", nil), 200).Body["code"].(string)
	finder.mustStatus(finder.do("POST", "/api/v1/claims/"+claimID+"/handover/verify", map[string]any{"code": code}), 200)

	ctx := context.Background()
	if n, err := e.app.Messaging.RemindStalled(ctx); err != nil || n != 0 {
		t.Fatalf("fresh handover reminded: %d %v", n, err)
	}
	if _, err := e.pool.Exec(ctx, "UPDATE handovers SET handed_over_at = now() - interval '50 hours'"); err != nil {
		t.Fatal(err)
	}
	before := e.unread(owner)
	if n, err := e.app.Messaging.RemindStalled(ctx); err != nil || n != 1 {
		t.Fatalf("reminders %d %v", n, err)
	}
	if n, _ := e.app.Messaging.RemindStalled(ctx); n != 0 {
		t.Fatal("reminded twice")
	}
	if e.unread(owner) != before+1 {
		t.Fatal("owner not reminded")
	}
	st := items(mod.mustStatus(mod.do("GET", "/api/v1/admin/handovers/stalled", nil), 200))
	if len(st) != 1 || st[0]["claim_id"] != claimID || st[0]["reminded_at"] == nil {
		t.Fatalf("stalled %v", st)
	}
	owner.mustStatus(owner.do("POST", "/api/v1/claims/"+claimID+"/handover/confirm", nil), 200)
	if n := len(items(mod.do("GET", "/api/v1/admin/handovers/stalled", nil))); n != 0 {
		t.Fatalf("completed still stalled: %d", n)
	}
}

func TestAdminDashboardAuditLogAndMatchingQuality(t *testing.T) {
	e := newEnv(t)
	user := e.registerAndLogin("user@topamiz.uz", "Oddiy Foydalanuvchi")
	mod := e.registerAndLogin("mod@topamiz.uz", "Moderator Bek")
	admin := e.registerAndLogin("admin@topamiz.uz", "Admin Aka")
	e.setRole("mod@topamiz.uz", "moderator")
	e.setRole("admin@topamiz.uz", "admin")
	user.post(listingBody("lost", "Qora Samsung Galaxy S23"))
	mod.post(listingBody("found", "Qora Samsung Galaxy S23 topildi"))
	e.drainMatching()

	if r := user.do("GET", "/api/v1/admin/dashboard", nil); r.Status != 403 {
		t.Fatalf("user dashboard: %d", r.Status)
	}
	d := mod.mustStatus(mod.do("GET", "/api/v1/admin/dashboard", nil), 200).Body
	if u := d["users"].(map[string]any); u["total"].(float64) != 3 || u["staff"].(float64) != 2 {
		t.Fatalf("users %v", u)
	}
	if l := d["listings"].(map[string]any); l["active_lost"].(float64) != 1 || l["active_found"].(float64) != 1 {
		t.Fatalf("listings %v", l)
	}
	for _, k := range []string{"claims", "payments", "messaging"} {
		if _, ok := d[k].(map[string]any); !ok {
			t.Fatalf("dashboard without %s: %v", k, d)
		}
	}

	qq := mod.mustStatus(mod.do("GET", "/api/v1/admin/matching/quality", nil), 200).Body
	if bs := qq["buckets"].([]any); len(bs) == 0 || qq["weights"] == nil {
		t.Fatalf("quality %v", qq)
	}

	// Audit log: admins only; prefix filter; wildcards escaped; keyset paging.
	if r := mod.do("GET", "/api/v1/admin/audit-logs", nil); r.Status != 403 {
		t.Fatalf("moderator audit log: %d", r.Status)
	}
	all := admin.mustStatus(admin.do("GET", "/api/v1/admin/audit-logs?limit=2", nil), 200)
	if l := items(all); len(l) != 2 || all.Body["has_more"] != true {
		t.Fatalf("page %s", all.Raw)
	}
	last := jsonNum(items(all)[1]["id"])
	next := items(admin.mustStatus(admin.do("GET", "/api/v1/admin/audit-logs?limit=2&before="+last, nil), 200))
	if len(next) == 0 || jsonNum(next[0]["id"]) >= last {
		t.Fatalf("next page %v", next)
	}
	for _, it := range items(admin.do("GET", "/api/v1/admin/audit-logs?action=listing.", nil)) {
		if !strings.HasPrefix(it["action"].(string), "listing.") {
			t.Fatalf("filter returned %v", it["action"])
		}
	}
	if n := len(items(admin.do("GET", "/api/v1/admin/audit-logs?action=%25", nil))); n != 0 {
		t.Fatalf("LIKE wildcard not escaped: %d", n)
	}
	if r := admin.do("GET", "/api/v1/admin/audit-logs?actor_id=xyz", nil); r.Status != 422 {
		t.Fatalf("bad actor: %d", r.Status)
	}
	if r := admin.do("GET", "/api/v1/admin/audit-logs", nil); strings.Contains(string(r.Raw), "password") || strings.Contains(string(r.Raw), "token\":\"") {
		t.Fatalf("audit log leaks secrets: %s", r.Raw)
	}
}
