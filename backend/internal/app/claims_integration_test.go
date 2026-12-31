package app

import (
	"context"
	"strings"
	"testing"
)

var finderQuestions = []string{"Telefon g'ilofi qanday rangda?", "Ekran fonida nima bor?"}

const claimProof = "Qora Samsung S23, ko'k silikon g'ilofda, orqasida tirnalgan joyi bor. Chilonzor metroda tushib qolgan."

func (c *client) postFound(title string) string {
	c.e.t.Helper()
	l := c.createListing("found", title)
	id := l["id"].(string)
	c.mustStatus(c.do("PUT", "/api/v1/listings/"+id+"/questions", map[string]any{"questions": finderQuestions}), 200)
	return id
}

func claimBody(lost string) map[string]any {
	b := map[string]any{"answers": []string{"Ko'k silikon", "Mushuk rasmi"}, "proof": claimProof}
	if lost != "" {
		b["lost_listing_id"] = lost
	}
	return b
}

func (c *client) claim(listing, lost string) map[string]any {
	c.e.t.Helper()
	return c.mustStatus(c.do("POST", "/api/v1/listings/"+listing+"/claims", claimBody(lost)), 201).Body
}

func strs(v any) []string {
	raw, _ := v.([]any)
	out := make([]string, len(raw))
	for i, x := range raw {
		out[i], _ = x.(string)
	}
	return out
}

