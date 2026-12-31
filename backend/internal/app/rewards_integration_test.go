package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/topamiz/topamiz/backend/internal/payments/payme"
)

const (
	paymeKey       = "sandbox-test-key"
	som      int64 = 100 // tiyin
)

func withPayme(d *Deps) {
	d.Payme = &payme.Config{MerchantID: "test-merchant", Key: paymeKey, CheckoutURL: "https://checkout.test.paycom.uz", AccountField: "order_id"}
}

// approvedClaim: vali found an item, ali claimed it and vali approved.
func approvedClaim(e *env, tag string) (owner, finder *client, claimID string) {
	e.t.Helper()
	finder = e.registerAndLogin("vali-"+tag+"@topamiz.uz", "Vali Topuvchi")
	owner = e.registerAndLogin("ali-"+tag+"@topamiz.uz", "Ali Egasi")
	found := finder.postFound("Samsung S23 topildi " + tag)
	c := owner.claim(found, "")
	claimID = c["id"].(string)
	finder.mustStatus(finder.do("POST", "/api/v1/claims/"+claimID+"/approve", map[string]any{}), 200)
	return owner, finder, claimID
}

func reward(c *client, claimID string) map[string]any {
	c.e.t.Helper()
	return c.mustStatus(c.do("GET", "/api/v1/claims/"+claimID+"/reward", nil), 200).Body
}

func can(v map[string]any, action string) bool {
	b, _ := v["can"].(map[string]any)[action].(bool)
	return b
}

func num(v any) int64 { f, _ := v.(float64); return int64(f) }

// agree: the owner offers amount and the finder accepts.
func agree(owner, finder *client, claimID string, amount int64) map[string]any {
	owner.e.t.Helper()
	path := "/api/v1/claims/" + claimID + "/reward"
	owner.mustStatus(owner.do("POST", path+"/offers", map[string]any{"amount": amount}), 200)
	return finder.mustStatus(finder.do("POST", path+"/accept", map[string]any{"amount": amount}), 200).Body
}

// rpc calls the Payme endpoint as Payme would (key "" sends no auth).
func (e *env) rpc(key, method string, params map[string]any) map[string]any {
	e.t.Helper()
	b, _ := json.Marshal(map[string]any{"method": method, "params": params, "id": 7})
	req, _ := http.NewRequest("POST", e.srv.URL+"/api/v1/payments/payme", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.SetBasicAuth("Paycom", key)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		e.t.Fatalf("payme endpoint status %d: %s", res.StatusCode, raw)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		e.t.Fatalf("payme endpoint: %s", raw)
	}
	return out
}

func rpcCode(r map[string]any) int64 {
	if e, ok := r["error"].(map[string]any); ok {
		return num(e["code"])
	}
	return 0
}

func result(e *env, r map[string]any) map[string]any {
	e.t.Helper()
	res, ok := r["result"].(map[string]any)
	if !ok {
		e.t.Fatalf("payme error: %v", r)
	}
	return res
}

