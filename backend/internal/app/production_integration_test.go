package app

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/topamiz/topamiz/backend/internal/platform/secretbox"
	"github.com/topamiz/topamiz/backend/internal/rekey"
)

func TestListingPrivateDetailsEncryptedAtRest(t *testing.T) {
	e := newEnv(t)
	owner := e.registerAndLogin("egasi@topamiz.uz", "Egasi Bek")
	other := e.registerAndLogin("boshqa@topamiz.uz", "Boshqa Odam")
	secret := "IMEI 356938035643809, orqasida tirnalgan"
	l := owner.mustStatus(owner.do("POST", "/api/v1/listings", with(listingBody("lost", "Qora Samsung"), "private_details", secret)), 201).Body
	id := l["id"].(string)
	if l["private_details"] != secret {
		t.Fatalf("owner response %v", l["private_details"])
	}
	ctx := context.Background()
	var plain string
	var enc []byte
	if err := e.pool.QueryRow(ctx, "SELECT private_details, private_details_enc FROM listings WHERE id = $1", id).Scan(&plain, &enc); err != nil {
		t.Fatal(err)
	}
	if plain != "" || len(enc) == 0 || strings.Contains(string(enc), "356938") || secretbox.KeyID(enc) != 1 {
		t.Fatalf("stored plain=%q enc=%d bytes key=%d", plain, len(enc), secretbox.KeyID(enc))
	}
	// Owner reads it back; nobody else sees it.
	if got := owner.do("GET", "/api/v1/listings/"+id, nil).Body["private_details"]; got != secret {
		t.Fatalf("owner read %v", got)
	}
	if r := other.do("GET", "/api/v1/listings/"+id, nil); strings.Contains(string(r.Raw), "356938") || r.Body["private_details"] != nil {
		t.Fatalf("other user sees private details: %s", r.Raw)
	}
	// Editing re-encrypts; clearing stores nothing.
	owner.mustStatus(owner.do("PATCH", "/api/v1/listings/"+id, with(listingBody("lost", "Qora Samsung"), "private_details", "yangi belgi")), 200)
	if got := owner.do("GET", "/api/v1/listings/"+id, nil).Body["private_details"]; got != "yangi belgi" {
		t.Fatalf("after edit %v", got)
	}
	owner.mustStatus(owner.do("PATCH", "/api/v1/listings/"+id, with(listingBody("lost", "Qora Samsung"), "private_details", "")), 200)
	if n := e.count("SELECT count(*) FROM listings WHERE id = $1 AND private_details_enc IS NULL AND private_details = ''", id); n != 1 {
		t.Fatal("cleared private details still stored")
	}

	// A ciphertext moved to another listing does not open there.
	id2 := owner.mustStatus(owner.do("POST", "/api/v1/listings", with(listingBody("lost", "Kalitlar"), "private_details", "brelok")), 201).Body["id"].(string)
	id3 := owner.mustStatus(owner.do("POST", "/api/v1/listings", listingBody("lost", "Hamyon")), 201).Body["id"].(string)
	if _, err := e.pool.Exec(ctx, "UPDATE listings SET private_details_enc = (SELECT private_details_enc FROM listings WHERE id = $1) WHERE id = $2", id2, id3); err != nil {
		t.Fatal(err)
	}
	if r := owner.do("GET", "/api/v1/listings/"+id3, nil); r.Status != 500 || strings.Contains(string(r.Raw), "brelok") {
		t.Fatalf("swapped ciphertext: %d %s", r.Status, r.Raw)
	}
}

func TestLegacyPrivateDetailsBackfill(t *testing.T) {
	e := newEnv(t)
	owner := e.registerAndLogin("egasi@topamiz.uz", "Egasi Bek")
	id := owner.mustStatus(owner.do("POST", "/api/v1/listings", listingBody("lost", "Eski e'lon")), 201).Body["id"].(string)
	ctx := context.Background()
	// A row written before encryption existed.
	if _, err := e.pool.Exec(ctx, "UPDATE listings SET private_details = 'eski IMEI 4821', private_details_enc = NULL WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if got := owner.do("GET", "/api/v1/listings/"+id, nil).Body["private_details"]; got != "eski IMEI 4821" {
		t.Fatalf("legacy read before backfill: %v", got)
	}
	n, err := e.app.Listings.EncryptLegacyPrivate(ctx)
	if err != nil || n != 1 {
		t.Fatalf("backfill %d %v", n, err)
	}
	if n, _ := e.app.Listings.EncryptLegacyPrivate(ctx); n != 0 {
		t.Fatal("backfill not idempotent")
	}
	if c := e.count("SELECT count(*) FROM listings WHERE id = $1 AND private_details = '' AND private_details_enc IS NOT NULL", id); c != 1 {
		t.Fatal("plaintext not replaced")
	}
	if got := owner.do("GET", "/api/v1/listings/"+id, nil).Body["private_details"]; got != "eski IMEI 4821" {
		t.Fatalf("after backfill: %v", got)
	}
}

