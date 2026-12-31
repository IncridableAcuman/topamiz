package app

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// Payme retries callbacks and may deliver them concurrently. However many
// copies arrive at once, a payment is created once and paid once.
func TestPaymeConcurrentDuplicateCallbacks(t *testing.T) {
	e := newEnv(t, withPayme)
	owner, finder, claimID := approvedClaim(e, "cc")
	amount := 50_000 * som
	agree(owner, finder, claimID, amount)
	payID := owner.mustStatus(owner.do("POST", "/api/v1/claims/"+claimID+"/reward/payments", nil), 201).Body["payment"].(map[string]any)["id"].(string)
	acc := map[string]any{"order_id": payID}
	now := time.Now().UnixMilli()

	parallel := func(n int, f func(i int) map[string]any) []map[string]any {
		out := make([]map[string]any, n)
		var wg sync.WaitGroup
		for i := range n {
			wg.Add(1)
			go func() { defer wg.Done(); out[i] = f(i) }()
		}
		wg.Wait()
		return out
	}

	// Eight different Payme transactions for one order at once: exactly one wins.
	creates := parallel(8, func(i int) map[string]any {
		return e.rpc(paymeKey, "CreateTransaction", map[string]any{"id": fmt.Sprintf("race-%d", i), "time": now, "amount": amount, "account": acc})
	})
	winner := ""
	for i, r := range creates {
		if res, ok := r["result"].(map[string]any); ok {
			if winner != "" {
				t.Fatalf("two transactions created: %s and race-%d", winner, i)
			}
			winner = fmt.Sprintf("race-%d", i)
			if num(res["state"]) != 1 {
				t.Fatalf("create %v", res)
			}
		} else if c := rpcCode(r); c != -31099 && c != -31008 {
			t.Fatalf("losing create: %v", r)
		}
	}
	if winner == "" {
		t.Fatal("no transaction created")
	}

	// The same Perform delivered eight times at once: paid once, same answer each time.
	performs := parallel(8, func(int) map[string]any {
		return e.rpc(paymeKey, "PerformTransaction", map[string]any{"id": winner})
	})
	first := result(e, performs[0])
	for _, r := range performs {
		if res := result(e, r); res["perform_time"] != first["perform_time"] || num(res["state"]) != 2 {
			t.Fatalf("performs disagree: %v vs %v", res, first)
		}
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action = 'payment.paid' AND target_id = $1", payID); n != 1 {
		t.Fatalf("payment.paid audited %d times", n)
	}
	if n := e.count("SELECT count(*) FROM payments WHERE id = $1 AND status = 'paid'", payID); n != 1 {
		t.Fatal("payment not paid")
	}

	// A late Perform for a losing transaction, then concurrent refunds.
	if c := rpcCode(e.rpc(paymeKey, "PerformTransaction", map[string]any{"id": "race-x"})); c != -31003 {
		t.Fatalf("unknown transaction perform: %d", c)
	}
	cancels := parallel(6, func(int) map[string]any {
		return e.rpc(paymeKey, "CancelTransaction", map[string]any{"id": winner, "reason": 5})
	})
	c0 := result(e, cancels[0])
	for _, r := range cancels {
		if res := result(e, r); res["cancel_time"] != c0["cancel_time"] || num(res["state"]) != -2 {
			t.Fatalf("cancels disagree: %v vs %v", res, c0)
		}
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action = 'payment.refunded' AND target_id = $1", payID); n != 1 {
		t.Fatalf("payment.refunded audited %d times", n)
	}
	// A Perform arriving after the refund changes nothing.
	if c := rpcCode(e.rpc(paymeKey, "PerformTransaction", map[string]any{"id": winner})); c != -31008 {
		t.Fatalf("perform after refund: %d", c)
	}
	if n := e.count("SELECT count(*) FROM payments WHERE id = $1 AND status = 'refunded'", payID); n != 1 {
		t.Fatal("payment not refunded")
	}
}