func (e *env) count(query string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func TestRewardNegotiation(t *testing.T) {
	e := newEnv(t)
	finder := e.registerAndLogin("vali@topamiz.uz", "Vali Topuvchi")
	owner := e.registerAndLogin("ali@topamiz.uz", "Ali Egasi")
	stranger := e.registerAndLogin("begona@topamiz.uz", "Begona")
	found := finder.postFound("Samsung S23 topildi")
	claimID := owner.claim(found, "")["id"].(string)
	path := "/api/v1/claims/" + claimID + "/reward"

	// Only an approved claim can carry a reward; outsiders see nothing.
	if r := owner.do("POST", path+"/offers", map[string]any{"amount": 100_000 * som}); r.Status != 409 || r.errCode() != "claim_not_approved" {
		t.Fatalf("offer before approval: %d %s", r.Status, r.errCode())
	}
	finder.mustStatus(finder.do("POST", "/api/v1/claims/"+claimID+"/approve", map[string]any{}), 200)
	if r := stranger.do("GET", path, nil); r.Status != 404 {
		t.Fatalf("stranger sees the reward: %d", r.Status)
	}
	v := reward(owner, claimID)
	if v["status"] != "none" || v["role"] != "owner" || !can(v, "offer") || can(v, "waive") || v["payments_enabled"] != false {
		t.Fatalf("owner initial view %v", v)
	}
	if v := reward(finder, claimID); !can(v, "waive") || can(v, "offer") {
		t.Fatalf("finder initial view %v", v)
	}

	// The owner opens the negotiation (D2).
	if r := finder.do("POST", path+"/offers", map[string]any{"amount": 200_000 * som}); r.Status != 409 || r.errCode() != "reward_not_your_turn" {
		t.Fatalf("finder first: %d %s", r.Status, r.errCode())
	}
	for name, body := range map[string]map[string]any{
		"too small":   {"amount": 500 * som},
		"too big":     {"amount": 60_000_000 * som},
		"not whole":   {"amount": 100_000*som + 50},
		"card number": {"amount": 100_000 * som, "note": "Kartamga: 8600 1234 5678 9012"},
		"phone":       {"amount": 100_000 * som, "note": "+998 90 123 45 67 ga qo'ng'iroq qiling"},
	} {
		if r := owner.do("POST", path+"/offers", body); r.Status != 422 {
			t.Errorf("%s: %d", name, r.Status)
		}
	}
	if r := owner.do("POST", path+"/offers", map[string]any{"amount": 100_000 * som, "note": "8600123456789012"}); !strings.Contains(r.field("note"), "platforma") {
		t.Fatalf("card refusal message: %s", r.Raw)
	}

	unread := e.unread(finder)
	owner.mustStatus(owner.do("POST", path+"/offers", map[string]any{"amount": 100_000 * som, "note": "Rahmat!"}), 200)
	if e.unread(finder) != unread+1 {
		t.Fatal("finder not notified of the offer")
	}
	v = reward(finder, claimID)
	// The finder sees what they would receive at the current 10% (D5).
	if v["status"] != "negotiating" || num(v["amount"]) != 100_000*som || num(v["commission"]) != 10_000*som || num(v["finder_amount"]) != 90_000*som || num(v["commission_bps"]) != 1000 {
		t.Fatalf("finder view %v", v)
	}
	if !can(v, "accept") || !can(v, "offer") || !can(v, "waive") {
		t.Fatalf("finder actions %v", v["can"])
	}
	if r := owner.do("POST", path+"/accept", map[string]any{"amount": 100_000 * som}); r.errCode() != "reward_not_your_turn" {
		t.Fatalf("owner accepted own offer: %s", r.Raw)
	}

	// Counter-offer; a stale accept is refused.
	finder.mustStatus(finder.do("POST", path+"/offers", map[string]any{"amount": 150_000 * som}), 200)
	if r := owner.do("POST", path+"/accept", map[string]any{"amount": 100_000 * som}); r.Status != 409 || r.errCode() != "reward_changed" {
		t.Fatalf("stale accept: %d %s", r.Status, r.errCode())
	}
	v = owner.mustStatus(owner.do("POST", path+"/accept", map[string]any{"amount": 150_000 * som}), 200).Body
	if v["status"] != "agreed" || num(v["commission"]) != 15_000*som || num(v["finder_amount"]) != 135_000*som || v["agreed_at"] == nil {
		t.Fatalf("agreed %v", v)
	}
	kinds := []string{}
	for _, ev := range v["events"].([]any) {
		kinds = append(kinds, ev.(map[string]any)["kind"].(string))
	}
	if strings.Join(kinds, ",") != "offered,countered,agreed" {
		t.Fatalf("events %v", kinds)
	}

	// A later commission change never alters an agreement.
	e.setRole("begona@topamiz.uz", "admin")
	stranger.login("begona@topamiz.uz", testPassword)
	stranger.mustStatus(stranger.do("PUT", "/api/v1/admin/settings/commission", map[string]any{"bps": 1500}), 200)
	if v := reward(owner, claimID); num(v["commission_bps"]) != 1000 || num(v["commission"]) != 15_000*som {
		t.Fatalf("agreement changed with the rate: %v", v)
	}

	// Without a provider the reward can be agreed but not paid online.
	if v := reward(owner, claimID); can(v, "pay") {
		t.Fatal("pay offered while payments are disabled")
	}
	if r := owner.do("POST", path+"/payments", nil); r.Status != 503 || r.errCode() != "payments_unavailable" {
		t.Fatalf("pay without provider: %d %s", r.Status, r.errCode())
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action IN ('reward.offered','reward.agreed','admin.commission_changed')"); n != 4 {
		t.Fatalf("audit records: %d", n)
	}
}

func TestRewardWaiveAndCancel(t *testing.T) {
	e := newEnv(t)
	owner, finder, claimID := approvedClaim(e, "a")
	path := "/api/v1/claims/" + claimID + "/reward"

	// Free return (D3): the finder waives; nothing can be offered after.
	owner.mustStatus(owner.do("POST", path+"/offers", map[string]any{"amount": 50_000 * som}), 200)
	if r := owner.do("POST", path+"/waive", map[string]any{}); r.Status != 404 {
		t.Fatalf("owner waived: %d", r.Status)
	}
	v := finder.mustStatus(finder.do("POST", path+"/waive", map[string]any{"note": "Bepul qaytaraman"}), 200).Body
	if v["status"] != "free" || can(v, "offer") {
		t.Fatalf("waived %v", v)
	}
	if r := owner.do("POST", path+"/offers", map[string]any{"amount": 50_000 * som}); r.errCode() != "reward_wrong_state" {
		t.Fatalf("offer after free: %s", r.Raw)
	}

	// The owner may withdraw and offer again.
	owner2, finder2, claim2 := approvedClaim(e, "b")
	p2 := "/api/v1/claims/" + claim2 + "/reward"
	agree(owner2, finder2, claim2, 80_000*som)
	if r := finder2.do("POST", p2+"/cancel", nil); r.Status != 404 {
		t.Fatalf("finder cancelled: %d", r.Status)
	}
	if v := owner2.mustStatus(owner2.do("POST", p2+"/cancel", nil), 200).Body; v["status"] != "cancelled" || !can(v, "offer") {
		t.Fatalf("cancelled %v", v)
	}
	if v := owner2.mustStatus(owner2.do("POST", p2+"/offers", map[string]any{"amount": 60_000 * som}), 200).Body; v["status"] != "negotiating" {
		t.Fatalf("re-offer %v", v)
	}
}

func TestPaymePaymentFlow(t *testing.T) {
	e := newEnv(t, withPayme)
	owner, finder, claimID := approvedClaim(e, "p")
	stranger := e.registerAndLogin("begona@topamiz.uz", "Begona")
	path := "/api/v1/claims/" + claimID + "/reward"
	agree(owner, finder, claimID, 100_000*som)

	if r := finder.do("POST", path+"/payments", nil); r.Status != 404 {
		t.Fatalf("finder started a payment: %d", r.Status)
	}
	start := owner.mustStatus(owner.do("POST", path+"/payments", nil), 201).Body
	pay := start["payment"].(map[string]any)
	payID := pay["id"].(string)
	if pay["status"] != "pending" || num(pay["commission"]) != 10_000*som || num(pay["finder_amount"]) != 90_000*som || pay["role"] != "payer" {
		t.Fatalf("payment %v", pay)
	}
	url := start["checkout_url"].(string)
	if !strings.HasPrefix(url, "https://checkout.test.paycom.uz/") {
		t.Fatalf("checkout url %s", url)
	}
	decoded, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(url, "https://checkout.test.paycom.uz/"))
	if want := "m=test-merchant;ac.order_id=" + payID + ";a=10000000;c=http://localhost:5173/payments/" + payID; !strings.HasPrefix(string(decoded), want) {
		t.Fatalf("checkout params %q", decoded)
	}
	// Starting again resumes the same payment.
	if again := owner.mustStatus(owner.do("POST", path+"/payments", nil), 201).Body; again["payment"].(map[string]any)["id"] != payID {
		t.Fatal("second payment created")
	}

	account := map[string]any{"order_id": payID}
	amount := 100_000 * som
	// Authentication.
	if c := rpcCode(e.rpc("", "CheckPerformTransaction", map[string]any{"amount": amount, "account": account})); c != -32504 {
		t.Fatalf("no auth: %d", c)
	}
	if c := rpcCode(e.rpc("wrong", "CheckPerformTransaction", map[string]any{"amount": amount, "account": account})); c != -32504 {
		t.Fatalf("wrong key: %d", c)
	}
	if c := rpcCode(e.rpc(paymeKey, "ChangePassword", map[string]any{})); c != -32601 {
		t.Fatalf("unknown method: %d", c)
	}
	// Checks.
	if c := rpcCode(e.rpc(paymeKey, "CheckPerformTransaction", map[string]any{"amount": amount - som, "account": account})); c != -31001 {
		t.Fatalf("wrong amount: %d", c)
	}
	if c := rpcCode(e.rpc(paymeKey, "CheckPerformTransaction", map[string]any{"amount": amount, "account": map[string]any{"order_id": claimID}})); c != -31050 {
		t.Fatalf("unknown order: %d", c)
	}
	if r := result(e, e.rpc(paymeKey, "CheckPerformTransaction", map[string]any{"amount": amount, "account": account})); r["allow"] != true {
		t.Fatalf("check %v", r)
	}

	// Create is idempotent per Payme id; a second Payme transaction is refused.
	now := time.Now().UnixMilli()
	c1 := result(e, e.rpc(paymeKey, "CreateTransaction", map[string]any{"id": "tx-1", "time": now, "amount": amount, "account": account}))
	if num(c1["state"]) != 1 || c1["transaction"] == "" {
		t.Fatalf("create %v", c1)
	}
	c1b := result(e, e.rpc(paymeKey, "CreateTransaction", map[string]any{"id": "tx-1", "time": now, "amount": amount, "account": account}))
	if c1b["transaction"] != c1["transaction"] || c1b["create_time"] != c1["create_time"] {
		t.Fatalf("repeat create %v vs %v", c1b, c1)
	}
	if c := rpcCode(e.rpc(paymeKey, "CreateTransaction", map[string]any{"id": "tx-2", "time": now, "amount": amount, "account": account})); c != -31099 {
		t.Fatalf("second transaction: %d", c)
	}
	if c := rpcCode(e.rpc(paymeKey, "PerformTransaction", map[string]any{"id": "nope"})); c != -31003 {
		t.Fatalf("unknown transaction: %d", c)
	}
	// Nothing the browser does marks it paid.
	if p := owner.mustStatus(owner.do("GET", "/api/v1/payments/"+payID, nil), 200).Body; p["status"] != "pending" {
		t.Fatalf("paid before perform: %v", p)
	}

	unreadOwner, unreadFinder := e.unread(owner), e.unread(finder)
	p1 := result(e, e.rpc(paymeKey, "PerformTransaction", map[string]any{"id": "tx-1"}))
	if num(p1["state"]) != 2 || num(p1["perform_time"]) == 0 {
		t.Fatalf("perform %v", p1)
	}
	if p1b := result(e, e.rpc(paymeKey, "PerformTransaction", map[string]any{"id": "tx-1"})); p1b["perform_time"] != p1["perform_time"] {
		t.Fatal("repeat perform changed the result")
	}
	got := owner.mustStatus(owner.do("GET", "/api/v1/payments/"+payID, nil), 200).Body
	if got["status"] != "paid" || got["payout_status"] != "pending_payout" || got["paid_at"] == nil {
		t.Fatalf("after perform %v", got)
	}
	if v := reward(finder, claimID); v["status"] != "paid" || can(v, "waive") || can(v, "pay") {
		t.Fatalf("reward after payment %v", v)
	}
	if e.unread(owner) != unreadOwner+1 || e.unread(finder) != unreadFinder+1 {
		t.Fatal("parties not notified of the payment")
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action='payment.paid' AND target_id=$1", payID); n != 1 {
		t.Fatalf("payment.paid audit: %d", n)
	}

	if ck := result(e, e.rpc(paymeKey, "CheckTransaction", map[string]any{"id": "tx-1"})); num(ck["state"]) != 2 || ck["transaction"] != c1["transaction"] {
		t.Fatalf("check transaction %v", ck)
	}
	st := result(e, e.rpc(paymeKey, "GetStatement", map[string]any{"from": now - 60_000, "to": now + 60_000}))["transactions"].([]any)
	if len(st) != 1 || st[0].(map[string]any)["account"].(map[string]any)["order_id"] != payID {
		t.Fatalf("statement %v", st)
	}

	// History: both parties, each in their role; others get 404.
	if h := owner.mustStatus(owner.do("GET", "/api/v1/me/payments", nil), 200).Body["items"].([]any); len(h) != 1 || h[0].(map[string]any)["role"] != "payer" {
		t.Fatalf("owner history %v", h)
	}
	if h := finder.mustStatus(finder.do("GET", "/api/v1/me/payments", nil), 200).Body["items"].([]any); len(h) != 1 || h[0].(map[string]any)["role"] != "payee" {
		t.Fatalf("finder history %v", h)
	}
	if r := stranger.do("GET", "/api/v1/payments/"+payID, nil); r.Status != 404 {
		t.Fatalf("stranger sees the payment: %d", r.Status)
	}

	// A refund made in the Payme cabinet arrives as CancelTransaction.
	cn := result(e, e.rpc(paymeKey, "CancelTransaction", map[string]any{"id": "tx-1", "reason": 5}))
	if num(cn["state"]) != -2 {
		t.Fatalf("refund %v", cn)
	}
	if again := result(e, e.rpc(paymeKey, "CancelTransaction", map[string]any{"id": "tx-1", "reason": 5})); again["cancel_time"] != cn["cancel_time"] {
		t.Fatal("repeat cancel changed the result")
	}
	got = owner.mustStatus(owner.do("GET", "/api/v1/payments/"+payID, nil), 200).Body
	if got["status"] != "refunded" || got["payout_status"] != "cancelled" {
		t.Fatalf("after refund %v", got)
	}
	if v := reward(owner, claimID); v["status"] != "refunded" {
		t.Fatalf("reward after refund %v", v)
	}
}