func TestBootstrapAdminNeedsVerifiedEmail(t *testing.T) {
	e := newEnv(t, func(d *Deps) { d.BootstrapAdmins = []string{"Boss@Topamiz.uz"} })
	c := e.client()
	r := c.mustStatus(c.do("POST", "/api/v1/auth/register", map[string]string{"email": "boss@topamiz.uz", "password": testPassword, "full_name": "Asosiy Admin"}), 201)
	c.access = r.Body["access_token"].(string)
	// Registering with the address is not enough.
	if role := c.mustStatus(c.do("GET", "/api/v1/me", nil), 200).Body["role"]; role != "user" {
		t.Fatalf("role before verification: %v", role)
	}
	if n, _ := e.app.Users.PromoteBootstrapAdmins(context.Background()); n != 0 {
		t.Fatal("unverified account promoted at startup")
	}
	c.mustStatus(c.do("POST", "/api/v1/auth/verify-email", map[string]string{"token": e.lastToken("boss@topamiz.uz")}), 200)
	if role := c.mustStatus(c.do("GET", "/api/v1/me", nil), 200).Body["role"]; role != "admin" {
		t.Fatalf("role after verification: %v", role)
	}
	if n := e.count("SELECT count(*) FROM audit_logs WHERE action = 'admin.user_role_changed' AND metadata->>'via' = 'bootstrap'"); n != 1 {
		t.Fatalf("bootstrap audits %d", n)
	}
	// Other accounts are unaffected.
	u := e.registerAndLogin("oddiy@topamiz.uz", "Oddiy")
	if role := u.do("GET", "/api/v1/me", nil).Body["role"]; role != "user" {
		t.Fatalf("other role %v", role)
	}
}

func TestLoginLockoutIsPerClientIP(t *testing.T) {
	e := newEnv(t, func(d *Deps) { d.TrustProxy, d.ProxyHops = true, 1 })
	e.registerAndLogin("qurbon@topamiz.uz", "Qurbon")
	attacker, owner := e.client(), e.client()
	bad := map[string]string{"email": "qurbon@topamiz.uz", "password": "NotThePassword1"}
	for i := 0; i < 5; i++ {
		// A forged True-Client-IP must not change which IP is counted.
		attacker.mustStatus(attacker.do("POST", "/api/v1/auth/login", bad, "X-Forwarded-For", "203.0.113.66", "True-Client-IP", fmt.Sprintf("10.9.9.%d", i)), 401)
	}
	if r := attacker.do("POST", "/api/v1/auth/login", map[string]string{"email": "qurbon@topamiz.uz", "password": testPassword}, "X-Forwarded-For", "203.0.113.66"); r.Status != 429 {
		t.Fatalf("attacker IP not locked: %d", r.Status)
	}
	// The real owner, from their own IP, still signs in.
	owner.mustStatus(owner.login("qurbon@topamiz.uz", testPassword), 200)
}

func TestStaffCannotDecideOwnCase(t *testing.T) {
	e := newEnv(t)
	mod := e.registerAndLogin("mod@topamiz.uz", "Moderator")
	e.setRole("mod@topamiz.uz", "moderator")
	id := mod.mustStatus(mod.do("POST", "/api/v1/listings", listingBody("lost", "O'z e'lonim")), 201).Body["id"].(string)
	if r := mod.do("POST", "/api/v1/admin/listings/"+id+"/remove", map[string]string{"reason": "spam", "note": "o'zimniki"}); r.Status != 403 {
		t.Fatalf("moderator removed own listing: %d %s", r.Status, r.Raw)
	}
}

func TestKeyRotationReseals(t *testing.T) {
	e := newEnv(t)
	finder := e.registerAndLogin("topuvchi@topamiz.uz", "Topuvchi")
	owner := e.registerAndLogin("egasi@topamiz.uz", "Egasi")
	owner.mustStatus(owner.do("POST", "/api/v1/listings", with(listingBody("lost", "Telefon"), "private_details", "IMEI 1234")), 201)
	owner.claim(finder.postFound("Topilgan telefon"), "")

	k1 := []byte("0123456789abcdef0123456789abcdef") // the test env's key 1
	k2 := []byte("fedcba9876543210fedcba9876543210")
	ctx := context.Background()
	ring, err := secretbox.NewRing(map[byte][]byte{1: k1, 2: k2}, 2)
	if err != nil {
		t.Fatal(err)
	}
	total := func(rs []rekey.Result) (checked, resealed, failed int) {
		for _, r := range rs {
			checked, resealed, failed = checked+r.Checked, resealed+r.Resealed, failed+r.Failed
		}
		return
	}
	// A wrong key ring changes nothing and reports every value.
	wrong, _ := secretbox.NewRing(map[byte][]byte{3: k2}, 3)
	rs, err := rekey.Run(ctx, e.pool, wrong, false)
	if c, r, f := total(rs); err != nil || r != 0 || f != c || c < 4 {
		t.Fatalf("wrong ring: checked %d resealed %d failed %d err %v", c, r, f, err)
	}
	rs, err = rekey.Run(ctx, e.pool, ring, true)
	if c, r, f := total(rs); err != nil || r != c || f != 0 {
		t.Fatalf("dry run: %d %d %d %v", c, r, f, err)
	}
	if n := e.count("SELECT count(*) FROM listings WHERE get_byte(private_details_enc, 1) = 2"); n != 0 {
		t.Fatal("dry run wrote")
	}
	rs, err = rekey.Run(ctx, e.pool, ring, false)
	if c, r, f := total(rs); err != nil || r != c || f != 0 {
		t.Fatalf("rotate: %d %d %d %v", c, r, f, err)
	}
	// Everything now opens with key 2 alone; nothing is left to reseal.
	only2, _ := secretbox.NewRing(map[byte][]byte{2: k2}, 2)
	rs, err = rekey.Run(ctx, e.pool, only2, false)
	if c, r, f := total(rs); err != nil || r != 0 || f != 0 || c < 4 {
		t.Fatalf("after rotation: %d %d %d %v", c, r, f, err)
	}
}
