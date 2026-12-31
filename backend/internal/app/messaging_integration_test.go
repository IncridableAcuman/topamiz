package app

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
)

func conversation(c *client, claimID string) map[string]any {
	c.e.t.Helper()
	return c.mustStatus(c.do("GET", "/api/v1/claims/"+claimID+"/conversation", nil), 200).Body
}

func messages(c *client, convID, query string) []map[string]any {
	c.e.t.Helper()
	return items(c.mustStatus(c.do("GET", "/api/v1/conversations/"+convID+"/messages"+query, nil), 200))
}

func send(c *client, convID, body string) resp {
	c.e.t.Helper()
	return c.do("POST", "/api/v1/conversations/"+convID+"/messages", map[string]any{"body": body})
}

func unreadMessages(c *client) int64 {
	c.e.t.Helper()
	return num(c.mustStatus(c.do("GET", "/api/v1/me/conversations/unread-count", nil), 200).Body["unread"])
}

func handover(c *client, claimID string) map[string]any {
	c.e.t.Helper()
	return c.mustStatus(c.do("GET", "/api/v1/claims/"+claimID+"/handover", nil), 200).Body
}

func TestConversationOpensOnApprovalAndStaysPrivate(t *testing.T) {
	e := newEnv(t)
	finder := e.registerAndLogin("vali@topamiz.uz", "Vali Topuvchi")
	owner := e.registerAndLogin("ali@topamiz.uz", "Ali Egasi")
	stranger := e.registerAndLogin("begona@topamiz.uz", "Begona")
	found := finder.postFound("Samsung S23 topildi")
	claimID := owner.claim(found, "")["id"].(string)

	// No conversation before approval.
	if r := owner.do("GET", "/api/v1/claims/"+claimID+"/conversation", nil); r.Status != 404 {
		t.Fatalf("conversation before approval: %d", r.Status)
	}
	finder.mustStatus(finder.do("POST", "/api/v1/claims/"+claimID+"/approve", map[string]any{}), 200)

	oc := conversation(owner, claimID)
	fc := conversation(finder, claimID)
	if oc["id"] != fc["id"] || oc["role"] != "owner" || fc["role"] != "finder" || oc["status"] != "open" {
		t.Fatalf("conversation views %v / %v", oc, fc)
	}
	if oc["other"].(map[string]any)["display_name"] != "Vali T." || oc["listing"].(map[string]any)["title"] != "Samsung S23 topildi" {
		t.Fatalf("owner's view %v", oc)
	}
	// Contacts never appear: no email, no phone in any conversation response.
	if raw := string(owner.do("GET", "/api/v1/me/conversations", nil).Raw); strings.Contains(raw, "@topamiz.uz") || strings.Contains(raw, "phone\":\"") {
		t.Fatalf("contact leaked: %s", raw)
	}
	convID := oc["id"].(string)
	if list := items(finder.do("GET", "/api/v1/me/conversations", nil)); len(list) != 1 || list[0]["id"] != convID {
		t.Fatalf("finder list %v", list)
	}
	// The opening system message is there.
	if ms := messages(owner, convID, ""); len(ms) != 1 || ms[0]["kind"] != "system" || ms[0]["body"] != "chat.opened" || ms[0]["sender_role"] != nil {
		t.Fatalf("opening message %v", ms)
	}

	// Outsiders cannot see, read or write.
	for _, r := range []resp{
		stranger.do("GET", "/api/v1/conversations/"+convID, nil),
		stranger.do("GET", "/api/v1/conversations/"+convID+"/messages", nil),
		send(stranger, convID, "Salom"),
		stranger.do("POST", "/api/v1/conversations/"+convID+"/read", map[string]any{"message_id": 1}),
		stranger.do("GET", "/api/v1/claims/"+claimID+"/conversation", nil),
		stranger.do("GET", "/api/v1/claims/"+claimID+"/handover", nil),
	} {
		if r.Status != 404 {
			t.Fatalf("stranger got %d: %s", r.Status, r.Raw)
		}
	}
	if n := len(items(stranger.do("GET", "/api/v1/me/conversations", nil))); n != 0 {
		t.Fatalf("stranger sees %d conversations", n)
	}
	if r := e.client().do("GET", "/api/v1/me/conversations", nil); r.Status != 401 {
		t.Fatalf("anonymous: %d", r.Status)
	}
}