func TestPaymeTimeoutAndCancellation(t *testing.T) {
	e := newEnv(t, withPayme)
	owner, finder, claimID := approvedClaim(e, "t")
	path := "/api/v1/claims/" + claimID + "/reward"
	amount := 70_000 * som
	agree(owner, finder, claimID, amount)
	payID := owner.mustStatus(owner.do("POST", path+"/payments", nil), 201).Body["payment"].(map[string]any)["id"].(string)
	acc := map[string]any{"order_id": payID}

	// A transaction older than Payme's 12 h limit is cancelled (reason 4).
	result(e, e.rpc(paymeKey, "CreateTransaction", map[string]any{"id": "old", "time": time.Now().UnixMilli(), "amount": amount, "account": acc}))
	if _, err := e.pool.Exec(context.Background(), "UPDATE payme_transactions SET create_time = create_time - $1 WHERE payme_id='old'", (13 * time.Hour).Milliseconds()); err != nil {
		t.Fatal(err)
	}
	if c := rpcCode(e.rpc(paymeKey, "PerformTransaction", map[string]any{"id": "old"})); c != -31008 {
		t.Fatalf("expired perform: %d", c)
	}
	ck := result(e, e.rpc(paymeKey, "CheckTransaction", map[string]any{"id": "old"}))
	if num(ck["state"]) != -1 || num(ck["reason"]) != 4 {
		t.Fatalf("timed out transaction %v", ck)
	}
	if p := owner.mustStatus(owner.do("GET", "/api/v1/payments/"+payID, nil), 200).Body; p["status"] != "cancelled" {
		t.Fatalf("payment after timeout %v", p)
	}
	if c := rpcCode(e.rpc(paymeKey, "CheckPerformTransaction", map[string]any{"amount": amount, "account": acc})); c != -31051 {
		t.Fatalf("cancelled order still payable: %d", c)
	}

	// The owner starts a new payment; the payer cancels it on Payme.
	pay2 := owner.mustStatus(owner.do("POST", path+"/payments", nil), 201).Body["payment"].(map[string]any)["id"].(string)
	if pay2 == payID {
		t.Fatal("cancelled payment reused")
	}
	acc2 := map[string]any{"order_id": pay2}
	result(e, e.rpc(paymeKey, "CreateTransaction", map[string]any{"id": "c-1", "time": time.Now().UnixMilli(), "amount": amount, "account": acc2}))
	if r := result(e, e.rpc(paymeKey, "CancelTransaction", map[string]any{"id": "c-1", "reason": 3})); num(r["state"]) != -1 {
		t.Fatalf("cancel before perform %v", r)
	}
	if c := rpcCode(e.rpc(paymeKey, "PerformTransaction", map[string]any{"id": "c-1"})); c != -31008 {
		t.Fatalf("perform after cancel: %d", c)
	}

	// The owner withdraws while Payme still waits: the money can no longer be taken.
	pay3 := owner.mustStatus(owner.do("POST", path+"/payments", nil), 201).Body["payment"].(map[string]any)["id"].(string)
	result(e, e.rpc(paymeKey, "CreateTransaction", map[string]any{"id": "w-1", "time": time.Now().UnixMilli(), "amount": amount, "account": map[string]any{"order_id": pay3}}))
	owner.mustStatus(owner.do("POST", path+"/cancel", nil), 200)
	if c := rpcCode(e.rpc(paymeKey, "PerformTransaction", map[string]any{"id": "w-1"})); c != -31008 {
		t.Fatalf("perform after withdrawal: %d", c)
	}
	if n := e.count("SELECT count(*) FROM payments WHERE status='paid'"); n != 0 {
		t.Fatalf("paid payments: %d", n)
	}
}