func has(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func (e *env) unread(c *client) float64 {
	e.t.Helper()
	return c.mustStatus(c.do("GET", "/api/v1/me/notifications/unread-count", nil), 200).Body["unread"].(float64)
}

func TestClaimSubmissionRules(t *testing.T) {
	e := newEnv(t)
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali Topuvchi")
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali Egasi")
	other := e.registerAndLogin("other@topamiz.uz", "Boshqa Odam")

	found := vali.postFound("Qora Samsung Galaxy S23 topildi")
	lost := ali.createListing("lost", "Qora Samsung Galaxy S23")["id"].(string)
	e.drainMatching()

	// Questions: owner only, found listings only.
	if q := strs(vali.mustStatus(vali.do("GET", "/api/v1/listings/"+found+"/questions", nil), 200).Body["questions"]); len(q) != 2 {
		t.Fatalf("questions %v", q)
	}
	if r := other.do("GET", "/api/v1/listings/"+found+"/questions", nil); r.Status != 404 {
		t.Fatalf("stranger reads questions: %d", r.Status)
	}
	if r := ali.do("PUT", "/api/v1/listings/"+lost+"/questions", map[string]any{"questions": finderQuestions}); r.Status != 409 {
		t.Fatalf("questions on a lost listing: %d", r.Status)
	}
	if r := vali.do("PUT", "/api/v1/listings/"+found+"/questions", map[string]any{"questions": []string{"a", "b", "c", "d", "e", "f"}}); r.Status != 422 {
		t.Fatalf("bad questions: %d", r.Status)
	}
	// Public listing responses never carry the questions.
	if raw := string(e.client().do("GET", "/api/v1/listings/"+found, nil).Raw); strings.Contains(raw, "Ekran fonida") {
		t.Fatal("questions leaked in the public listing")
	}

	// The finder cannot claim their own find.
	if el := vali.mustStatus(vali.do("GET", "/api/v1/listings/"+found+"/claim-eligibility", nil), 200).Body; el["can_claim"] != false || el["reason"] != "own_listing" {
		t.Fatalf("own eligibility %v", el)
	}
	if r := vali.do("POST", "/api/v1/listings/"+found+"/claims", claimBody("")); r.Status != 403 || r.errCode() != "own_listing" {
		t.Fatalf("own claim: %d %s", r.Status, r.errCode())
	}
	// Unverified accounts cannot claim.
	unv := e.client()
	r := unv.mustStatus(unv.do("POST", "/api/v1/auth/register", map[string]string{"email": "new@topamiz.uz", "password": testPassword, "full_name": "Yangi Odam"}), 201)
	unv.access = r.Body["access_token"].(string)
	if el := unv.mustStatus(unv.do("GET", "/api/v1/listings/"+found+"/claim-eligibility", nil), 200).Body; el["reason"] != "email_not_verified" {
		t.Fatalf("unverified eligibility %v", el)
	}
	if r := unv.do("POST", "/api/v1/listings/"+found+"/claims", claimBody("")); r.Status != 403 {
		t.Fatalf("unverified claim: %d", r.Status)
	}
	// Lost listings are not claimable; anonymous users are rejected.
	if r := other.do("POST", "/api/v1/listings/"+lost+"/claims", claimBody("")); r.Status != 409 || r.errCode() != "not_claimable" {
		t.Fatalf("claim on lost: %d %s", r.Status, r.errCode())
	}
	if r := e.client().do("POST", "/api/v1/listings/"+found+"/claims", claimBody("")); r.Status != 401 {
		t.Fatalf("anonymous claim: %d", r.Status)
	}

	// Eligibility offers the claimant's lost listing with its match score.
	el := ali.mustStatus(ali.do("GET", "/api/v1/listings/"+found+"/claim-eligibility", nil), 200).Body
	opts := el["lost_listings"].([]any)
	if el["can_claim"] != true || len(strs(el["questions"])) != 2 || len(opts) != 1 || opts[0].(map[string]any)["score"] == nil {
		t.Fatalf("eligibility %v", el)
	}

	// Validation.
	for name, body := range map[string]map[string]any{
		"missing answer": {"answers": []string{"Ko'k"}, "proof": claimProof},
		"short proof":    {"answers": []string{"a", "b"}, "proof": "meniki"},
		"foreign lost":   {"answers": []string{"a", "b"}, "proof": claimProof, "lost_listing_id": found},
	} {
		if r := ali.do("POST", "/api/v1/listings/"+found+"/claims", body); r.Status != 422 {
			t.Errorf("%s: %d", name, r.Status)
		}
	}

	c := ali.claim(found, lost)
	if c["status"] != "pending" || c["role"] != "claimant" || c["match_score"] == nil || c["match_id"] == nil {
		t.Fatalf("claim %v", c)
	}
	if len(strs(c["flags"])) != 0 {
		t.Fatalf("claimant sees fraud flags: %v", c["flags"])
	}
	qs := c["questions"].([]any)
	if len(qs) != 2 || qs[1].(map[string]any)["answer"] != "Mushuk rasmi" || c["proof"] != claimProof {
		t.Fatalf("answers %v", qs)
	}
	if r := ali.do("POST", "/api/v1/listings/"+found+"/claims", claimBody(lost)); r.Status != 409 || r.errCode() != "claim_exists" {
		t.Fatalf("duplicate claim: %d %s", r.Status, r.errCode())
	}
	if el := ali.do("GET", "/api/v1/listings/"+found+"/claim-eligibility", nil).Body; el["reason"] != "claim_exists" || el["open_claim_id"] != c["id"] {
		t.Fatalf("eligibility after claim %v", el)
	}

	// Answers and proof are encrypted at rest.
	var proof []byte
	var answers int
	ctx := context.Background()
	if err := e.pool.QueryRow(ctx, "SELECT proof_enc FROM claims WHERE id=$1", c["id"]).Scan(&proof); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(proof), "Samsung") {
		t.Fatal("proof stored in plain text")
	}
	if err := e.pool.QueryRow(ctx, "SELECT count(*) FROM claim_answers WHERE claim_id=$1 AND position(convert_to('Mushuk','UTF8') in answer_enc) > 0", c["id"]).Scan(&answers); err != nil || answers != 0 {
		t.Fatalf("answer stored in plain text (%d, %v)", answers, err)
	}

	// The finder is notified in-app and by email.
	if n := e.unread(vali); n < 1 {
		t.Fatalf("finder unread %v", n)
	}
	if msg, ok := e.mail.Last("vali@topamiz.uz"); !ok || !strings.Contains(msg.Text, "/claims/"+c["id"].(string)) || strings.Contains(msg.Text, "Mushuk") {
		t.Fatalf("finder email %+v", msg)
	}
}