func TestMessagingRulesReadsAndReports(t *testing.T) {
	e := newEnv(t)
	owner, finder, claimID := approvedClaim(e, "msg")
	convID := conversation(owner, claimID)["id"].(string)
	baseline := e.unread(finder)

	m := owner.mustStatus(send(owner, convID, "  Assalomu alaykum! Telefonim qora g'ilofda edi.  "), 201).Body
	if m["body"] != "Assalomu alaykum! Telefonim qora g'ilofda edi." || m["mine"] != true || m["sender_role"] != "owner" {
		t.Fatalf("message %v", m)
	}
	// The recipient sees it as not theirs, unread, with one notification.
	fm := messages(finder, convID, "")
	if last := fm[len(fm)-1]; last["mine"] != false || last["sender_role"] != "owner" {
		t.Fatalf("finder sees %v", last)
	}
	if n := unreadMessages(finder); n != 1 {
		t.Fatalf("finder unread %d", n)
	}
	if n := unreadMessages(owner); n != 0 {
		t.Fatalf("owner unread %d (own messages are read)", n)
	}
	owner.mustStatus(send(owner, convID, "Qachon uchrashamiz?"), 201)
	if n := e.unread(finder) - baseline; n != 1 {
		t.Fatalf("message notifications %v, want one per unread streak", n)
	}

	// Card and phone numbers are refused (D7); empty and long bodies too.
	for _, body := range []string{"Kartam 8600 3129 4567 8908 ga tashlang", "Menga +998 90 123 45 67 ga qo'ng'iroq qiling", "   ", strings.Repeat("a", 2001)} {
		if r := send(finder, convID, body); r.Status != 422 {
			t.Fatalf("%q accepted: %d", body, r.Status)
		}
	}
	// An IMEI-like number is fine in chat.
	finder.mustStatus(send(finder, convID, "IMEI oxiri 356938035643809 mi?"), 201)

	// Retrying with the same client_id stores the message once.
	cid := uuid.NewString()
	path := "/api/v1/conversations/" + convID + "/messages"
	a := finder.mustStatus(finder.do("POST", path, map[string]any{"body": "Ertaga soat 10 da", "client_id": cid}), 201).Body
	b := finder.mustStatus(finder.do("POST", path, map[string]any{"body": "Ertaga soat 10 da", "client_id": cid}), 200).Body
	if a["id"] != b["id"] || b["client_id"] != cid {
		t.Fatalf("retry stored twice: %v / %v", a, b)
	}

	// Reading moves the marker; the other side sees how far it got.
	all := messages(owner, convID, "")
	lastID := num(all[len(all)-1]["id"])
	if n := unreadMessages(owner); n != 2 {
		t.Fatalf("owner unread %d", n)
	}
	owner.mustStatus(owner.do("POST", "/api/v1/conversations/"+convID+"/read", map[string]any{"message_id": lastID + 1000}), 204)
	if n := unreadMessages(owner); n != 0 {
		t.Fatalf("owner unread after read %d", n)
	}
	if fc := conversation(finder, claimID); num(fc["other_read_id"]) != lastID {
		t.Fatalf("read marker %v, want %d (never past the last message)", fc["other_read_id"], lastID)
	}

	// Paging: older pages with before=, catch-up with after=.
	if page := messages(owner, convID, "?limit=2"); len(page) != 2 || num(page[1]["id"]) != lastID {
		t.Fatalf("latest page %v", page)
	}
	if older := messages(owner, convID, "?limit=2&before="+jsonNum(all[1]["id"])); len(older) != 1 || older[0]["body"] != "chat.opened" {
		t.Fatalf("older page %v", older)
	}
	if newer := messages(owner, convID, "?after="+jsonNum(all[len(all)-2]["id"])); len(newer) != 1 || num(newer[0]["id"]) != lastID {
		t.Fatalf("newer page %v", newer)
	}

	// Reports: only the other party's text messages, once each.
	ownID := jsonNum(m["id"])
	if r := owner.do("POST", "/api/v1/messages/"+ownID+"/report", map[string]any{"reason": "spam"}); r.Status != 422 {
		t.Fatalf("report own message: %d", r.Status)
	}
	if r := finder.do("POST", "/api/v1/messages/"+ownID+"/report", map[string]any{"reason": "nonsense"}); r.Status != 422 {
		t.Fatalf("bad reason: %d", r.Status)
	}
	finder.mustStatus(finder.do("POST", "/api/v1/messages/"+ownID+"/report", map[string]any{"reason": "off_platform", "note": "Telegramga chaqiryapti"}), 204)
	finder.mustStatus(finder.do("POST", "/api/v1/messages/"+ownID+"/report", map[string]any{"reason": "off_platform"}), 204)
	if n := e.count("SELECT count(*) FROM message_reports"); n != 1 {
		t.Fatalf("reports %d", n)
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action = 'message.reported'"); n != 1 {
		t.Fatalf("report audits %d", n)
	}
	stranger := e.registerAndLogin("begona-msg@topamiz.uz", "Begona")
	if r := stranger.do("POST", "/api/v1/messages/"+ownID+"/report", map[string]any{"reason": "spam"}); r.Status != 404 {
		t.Fatalf("stranger report: %d", r.Status)
	}
}