// paidReward runs the whole flow up to a performed Payme transaction.
func paidReward(e *env, tag string) (owner, finder *client, claimID, payID string) {
	e.t.Helper()
	owner, finder, claimID = approvedClaim(e, tag)
	amount := 100_000 * som
	agree(owner, finder, claimID, amount)
	payID = owner.mustStatus(owner.do("POST", "/api/v1/claims/"+claimID+"/reward/payments", nil), 201).Body["payment"].(map[string]any)["id"].(string)
	result(e, e.rpc(paymeKey, "CreateTransaction", map[string]any{"id": "tx-" + tag, "time": time.Now().UnixMilli(), "amount": amount, "account": map[string]any{"order_id": payID}}))
	result(e, e.rpc(paymeKey, "PerformTransaction", map[string]any{"id": "tx-" + tag}))
	return
}

func TestRewardDisputesRefundsAndAdmin(t *testing.T) {
	e := newEnv(t, withPayme)
	staff := e.registerAndLogin("mod@topamiz.uz", "Moderator")
	e.setRole("mod@topamiz.uz", "moderator")
	staff.login("mod@topamiz.uz", testPassword)
	payment := func(c *client, id string) map[string]any {
		return c.mustStatus(c.do("GET", "/api/v1/payments/"+id, nil), 200).Body
	}
	dispute := func(c *client, claimID, reason string) string {
		return c.mustStatus(c.do("POST", "/api/v1/claims/"+claimID+"/disputes", map[string]any{
			"reason": reason, "description": "Ariza beruvchi buyumning haqiqiy egasi emasligi aniqlandi.",
		}), 201).Body["id"].(string)
	}
	resolve := func(id, outcome string) {
		staff.mustStatus(staff.do("POST", "/api/v1/admin/disputes/"+id+"/resolve", map[string]any{"outcome": outcome, "resolution": "Dalillar ko'rib chiqildi va qaror qabul qilindi."}), 200)
	}

	// A dispute holds the finder's share; upholding the decision releases it.
	owner, finder, claimA, payA := paidReward(e, "a")
	dA := dispute(finder, claimA, "fraud")
	if p := payment(owner, payA); p["payout_status"] != "on_hold" {
		t.Fatalf("payout during dispute %v", p)
	}
	resolve(dA, "upheld")
	if p := payment(owner, payA); p["payout_status"] != "pending_payout" || p["status"] != "paid" {
		t.Fatalf("payout after upheld %v", p)
	}

	// Overturning the approval requests a refund; Payme's cancel completes it.
	_, finderB, claimB, payB := paidReward(e, "b")
	resolve(dispute(finderB, claimB, "false_claim"), "overturned")
	if p := payment(finderB, payB); p["status"] != "refund_requested" || p["payout_status"] != "on_hold" {
		t.Fatalf("after overturn %v", p)
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action='payment.refund_requested' AND target_id=$1", payB); n != 1 {
		t.Fatalf("refund request audit: %d", n)
	}
	result(e, e.rpc(paymeKey, "CancelTransaction", map[string]any{"id": "tx-b", "reason": 5}))
	if p := payment(finderB, payB); p["status"] != "refunded" {
		t.Fatalf("after Payme refund %v", p)
	}

	// An unpaid agreement simply falls away when the approval is overturned.
	ownerC, finderC, claimC := approvedClaim(e, "c")
	agree(ownerC, finderC, claimC, 40_000*som)
	resolve(dispute(finderC, claimC, "false_claim"), "overturned")
	if v := reward(ownerC, claimC); v["status"] != "cancelled" || can(v, "offer") {
		t.Fatalf("reward after overturn %v", v)
	}

	// Staff finance views: moderators read and request refunds; only admins set the rate.
	if r := owner.do("GET", "/api/v1/admin/payments", nil); r.Status != 403 {
		t.Fatalf("user lists payments: %d", r.Status)
	}
	list := staff.mustStatus(staff.do("GET", "/api/v1/admin/payments?status=paid", nil), 200).Body["items"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["id"] != payA || list[0].(map[string]any)["role"] != "staff" {
		t.Fatalf("paid payments %v", list)
	}
	if r := staff.do("PUT", "/api/v1/admin/settings/commission", map[string]any{"bps": 1200}); r.Status != 403 {
		t.Fatalf("moderator set commission: %d", r.Status)
	}
	if c := staff.mustStatus(staff.do("GET", "/api/v1/admin/settings/commission", nil), 200).Body; num(c["bps"]) != 1000 {
		t.Fatalf("commission %v", c)
	}
	if r := staff.do("POST", "/api/v1/admin/payments/"+payA+"/refund-request", map[string]any{"reason": "qisqa"}); r.Status != 422 {
		t.Fatalf("short reason: %d", r.Status)
	}
	staff.mustStatus(staff.do("POST", "/api/v1/admin/payments/"+payA+"/refund-request", map[string]any{"reason": "Firibgarlik shikoyati tasdiqlandi"}), 200)
	if r := staff.do("POST", "/api/v1/admin/payments/"+payA+"/refund-request", map[string]any{"reason": "Firibgarlik shikoyati tasdiqlandi"}); r.Status != 409 || r.errCode() != "payment_not_refundable" {
		t.Fatalf("second refund request: %d %s", r.Status, r.errCode())
	}

	admin := e.registerAndLogin("admin@topamiz.uz", "Admin")
	e.setRole("admin@topamiz.uz", "admin")
	admin.login("admin@topamiz.uz", testPassword)
	if r := admin.do("PUT", "/api/v1/admin/settings/commission", map[string]any{"bps": 5000}); r.Status != 422 {
		t.Fatalf("commission above 30%%: %d", r.Status)
	}
	admin.mustStatus(admin.do("PUT", "/api/v1/admin/settings/commission", map[string]any{"bps": 1200}), 200)
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action='admin.commission_changed' AND metadata->>'after' = '1200'"); n != 1 {
		t.Fatalf("commission audit: %d", n)
	}
	// New agreements use the new rate.
	ownerD, finderD, claimD := approvedClaim(e, "d")
	if v := agree(ownerD, finderD, claimD, 100_000*som); num(v["commission"]) != 12_000*som || num(v["finder_amount"]) != 88_000*som {
		t.Fatalf("new rate %v", v)
	}
}