func TestClaimAuthorizationAndPrivacy(t *testing.T) {
	e := newEnv(t)
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali Topuvchi")
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali Egasi")
	other := e.registerAndLogin("other@topamiz.uz", "Boshqa Odam")
	found := vali.postFound("Qora Samsung Galaxy S23 topildi")
	lost := ali.createListing("lost", "Qora Samsung Galaxy S23")["id"].(string)
	e.drainMatching()
	id := ali.claim(found, lost)["id"].(string)

	// Strangers: nothing exists.
	for _, r := range []resp{
		other.do("GET", "/api/v1/claims/"+id, nil),
		other.do("POST", "/api/v1/claims/"+id+"/approve", map[string]any{}),
		other.do("POST", "/api/v1/claims/"+id+"/reject", map[string]any{"reason": "wrong_answers"}),
		other.do("POST", "/api/v1/claims/"+id+"/cancel", nil),
		other.do("POST", "/api/v1/claims/"+id+"/disputes", map[string]any{"reason": "other", "description": strings.Repeat("x", 30)}),
		other.do("GET", "/api/v1/listings/"+found+"/claims", nil),
		ali.do("GET", "/api/v1/listings/"+found+"/claims", nil),
		// Each party can only take their own actions.
		ali.do("POST", "/api/v1/claims/"+id+"/approve", map[string]any{}),
		ali.do("POST", "/api/v1/claims/"+id+"/questions", map[string]any{"questions": []string{"Qaysi rang?"}}),
		vali.do("POST", "/api/v1/claims/"+id+"/cancel", nil),
		vali.do("POST", "/api/v1/claims/"+id+"/answers", map[string]any{"answers": []any{}}),
	} {
		if r.Status != 404 {
			t.Fatalf("got %d, want 404: %s", r.Status, r.Raw)
		}
	}
	if r := e.client().do("GET", "/api/v1/claims/"+id, nil); r.Status != 401 {
		t.Fatalf("anonymous %d", r.Status)
	}
	if r := other.do("GET", "/api/v1/me/claims?role=received", nil); len(items(r)) != 0 {
		t.Fatal("stranger sees received claims")
	}

	// The finder sees the answers, the flags and their own secret — but not
	// the claimant's private details on the lost listing.
	fv := vali.mustStatus(vali.do("GET", "/api/v1/claims/"+id, nil), 200).Body
	if fv["role"] != "finder" || !has(strs(fv["flags"]), "new_account") || fv["proof"] != claimProof {
		t.Fatalf("finder view %v", fv)
	}
	if fv["listing"].(map[string]any)["private_details"] == nil {
		t.Fatal("finder cannot compare with their own secret")
	}
	if ll := fv["lost_listing"].(map[string]any); ll["private_details"] != nil || ll["is_owner"] != false {
		t.Fatal("claimant's private details shown to the finder")
	}
	if fv["claimant"].(map[string]any)["display_name"] != "Ali E." {
		t.Fatalf("claimant profile %v", fv["claimant"])
	}
	can := fv["can"].(map[string]any)
	if can["approve"] != true || can["reject"] != true || can["ask"] != true || can["cancel"] != false {
		t.Fatalf("finder actions %v", can)
	}
	// The claimant never sees the finder's secret.
	cv := ali.do("GET", "/api/v1/claims/"+id, nil)
	if cv.Body["listing"].(map[string]any)["private_details"] != nil {
		t.Fatal("finder's private details shown to the claimant")
	}
	if can := cv.Body["can"].(map[string]any); can["cancel"] != true || can["approve"] != false {
		t.Fatalf("claimant actions %v", can)
	}
	// Lists show the claim on each side.
	if s := items(vali.do("GET", "/api/v1/me/claims?role=received", nil)); len(s) != 1 || s[0]["role"] != "finder" {
		t.Fatalf("received %v", s)
	}
	if s := items(ali.do("GET", "/api/v1/me/claims", nil)); len(s) != 1 || s[0]["role"] != "claimant" || len(strs(s[0]["flags"])) != 0 {
		t.Fatalf("sent %v", s)
	}
	if s := items(vali.do("GET", "/api/v1/listings/"+found+"/claims", nil)); len(s) != 1 {
		t.Fatalf("listing claims %v", s)
	}
}

