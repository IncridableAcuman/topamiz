package app

import (
	"testing"
	"time"

	"github.com/topamiz/topamiz/backend/internal/payments/payme"
)

func withLivePayme(d *Deps) {
	withPayme(d)
	d.Payme.Live = true
	d.Payme.CheckoutURL = "https://checkout.paycom.uz"
	d.Payme.Fiscal = &payme.Fiscal{Title: "Topamiz: mukofot", IKPU: "10305008001000000", PackageCode: "1545643", VATPercent: 12}
}

// Live Payme: the receipt line goes out with CheckPerformTransaction, the
// receipt Payme fiscalised comes back through SetFiscalData and its QR link
// is shown to the payer only.
func TestPaymeLiveFiscalReceipt(t *testing.T) {
	e := newEnv(t, withLivePayme)
	owner, finder, claimID := approvedClaim(e, "fiscal")
	amount := 100_000 * som
	agree(owner, finder, claimID, amount)
	if v := reward(owner, claimID); v["payments_sandbox"] != false || v["payments_enabled"] != true {
		t.Fatalf("live flags %v / %v", v["payments_enabled"], v["payments_sandbox"])
	}
	start := owner.mustStatus(owner.do("POST", "/api/v1/claims/"+claimID+"/reward/payments", nil), 201).Body
	payID := start["payment"].(map[string]any)["id"].(string)
	account := map[string]any{"order_id": payID}

	chk := result(e, e.rpc(paymeKey, "CheckPerformTransaction", map[string]any{"amount": amount, "account": account}))
	detail, _ := chk["detail"].(map[string]any)
	items, _ := detail["items"].([]any)
	if chk["allow"] != true || len(items) != 1 || num(detail["receipt_type"]) != 0 {
		t.Fatalf("check %v", chk)
	}
	it := items[0].(map[string]any)
	if num(it["price"])*num(it["count"]) != amount || it["code"] != "10305008001000000" || it["package_code"] != "1545643" || num(it["vat_percent"]) != 12 {
		t.Fatalf("receipt line %v", it)
	}

	fiscal := map[string]any{"receipt_id": 91, "status_code": 0, "terminal_id": "EP000000000025", "fiscal_sign": "123456789012",
		"qr_code_url": "https://ofd.soliq.uz/check?t=EP000000000025&r=91&c=20270101120000&s=123456789012", "date": "20270101120000"}
	set := func(key, id, typ string, data any) map[string]any {
		return e.rpc(key, "SetFiscalData", map[string]any{"id": id, "type": typ, "fiscal_data": data})
	}
	result(e, e.rpc(paymeKey, "CreateTransaction", map[string]any{"id": "tx-fiscal", "time": time.Now().UnixMilli(), "amount": amount, "account": account}))
	// Before the money is taken there is nothing to fiscalise.
	if c := rpcCode(set(paymeKey, "tx-fiscal", "PERFORM", fiscal)); c != -31008 {
		t.Fatalf("receipt before perform: %d", c)
	}
	result(e, e.rpc(paymeKey, "PerformTransaction", map[string]any{"id": "tx-fiscal"}))

	if c := rpcCode(set("", "tx-fiscal", "PERFORM", fiscal)); c != -32504 {
		t.Fatalf("no auth: %d", c)
	}
	if c := rpcCode(set(paymeKey, "tx-nope", "PERFORM", fiscal)); c != -31003 {
		t.Fatalf("unknown transaction: %d", c)
	}
	if c := rpcCode(set(paymeKey, "tx-fiscal", "REFUND", fiscal)); c != -32600 {
		t.Fatalf("bad type: %d", c)
	}
	if c := rpcCode(set(paymeKey, "tx-fiscal", "PERFORM", "not an object")); c != -32600 {
		t.Fatalf("bad fiscal_data: %d", c)
	}
	if c := rpcCode(set(paymeKey, "tx-fiscal", "CANCEL", fiscal)); c != -31008 {
		t.Fatalf("cancel receipt for a kept payment: %d", c)
	}
	// A non-https link is stored but never shown.
	bad := map[string]any{"receipt_id": 91, "qr_code_url": "javascript:alert(1)"}
	if r := result(e, set(paymeKey, "tx-fiscal", "PERFORM", bad)); r["success"] != true {
		t.Fatalf("set %v", r)
	}
	if e.count(`SELECT count(*) FROM payments WHERE id = $1 AND receipt_url IS NULL`, payID) != 1 {
		t.Fatal("unsafe receipt link stored on the payment")
	}
	// Repeats overwrite the one row.
	for range 2 {
		if r := result(e, set(paymeKey, "tx-fiscal", "PERFORM", fiscal)); r["success"] != true {
			t.Fatalf("set %v", r)
		}
	}
	if n := e.count(`SELECT count(*) FROM payme_fiscal_receipts r JOIN payme_transactions t ON t.id = r.payme_tx_id WHERE t.payme_id = 'tx-fiscal'`); n != 1 {
		t.Fatalf("%d receipt rows", n)
	}
	p := reward(owner, claimID)["payment"].(map[string]any)
	if p["receipt_url"] != fiscal["qr_code_url"] {
		t.Fatalf("payer receipt %v", p["receipt_url"])
	}
	if fp := reward(finder, claimID)["payment"].(map[string]any); fp["receipt_url"] != nil {
		t.Fatalf("finder sees the payer's receipt: %v", fp["receipt_url"])
	}

	// A refund gets its own receipt; the sale receipt stays.
	result(e, e.rpc(paymeKey, "CancelTransaction", map[string]any{"id": "tx-fiscal", "reason": 5}))
	if r := result(e, set(paymeKey, "tx-fiscal", "CANCEL", map[string]any{"receipt_id": 92})); r["success"] != true {
		t.Fatalf("cancel receipt %v", r)
	}
	if n := e.count(`SELECT count(*) FROM payme_fiscal_receipts r JOIN payme_transactions t ON t.id = r.payme_tx_id WHERE t.payme_id = 'tx-fiscal'`); n != 2 {
		t.Fatalf("%d receipt rows after refund", n)
	}
}

// Sandbox: the UI is told no real money is taken, and no receipt detail
// is sent unless fiscal fields are configured.
func TestPaymeSandboxFlags(t *testing.T) {
	e := newEnv(t, withPayme)
	owner, finder, claimID := approvedClaim(e, "sbx")
	agree(owner, finder, claimID, 50_000*som)
	if v := reward(owner, claimID); v["payments_sandbox"] != true {
		t.Fatalf("sandbox flag %v", v["payments_sandbox"])
	}
	payID := owner.mustStatus(owner.do("POST", "/api/v1/claims/"+claimID+"/reward/payments", nil), 201).Body["payment"].(map[string]any)["id"].(string)
	chk := result(e, e.rpc(paymeKey, "CheckPerformTransaction", map[string]any{"amount": 50_000 * som, "account": map[string]any{"order_id": payID}}))
	if _, ok := chk["detail"]; ok || chk["allow"] != true {
		t.Fatalf("sandbox check %v", chk)
	}
}