func TestMessageRateLimit(t *testing.T) {
	e := newEnv(t)
	owner, _, claimID := approvedClaim(e, "rate")
	convID := conversation(owner, claimID)["id"].(string)
	for i := range 20 {
		owner.mustStatus(send(owner, convID, "Xabar "+jsonNum(float64(i))), 201)
	}
	if r := send(owner, convID, "Yana bitta"); r.Status != 429 {
		t.Fatalf("21st message in a minute: %d", r.Status)
	}
}

func TestHandoverWithCode(t *testing.T) {
	e := newEnv(t)
	owner, finder, claimID := approvedClaim(e, "hand")
	path := "/api/v1/claims/" + claimID + "/handover"
	convID := conversation(owner, claimID)["id"].(string)

	h := handover(owner, claimID)
	if h["status"] != "none" || !can(h, "issue_code") || can(h, "confirm") {
		t.Fatalf("owner's first view %v", h)
	}
	if r := finder.do("POST", path+"/verify", map[string]any{"code": "123456"}); r.Status != 409 || r.errCode() != "handover_no_code" {
		t.Fatalf("verify before a code: %d %s", r.Status, r.errCode())
	}
	if r := finder.do("POST", path+"/code", nil); r.Status != 404 {
		t.Fatalf("finder issued a code: %d", r.Status)
	}
	h = owner.mustStatus(owner.do("POST", path+"/code", nil), 200).Body
	code, _ := h["code"].(string)
	if len(code) != 6 || h["status"] != "pending" || h["code_expires_at"] == nil {
		t.Fatalf("issued %v", h)
	}
	// The finder never sees the code, and it is not stored in plain text.
	fh := handover(finder, claimID)
	if _, ok := fh["code"]; ok || fh["code_issued"] != true || !can(fh, "verify") {
		t.Fatalf("finder's view %v", fh)
	}
	if n := e.count("SELECT count(*) FROM handovers WHERE position($1::bytea in code_enc) > 0", []byte(code)); n != 0 {
		t.Fatal("code stored in plain text")
	}
	// Owners cannot confirm before the finder hands over.
	if r := owner.do("POST", path+"/confirm", nil); r.Status != 409 {
		t.Fatalf("early confirm: %d", r.Status)
	}
	if r := finder.do("POST", path+"/verify", map[string]any{"code": "12ab"}); r.Status != 422 {
		t.Fatalf("malformed code: %d", r.Status)
	}

	// Five wrong codes lock it; the owner is told and issues a new one.
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for i := range 5 {
		if r := finder.do("POST", path+"/verify", map[string]any{"code": wrong}); r.Status != 422 || r.errCode() != "handover_wrong_code" {
			t.Fatalf("wrong code %d: %d %s", i, r.Status, r.errCode())
		}
	}
	if r := finder.do("POST", path+"/verify", map[string]any{"code": code}); r.Status != 409 || r.errCode() != "handover_code_locked" {
		t.Fatalf("right code after lock: %d %s", r.Status, r.errCode())
	}
	if h := handover(owner, claimID); h["locked"] != true || h["code"] != nil || !can(h, "issue_code") {
		t.Fatalf("locked view %v", h)
	}
	if n := e.count("SELECT count(*) FROM notifications WHERE kind = 'handover.code_locked'"); n != 1 {
		t.Fatalf("lock notifications %d", n)
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action = 'handover.code_failed'"); n != 5 {
		t.Fatalf("failed attempts audited %d", n)
	}
	code = owner.mustStatus(owner.do("POST", path+"/code", nil), 200).Body["code"].(string)
	if h := handover(finder, claimID); num(h["attempts_left"]) != 5 {
		t.Fatalf("attempts after a new code %v", h)
	}

	// The right code (spaces allowed) hands the item over.
	h = finder.mustStatus(finder.do("POST", path+"/verify", map[string]any{"code": code[:3] + " " + code[3:]}), 200).Body
	if h["status"] != "handed_over" || h["handed_over_at"] == nil {
		t.Fatalf("handed over %v", h)
	}
	if r := owner.do("POST", path+"/code", nil); r.Status != 409 {
		t.Fatalf("new code after handover: %d", r.Status)
	}
	if !can(handover(owner, claimID), "confirm") {
		t.Fatal("owner cannot confirm")
	}
	if r := finder.do("POST", path+"/confirm", nil); r.Status != 404 {
		t.Fatalf("finder confirmed for the owner: %d", r.Status)
	}
	h = owner.mustStatus(owner.do("POST", path+"/confirm", nil), 200).Body
	if h["status"] != "completed" || h["completed_at"] == nil {
		t.Fatalf("completed %v", h)
	}
	if r := owner.do("POST", path+"/confirm", nil); r.Status != 409 {
		t.Fatalf("confirm twice: %d", r.Status)
	}

	// The found listing is closed as returned; the chat records both steps.
	if n := e.count("SELECT count(*) FROM listings WHERE kind = 'found' AND status = 'closed' AND close_reason = 'returned'"); n != 1 {
		t.Fatalf("closed listings %d", n)
	}
	var keys []string
	for _, m := range messages(owner, convID, "") {
		if m["kind"] == "system" {
			keys = append(keys, m["body"].(string))
		}
	}
	if strings.Join(keys, ",") != "chat.opened,handover.handed_over,handover.completed" {
		t.Fatalf("system messages %v", keys)
	}
	for _, action := range []string{"handover.code_issued", "handover.handed_over", "handover.completed"} {
		if e.count("SELECT count(*) FROM audit_logs WHERE action = $1", action) == 0 {
			t.Fatalf("%s not audited", action)
		}
	}
	if e.count("SELECT count(*) FROM notifications WHERE kind IN ('handover.handed_over', 'handover.completed')") != 2 {
		t.Fatal("handover notifications missing")
	}
	if conversation(owner, claimID)["handover_status"] != "completed" {
		t.Fatal("conversation does not show the handover")
	}
}