func TestClaimReviewApprovalAndMultipleClaims(t *testing.T) {
	e := newEnv(t)
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali Topuvchi")
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali Egasi")
	bek := e.registerAndLogin("bek@topamiz.uz", "Bek Boshqa")
	sami := e.registerAndLogin("sami@topamiz.uz", "Sami Uchinchi")
	found := vali.postFound("Qora Samsung Galaxy S23 topildi")
	lost := ali.createListing("lost", "Qora Samsung Galaxy S23")["id"].(string)
	e.drainMatching()
	a := ali.claim(found, lost)["id"].(string)
	b := bek.claim(found, "")["id"].(string)
	if fl := strs(vali.do("GET", "/api/v1/claims/"+b, nil).Body["flags"]); !has(fl, "no_lost_listing") {
		t.Fatalf("flags %v", fl)
	}

	// Follow-up questions: up to 3 rounds; the claimant must answer them all.
	if r := vali.do("POST", "/api/v1/claims/"+a+"/questions", map[string]any{"questions": []string{}}); r.Status != 422 {
		t.Fatalf("empty follow-up %d", r.Status)
	}
	for round := 1; round <= 3; round++ {
		v := vali.mustStatus(vali.do("POST", "/api/v1/claims/"+a+"/questions", map[string]any{"questions": []string{"Telefonda qanday stiker bor?"}}), 200).Body
		if v["status"] != "info_requested" {
			t.Fatalf("round %d: %v", round, v["status"])
		}
		pos := v["questions"].([]any)[1+round].(map[string]any)["position"]
		if r := ali.do("POST", "/api/v1/claims/"+a+"/answers", map[string]any{"answers": []any{}}); r.Status != 422 {
			t.Fatalf("unanswered accepted: %d", r.Status)
		}
		ali.mustStatus(ali.do("POST", "/api/v1/claims/"+a+"/answers", map[string]any{"answers": []any{map[string]any{"position": pos, "answer": "Yulduzcha"}}}), 200)
	}
	if r := vali.do("POST", "/api/v1/claims/"+a+"/questions", map[string]any{"questions": []string{"Yana bir savol?"}}); r.Status != 409 || r.errCode() != "too_many_rounds" {
		t.Fatalf("4th round: %d %s", r.Status, r.errCode())
	}

	// Approving one claim rejects the others and confirms the match.
	v := vali.mustStatus(vali.do("POST", "/api/v1/claims/"+a+"/approve", map[string]any{"note": "Javoblar to'g'ri"}), 200).Body
	if v["status"] != "approved" || v["decision_note"] != "Javoblar to'g'ri" {
		t.Fatalf("approve %v", v)
	}
	bv := bek.mustStatus(bek.do("GET", "/api/v1/claims/"+b, nil), 200).Body
	if bv["status"] != "rejected" || bv["decision_reason"] != "other_approved" {
		t.Fatalf("other claim %v", bv)
	}
	if r := vali.do("POST", "/api/v1/claims/"+a+"/approve", map[string]any{}); r.Status != 409 {
		t.Fatalf("approve twice: %d", r.Status)
	}
	if el := sami.do("GET", "/api/v1/listings/"+found+"/claim-eligibility", nil).Body; el["reason"] != "item_claimed" {
		t.Fatalf("eligibility after approval %v", el)
	}
	m := items(ali.do("GET", "/api/v1/me/matches", nil))
	if len(m) != 1 || m[0]["confirmed"] != true || m[0]["status"] != "confirmed" {
		t.Fatalf("match not confirmed: %v", m)
	}
	if msg, ok := e.mail.Last("ali@topamiz.uz"); !ok || !strings.Contains(msg.Subject, "tasdiqlandi") {
		t.Fatalf("approval email %+v", msg)
	}
	if msg, ok := e.mail.Last("bek@topamiz.uz"); !ok || !strings.Contains(msg.Subject, "rad etildi") {
		t.Fatalf("auto-rejection email %+v", msg)
	}
	// History records each step with roles, never staff identities.
	kinds := []string{}
	for _, ev := range v["events"].([]any) {
		kinds = append(kinds, ev.(map[string]any)["kind"].(string))
	}
	if strings.Join(kinds, ",") != "submitted,info_requested,answered,info_requested,answered,info_requested,answered,approved" {
		t.Fatalf("events %v", kinds)
	}
	var audits int
	e.pool.QueryRow(context.Background(), "SELECT count(*) FROM audit_logs WHERE action IN ('claim.submitted','claim.approved','claim.info_requested','claim.answered')").Scan(&audits)
	if audits != 9 {
		t.Fatalf("audit rows %d", audits)
	}
}

