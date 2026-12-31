package app

import (
	"context"
	"strings"
	"testing"
)

func TestAccountDeletionAnonymizesAndKeepsOthersRecords(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	finder := e.registerAndLogin("topuvchi@topamiz.uz", "Topuvchi Aka")
	owner := e.registerAndLogin("egasi@topamiz.uz", "Egasi Bek")
	found := finder.postFound("Qora Samsung")
	lost := owner.mustStatus(owner.do("POST", "/api/v1/listings", with(listingBody("lost", "Qora Samsung"), "private_details", "IMEI 356938")), 201).Body["id"].(string)
	c := owner.claim(found, lost)["id"].(string)

	// Wrong password: refused, nothing changes.
	if r := owner.do("POST", "/api/v1/auth/delete-account", map[string]string{"password": "noto'g'ri-parol"}); r.Status != 422 {
		t.Fatalf("wrong password: %d %s", r.Status, r.Raw)
	}
	// A pending claim: the finder is waiting on this person.
	if r := owner.do("POST", "/api/v1/auth/delete-account", map[string]string{"password": testPassword}); r.Status != 409 || r.errCode() != "account_busy" {
		t.Fatalf("open claim: %d %s", r.Status, r.Raw)
	}
	finder.mustStatus(finder.do("POST", "/api/v1/claims/"+c+"/reject", map[string]any{"reason": "wrong_answers"}), 200)

	var ownerID string
	if err := e.pool.QueryRow(ctx, "SELECT id FROM users WHERE email = 'egasi@topamiz.uz'").Scan(&ownerID); err != nil {
		t.Fatal(err)
	}
	owner.mustStatus(owner.do("POST", "/api/v1/auth/delete-account", map[string]string{"password": testPassword}), 204)

	// The session is gone and the old credentials no longer work.
	if r := owner.do("GET", "/api/v1/me", nil); r.Status != 401 {
		t.Fatalf("session after deletion: %d", r.Status)
	}
	if r := owner.do("POST", "/api/v1/auth/login", map[string]string{"email": "egasi@topamiz.uz", "password": testPassword}); r.Status != 401 {
		t.Fatalf("login after deletion: %d", r.Status)
	}
	// Personal data is gone from the row; the row itself stays.
	var email, name, status string
	var phone, avatar *string
	if err := e.pool.QueryRow(ctx, "SELECT email, full_name, phone, avatar_key, status FROM users WHERE id = $1", ownerID).Scan(&email, &name, &phone, &avatar, &status); err != nil {
		t.Fatal(err)
	}
	if status != "deleted" || strings.Contains(email, "egasi") || strings.Contains(name, "Egasi") || phone != nil || avatar != nil {
		t.Fatalf("not anonymized: %s %s %v %v %s", email, name, phone, avatar, status)
	}
	// Listings are gone and their private details erased.
	var priv string
	var enc []byte
	if err := e.pool.QueryRow(ctx, "SELECT private_details, private_details_enc FROM listings WHERE id = $1 AND deleted_at IS NOT NULL", lost).Scan(&priv, &enc); err != nil {
		t.Fatal(err)
	}
	if priv != "" || enc != nil {
		t.Fatal("private details survive account deletion")
	}
	if r := finder.do("GET", "/api/v1/listings/"+lost, nil); r.Status != 404 {
		t.Fatalf("deleted user's listing still public: %d", r.Status)
	}
	// The finder keeps the claim record, now under an anonymous name.
	v := finder.mustStatus(finder.do("GET", "/api/v1/claims/"+c, nil), 200)
	if strings.Contains(string(v.Raw), "Egasi") || strings.Contains(string(v.Raw), "egasi@") {
		t.Fatalf("claim still names the deleted user: %s", v.Raw)
	}
	// Audit trail: deletion recorded without the email.
	var n int
	if err := e.pool.QueryRow(ctx, "SELECT count(*) FROM audit_logs WHERE action = 'auth.account_deleted' AND target_id = $1 AND metadata::text NOT LIKE '%egasi%'", ownerID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("audit records: %d", n)
	}
	// The email can be registered again as a new, unrelated account.
	again := e.registerAndLogin("egasi@topamiz.uz", "Yangi Egasi")
	me := again.mustStatus(again.do("GET", "/api/v1/me", nil), 200).Body
	if me["id"] == ownerID {
		t.Fatal("re-registration revived the deleted account")
	}
}

func TestDeletedAccountCannotBeRevivedByStaff(t *testing.T) {
	e := newEnv(t)
	admin := e.registerAndLogin("admin@topamiz.uz", "Admin Bek")
	e.setRole("admin@topamiz.uz", "admin")
	admin.login("admin@topamiz.uz", testPassword)
	u := e.registerAndLogin("ketuvchi@topamiz.uz", "Ketuvchi Odam")
	id := u.mustStatus(u.do("GET", "/api/v1/me", nil), 200).Body["id"].(string)
	u.mustStatus(u.do("POST", "/api/v1/auth/delete-account", map[string]string{"password": testPassword}), 204)
	if r := admin.do("PATCH", "/api/v1/admin/users/"+id+"/status", map[string]string{"status": "active"}); r.Status != 404 {
		t.Fatalf("status change on deleted account: %d %s", r.Status, r.Raw)
	}
	if r := admin.do("PATCH", "/api/v1/admin/users/"+id+"/role", map[string]string{"role": "moderator"}); r.Status != 404 {
		t.Fatalf("role change on deleted account: %d %s", r.Status, r.Raw)
	}
}