func TestHandoverWaitsForAgreedReward(t *testing.T) {
	e := newEnv(t, withPayme)
	owner, finder, claimID := approvedClaim(e, "rew")
	path := "/api/v1/claims/" + claimID + "/handover"
	agree(owner, finder, claimID, 50_000*som)
	code := owner.mustStatus(owner.do("POST", path+"/code", nil), 200).Body["code"].(string)

	fh := handover(finder, claimID)
	if fh["blocked"] != "reward_unsettled" || can(fh, "verify") || fh["reward_status"] != "agreed" {
		t.Fatalf("finder view with unpaid reward %v", fh)
	}
	if r := finder.do("POST", path+"/verify", map[string]any{"code": code}); r.Status != 409 || r.errCode() != "handover_reward_unsettled" {
		t.Fatalf("verify with unpaid reward: %d %s", r.Status, r.errCode())
	}
	// Waiving the reward settles it (D3: free return).
	finder.mustStatus(finder.do("POST", "/api/v1/claims/"+claimID+"/reward/waive", map[string]any{}), 200)
	finder.mustStatus(finder.do("POST", path+"/verify", map[string]any{"code": code}), 200)
}

func TestOverturnedApprovalClosesChatAndHandover(t *testing.T) {
	e := newEnv(t)
	owner, finder, claimID := approvedClaim(e, "rev")
	mod := e.registerAndLogin("mod-rev@topamiz.uz", "Moderator")
	e.setRole("mod-rev@topamiz.uz", "moderator")
	mod.login("mod-rev@topamiz.uz", testPassword)
	convID := conversation(owner, claimID)["id"].(string)
	owner.mustStatus(owner.do("POST", "/api/v1/claims/"+claimID+"/handover/code", nil), 200)

	d := finder.mustStatus(finder.do("POST", "/api/v1/claims/"+claimID+"/disputes", map[string]any{
		"reason": "fraud", "description": "Bu odam egasi emas ekan, boshqa odam haqiqiy egasini topdi.",
	}), 201).Body
	mod.mustStatus(mod.do("POST", "/api/v1/admin/disputes/"+d["id"].(string)+"/resolve", map[string]any{
		"outcome": "overturned", "resolution": "Egalik tasdiqlanmadi, ariza bekor qilindi.",
	}), 200)

	if c := conversation(owner, claimID); c["status"] != "closed" || c["handover_status"] != "cancelled" {
		t.Fatalf("after overturn %v", c)
	}
	if r := send(owner, convID, "Salom?"); r.Status != 409 || r.errCode() != "conversation_closed" {
		t.Fatalf("send to closed chat: %d %s", r.Status, r.errCode())
	}
	// History stays readable for both sides.
	if ms := messages(finder, convID, ""); ms[len(ms)-1]["body"] != "chat.closed" {
		t.Fatalf("closing message %v", ms)
	}
	if h := handover(owner, claimID); h["status"] != "cancelled" || can(h, "issue_code") || h["code"] != nil {
		t.Fatalf("handover after overturn %v", h)
	}
	if e.count("SELECT count(*) FROM audit_logs WHERE action = 'handover.cancelled'") != 1 {
		t.Fatal("cancel not audited")
	}
}