func TestClaimRejectCancelCloseAndExpire(t *testing.T) {
	e := newEnv(t)
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali Topuvchi")
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali Egasi")
	bek := e.registerAndLogin("bek@topamiz.uz", "Bek Boshqa")
	found := vali.postFound("Qora Samsung Galaxy S23 topildi")
	lost := ali.createListing("lost", "Qora Samsung Galaxy S23")["id"].(string)
	e.drainMatching()

	// Reject: validated, final, and the match disappears.
	a := ali.claim(found, lost)["id"].(string)
	if r := vali.do("POST", "/api/v1/claims/"+a+"/reject", map[string]any{"reason": "other_approved"}); r.Status != 422 {
		t.Fatalf("system reason accepted: %d", r.Status)
	}
	vali.mustStatus(vali.do("POST", "/api/v1/claims/"+a+"/reject", map[string]any{"reason": "wrong_answers"}), 200)
	if n := len(items(ali.do("GET", "/api/v1/me/matches", nil))); n != 0 {
		t.Fatalf("rejected pair still suggested: %d", n)
	}
	if r := ali.do("POST", "/api/v1/listings/"+found+"/claims", claimBody(lost)); r.Status != 409 || r.errCode() != "claim_rejected_before" {
		t.Fatalf("retry after rejection: %d %s", r.Status, r.errCode())
	}
	if r := ali.do("POST", "/api/v1/claims/"+a+"/cancel", nil); r.Status != 409 {
		t.Fatalf("cancel decided claim: %d", r.Status)
	}

	// Cancel: two attempts per listing, then no more.
	b := bek.claim(found, "")["id"].(string)
	bek.mustStatus(bek.do("POST", "/api/v1/claims/"+b+"/cancel", nil), 200)
	b2 := bek.claim(found, "")["id"].(string)
	bek.mustStatus(bek.do("POST", "/api/v1/claims/"+b2+"/cancel", nil), 200)
	if r := bek.do("POST", "/api/v1/listings/"+found+"/claims", claimBody("")); r.Status != 409 || r.errCode() != "claim_attempts_exhausted" {
		t.Fatalf("third attempt: %d %s", r.Status, r.errCode())
	}

	// Expiry: nobody answered in time.
	found2 := vali.postFound("Kumush kalitlar topildi")
	c := bek.claim(found2, "")["id"].(string)
	ctx := context.Background()
	if _, err := e.pool.Exec(ctx, "UPDATE claims SET expires_at = now() - interval '1 minute' WHERE id=$1", c); err != nil {
		t.Fatal(err)
	}
	before := e.unread(bek)
	if n, err := e.app.Claims.Expire(ctx); err != nil || n != 1 {
		t.Fatalf("expire = %d, %v", n, err)
	}
	if v := bek.do("GET", "/api/v1/claims/"+c, nil).Body; v["status"] != "expired" || v["expires_at"] != nil {
		t.Fatalf("expired claim %v", v)
	}
	if e.unread(bek) != before+1 {
		t.Fatal("claimant not told about expiry")
	}

	// Closing the listing winds up open claims.
	found3 := vali.postFound("Hamyon topildi")
	d := ali.claim(found3, "")["id"].(string)
	vali.mustStatus(vali.do("POST", "/api/v1/listings/"+found3+"/close", map[string]string{"reason": "not_relevant"}), 200)
	if v := ali.do("GET", "/api/v1/claims/"+d, nil).Body; v["status"] != "rejected" || v["decision_reason"] != "listing_closed" {
		t.Fatalf("claim after close %v", v)
	}
}