func TestContactDetailsRefused(t *testing.T) {
	e := newEnv(t)
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali")
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali")

	// Public listing text (business rule 1, D7).
	body := listingBody("found", "Telefon topildi")
	body["description"] = "Topdim, +998 90 123 45 67 ga qo'ng'iroq qiling"
	if r := vali.do("POST", "/api/v1/listings", body); r.Status != 422 || r.field("description") == "" {
		t.Fatalf("phone in description: %d %s", r.Status, r.Raw)
	}
	body = listingBody("found", "Karta 8600 1234 5678 9012")
	if r := vali.do("POST", "/api/v1/listings", body); r.Status != 422 || r.field("title") == "" {
		t.Fatalf("card in title: %d", r.Status)
	}
	// Private details may hold an IMEI (15 digits).
	body = listingBody("found", "Telefon topildi")
	body["private_details"] = "IMEI 356938035643809"
	vali.mustStatus(vali.do("POST", "/api/v1/listings", body), 201)

	found := vali.postFound("Samsung topildi")
	cb := claimBody("")
	cb["proof"] = "Mukofotni 8600 1234 5678 9012 kartaga tashlang, telefon meniki."
	if r := ali.do("POST", "/api/v1/listings/"+found+"/claims", cb); r.Status != 422 || r.field("proof") == "" {
		t.Fatalf("card in proof: %d", r.Status)
	}
	// An IMEI is a fair answer to a verification question.
	cb = claimBody("")
	cb["answers"] = []string{"IMEI 356938035643809", "Mushuk"}
	ali.mustStatus(ali.do("POST", "/api/v1/listings/"+found+"/claims", cb), 201)
}