func TestRealtimeWebSocket(t *testing.T) {
	e := newEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go e.app.Realtime.Run(ctx, e.pool)
	owner, finder, claimID := approvedClaim(e, "ws")
	convID := conversation(owner, claimID)["id"].(string)
	wsURL := "ws" + strings.TrimPrefix(e.srv.URL, "http") + "/api/v1/realtime?ticket="

	dial := func(c *client, origin string) (*websocket.Conn, *http.Response, error) {
		ticket := c.mustStatus(c.do("POST", "/api/v1/realtime/ticket", nil), 200).Body["ticket"].(string)
		dctx, dcancel := context.WithTimeout(ctx, 5*time.Second)
		defer dcancel()
		return websocket.Dial(dctx, wsURL+ticket, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origin}}})
	}
	// No ticket, a forged ticket and a foreign origin are refused.
	if r := e.client().do("POST", "/api/v1/realtime/ticket", nil); r.Status != 401 {
		t.Fatalf("anonymous ticket: %d", r.Status)
	}
	dctx, dcancel := context.WithTimeout(ctx, 5*time.Second)
	_, res, err := websocket.Dial(dctx, wsURL+"forged.ticket", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {testOrigin}}})
	dcancel()
	if err == nil || res == nil || res.StatusCode != 401 {
		t.Fatalf("forged ticket: %v %v", res, err)
	}
	if _, res, err := dial(finder, "https://evil.example"); err == nil || res == nil || res.StatusCode != 403 {
		t.Fatalf("foreign origin: %v %v", res, err)
	}

	conn, _, err := dial(finder, testOrigin)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	next := func() map[string]any {
		t.Helper()
		rctx, rcancel := context.WithTimeout(ctx, 5*time.Second)
		defer rcancel()
		_, b, err := conn.Read(rctx)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		var ev map[string]any
		_ = json.Unmarshal(b, &ev)
		return ev
	}
	if ev := next(); ev["type"] != "hello" {
		t.Fatalf("first event %v", ev)
	}
	// Wait until the listener is up, then a message reaches the finder
	// (the notification for the first unread message comes in the same tx).
	deadline := time.Now().Add(5 * time.Second)
	for e.count("SELECT count(*) FROM pg_stat_activity WHERE query = 'LISTEN topamiz_events'") == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	m := owner.mustStatus(send(owner, convID, "Bugun kechqurun bo'shmisiz?"), 201).Body
	got := map[string]map[string]any{}
	for len(got) < 2 {
		ev := next()
		got[ev["type"].(string)] = ev
	}
	msg := got["message.new"]["data"].(map[string]any)
	if msg["conversation_id"] != convID || msg["message_id"] != m["id"] || got["notification.new"]["data"].(map[string]any)["kind"] != "message.new" {
		t.Fatalf("events %v", got)
	}
	// Events carry no message text.
	if b, _ := json.Marshal(got); strings.Contains(string(b), "kechqurun") {
		t.Fatalf("event leaked content: %s", b)
	}
	// A rolled-back action publishes nothing: a refused message sends no event.
	send(owner, convID, "+998 90 123 45 67")
	owner.mustStatus(owner.do("POST", "/api/v1/claims/"+claimID+"/handover/code", nil), 200)
	if ev := next(); ev["type"] != "handover.updated" {
		t.Fatalf("expected the handover event next, got %v", ev)
	}

	// Logging out ends the session; a new ticket is refused.
	finder.mustStatus(finder.do("POST", "/api/v1/auth/logout", nil), 204)
	if r := finder.do("POST", "/api/v1/realtime/ticket", nil); r.Status != 401 {
		t.Fatalf("ticket after logout: %d", r.Status)
	}
}

func jsonNum(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