func TestRepeatedRejectionsBlockNewClaims(t *testing.T) {
	e := newEnv(t)
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali Topuvchi")
	fraud := e.registerAndLogin("fraud@topamiz.uz", "Shubhali Odam")
	var ids []string
	for i := 0; i < 6; i++ {
		ids = append(ids, vali.postFound("Topilgan buyum "+string(rune('A'+i))))
	}
	// Spread the claims over time so only the rejection rule applies.
	for i := 0; i < 5; i++ {
		c := fraud.claim(ids[i], "")
		if i == 3 && !has(strs(vali.do("GET", "/api/v1/claims/"+c["id"].(string), nil).Body["flags"]), "many_rejections") {
			t.Fatal("4th claim after 3 rejections should be flagged")
		}
		vali.mustStatus(vali.do("POST", "/api/v1/claims/"+c["id"].(string)+"/reject", map[string]any{"reason": "suspicious"}), 200)
		if _, err := e.pool.Exec(context.Background(), "UPDATE claims SET created_at = now() - interval '8 days' WHERE id=$1", c["id"]); err != nil {
			t.Fatal(err)
		}
	}
	if r := fraud.do("POST", "/api/v1/listings/"+ids[5]+"/claims", claimBody("")); r.Status != 403 || r.errCode() != "claims_blocked" {
		t.Fatalf("blocked claimant: %d %s", r.Status, r.errCode())
	}
	if el := fraud.do("GET", "/api/v1/listings/"+ids[5]+"/claim-eligibility", nil).Body; el["reason"] != "claims_blocked" {
		t.Fatalf("eligibility %v", el)
	}
}

func TestClaimRateLimit(t *testing.T) {
	e := newEnv(t)
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali Topuvchi")
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali Egasi")
	var ids []string
	for i := 0; i < 6; i++ {
		ids = append(ids, vali.postFound("Topilgan buyum "+string(rune('A'+i))))
	}
	for i := 0; i < 5; i++ {
		ali.claim(ids[i], "")
	}
	if r := ali.do("POST", "/api/v1/listings/"+ids[5]+"/claims", claimBody("")); r.Status != 429 {
		t.Fatalf("6th claim in a week: %d", r.Status)
	}
}

func TestDisputesAndStaffInvestigation(t *testing.T) {
	e := newEnv(t)
	vali := e.registerAndLogin("vali@topamiz.uz", "Vali Topuvchi")
	ali := e.registerAndLogin("ali@topamiz.uz", "Ali Egasi")
	mod := e.registerAndLogin("mod@topamiz.uz", "Moderator Test")
	found := vali.postFound("Qora Samsung Galaxy S23 topildi")
	lost := ali.createListing("lost", "Qora Samsung Galaxy S23")["id"].(string)
	e.drainMatching()
	id := ali.claim(found, lost)["id"].(string)

	desc := "Javoblarim to'g'ri edi, telefon albatta meniki. Chekim ham bor."
	if r := ali.do("POST", "/api/v1/claims/"+id+"/disputes", map[string]any{"reason": "wrongly_rejected", "description": desc}); r.Status != 409 || r.errCode() != "not_disputable" {
		t.Fatalf("dispute on open claim: %d %s", r.Status, r.errCode())
	}
	vali.mustStatus(vali.do("POST", "/api/v1/claims/"+id+"/reject", map[string]any{"reason": "wrong_answers"}), 200)
	if r := ali.do("POST", "/api/v1/claims/"+id+"/disputes", map[string]any{"reason": "false_claim", "description": desc}); r.Status != 422 {
		t.Fatalf("claimant used a finder reason: %d", r.Status)
	}
	d := ali.mustStatus(ali.do("POST", "/api/v1/claims/"+id+"/disputes", map[string]any{"reason": "wrongly_rejected", "description": desc}), 201).Body
	if d["status"] != "open" || d["description"] != desc {
		t.Fatalf("dispute %v", d)
	}
	if r := vali.do("POST", "/api/v1/claims/"+id+"/disputes", map[string]any{"reason": "fraud", "description": desc}); r.Status != 409 || r.errCode() != "dispute_exists" {
		t.Fatalf("second dispute: %d %s", r.Status, r.errCode())
	}
	// The other party sees that a dispute exists, not its text.
	fd := vali.do("GET", "/api/v1/claims/"+id, nil).Body["disputes"].([]any)[0].(map[string]any)
	if fd["description"] != nil || fd["reason"] != "wrongly_rejected" {
		t.Fatalf("finder's view of the dispute %v", fd)
	}
	if n := len(items(vali.do("GET", "/api/v1/me/disputes", nil))); n != 1 {
		t.Fatalf("finder disputes %d", n)
	}

	// Staff only.
	if r := ali.do("GET", "/api/v1/admin/disputes", nil); r.Status != 403 {
		t.Fatalf("user lists disputes: %d", r.Status)
	}
	e.setRole("mod@topamiz.uz", "moderator")
	mod.login("mod@topamiz.uz", testPassword)
	list := items(mod.mustStatus(mod.do("GET", "/api/v1/admin/disputes?status=active", nil), 200))
	if len(list) != 1 {
		t.Fatalf("staff list %v", list)
	}
	did := d["id"].(string)
	sd := mod.mustStatus(mod.do("GET", "/api/v1/admin/disputes/"+did, nil), 200).Body
	claim := sd["claim"].(map[string]any)
	if claim["role"] != "staff" || claim["proof"] != claimProof || claim["listing"].(map[string]any)["private_details"] == nil {
		t.Fatalf("staff view %v", claim)
	}
	var viewed int
	e.pool.QueryRow(context.Background(), "SELECT count(*) FROM audit_logs WHERE action='claim.viewed_by_staff'").Scan(&viewed)
	if viewed != 1 {
		t.Fatalf("staff access not audited: %d", viewed)
	}
	if v := mod.mustStatus(mod.do("POST", "/api/v1/admin/disputes/"+did+"/investigate", nil), 200).Body; v["dispute"].(map[string]any)["status"] != "investigating" {
		t.Fatalf("investigate %v", v)
	}
	if r := mod.do("POST", "/api/v1/admin/disputes/"+did+"/resolve", map[string]any{"outcome": "overturned", "resolution": "qisqa"}); r.Status != 422 {
		t.Fatalf("short resolution: %d", r.Status)
	}
	res := mod.mustStatus(mod.do("POST", "/api/v1/admin/disputes/"+did+"/resolve", map[string]any{
		"outcome": "overturned", "resolution": "Chek va javoblar egalikni tasdiqlaydi.",
	}), 200).Body
	if res["dispute"].(map[string]any)["outcome"] != "overturned" || res["claim"].(map[string]any)["status"] != "approved" {
		t.Fatalf("resolve %v", res)
	}
	if m := items(ali.do("GET", "/api/v1/me/matches", nil)); len(m) != 1 || m[0]["confirmed"] != true {
		t.Fatalf("match after overturn %v", m)
	}
	if r := mod.do("POST", "/api/v1/admin/disputes/"+did+"/resolve", map[string]any{"outcome": "upheld", "resolution": "Qayta ko'rib chiqildi."}); r.Status != 409 {
		t.Fatalf("resolve twice: %d", r.Status)
	}
	// Both parties see the outcome; staff are never named in the history.
	cv := ali.do("GET", "/api/v1/claims/"+id, nil).Body
	if dd := cv["disputes"].([]any)[0].(map[string]any); dd["status"] != "resolved" || dd["resolution"] == nil {
		t.Fatalf("claimant dispute view %v", dd)
	}
	if strings.Contains(string(ali.do("GET", "/api/v1/claims/"+id, nil).Raw), "Moderator") {
		t.Fatal("staff identity leaked")
	}
	if fl := items(mod.mustStatus(mod.do("GET", "/api/v1/admin/claims/flagged", nil), 200)); len(fl) != 1 {
		t.Fatalf("flagged %d", len(fl))
	}
}
