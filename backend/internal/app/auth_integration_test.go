package app

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/topamiz/topamiz/backend/internal/identity"
)

func TestRegisterValidationAndPrivilegeEscalation(t *testing.T) {
	e := newEnv(t)
	c := e.client()

	r := c.do("POST", "/api/v1/auth/register", map[string]string{"email": "bad", "password": "short", "full_name": "A"})
	if r.Status != 422 || r.field("email") == "" || r.field("password") == "" || r.field("full_name") == "" {
		t.Fatalf("expected field errors, got %d %s", r.Status, r.Raw)
	}

	// Public registration must not accept a role: unknown fields are rejected.
	r = c.do("POST", "/api/v1/auth/register", map[string]any{"email": "x@topamiz.uz", "password": testPassword, "full_name": "Ali Valiyev", "role": "admin"})
	if r.Status != 400 {
		t.Fatalf("role field accepted: %d %s", r.Status, r.Raw)
	}

	reg := c.mustStatus(c.do("POST", "/api/v1/auth/register", map[string]string{"email": "Ali@Topamiz.uz", "password": testPassword, "full_name": "Ali Valiyev"}), 201)
	if reg.Body["user"].(map[string]any)["role"] != "user" || reg.Body["access_token"] == "" {
		t.Fatalf("register should sign in as a plain user: %s", reg.Raw)
	}
	var role string
	if err := e.pool.QueryRow(context.Background(), "SELECT role FROM users WHERE email='ali@topamiz.uz'").Scan(&role); err != nil || role != "user" {
		t.Fatalf("role=%q err=%v (email must be normalized, role must be user)", role, err)
	}
}

func TestRegisterSignsInAndProtectsExistingAccounts(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	body := map[string]string{"email": "vali@topamiz.uz", "password": testPassword, "full_name": "Vali Aliyev"}
	first := c.mustStatus(c.do("POST", "/api/v1/auth/register", body), 201)
	c.access = first.Body["access_token"].(string)
	if me := c.mustStatus(c.do("GET", "/api/v1/me", nil), 200); me.Body["email_verified"] != false {
		t.Fatalf("new account must start unverified: %s", me.Raw)
	}
	if first.Header.Get("Set-Cookie") == "" {
		t.Fatal("register must set the refresh cookie")
	}
	// Registering an existing email never signs anybody in to that account.
	other := e.client()
	second := other.mustStatus(other.do("POST", "/api/v1/auth/register", map[string]string{"email": "vali@topamiz.uz", "password": "boshqaParol9", "full_name": "Hacker"}), 202)
	if _, ok := second.Body["access_token"]; ok || second.Header.Get("Set-Cookie") != "" {
		t.Fatalf("existing email must not get a session: %s", second.Raw)
	}
	m, _ := e.mail.Last("vali@topamiz.uz")
	if !strings.Contains(m.Subject, "allaqachon") {
		t.Fatalf("existing owner should get an 'account exists' email, got %q", m.Subject)
	}
}

func TestEmailVerificationFlow(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	c.mustStatus(c.do("POST", "/api/v1/auth/register", map[string]string{"email": "a@topamiz.uz", "password": testPassword, "full_name": "Ali Valiyev"}), 201)
	tok := e.lastToken("a@topamiz.uz")

	c.login("a@topamiz.uz", testPassword)
	if me := c.mustStatus(c.do("GET", "/api/v1/me", nil), 200); me.Body["email_verified"] != false {
		t.Fatal("should start unverified")
	}

	// Resend invalidates the first token.
	c.mustStatus(c.do("POST", "/api/v1/auth/resend-verification", nil), 202)
	if r := c.do("POST", "/api/v1/auth/verify-email", map[string]string{"token": tok}); r.Status != 400 {
		t.Fatalf("old token still valid: %d", r.Status)
	}
	c.mustStatus(c.do("POST", "/api/v1/auth/verify-email", map[string]string{"token": e.lastToken("a@topamiz.uz")}), 200)
	if me := c.mustStatus(c.do("GET", "/api/v1/me", nil), 200); me.Body["email_verified"] != true {
		t.Fatal("should be verified")
	}
	// Single use.
	if r := c.do("POST", "/api/v1/auth/verify-email", map[string]string{"token": e.lastToken("a@topamiz.uz")}); r.Status != 400 || r.errCode() != "invalid_token" {
		t.Fatalf("token reusable: %d %s", r.Status, r.Raw)
	}
}

func TestLoginResponseAndCookie(t *testing.T) {
	e := newEnv(t)
	c := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	r := c.login("a@topamiz.uz", testPassword)

	if r.Header.Get("Cache-Control") != "no-store" {
		t.Error("token response must not be cached")
	}
	ck := r.Header.Get("Set-Cookie")
	for _, want := range []string{identity.RefreshCookie + "=", "HttpOnly", "SameSite=Strict", "Path=/api/v1/auth"} {
		if !strings.Contains(ck, want) {
			t.Errorf("cookie %q missing %q", ck, want)
		}
	}
	if strings.Contains(string(r.Raw), c.refreshCookie()) {
		t.Error("refresh token must not appear in the JSON body")
	}
	if strings.Contains(string(r.Raw), "password") {
		t.Error("password hash leaked")
	}
}

func TestLoginFailuresAndLockout(t *testing.T) {
	e := newEnv(t)
	e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	c := e.client()

	unknown := c.do("POST", "/api/v1/auth/login", map[string]string{"email": "nobody@topamiz.uz", "password": "whatever1"})
	wrong := c.do("POST", "/api/v1/auth/login", map[string]string{"email": "a@topamiz.uz", "password": "wrongpass1"})
	if unknown.Status != 401 || wrong.Status != 401 || string(unknown.Raw[:40]) != string(wrong.Raw[:40]) {
		t.Fatalf("unknown and wrong-password responses must match: %s / %s", unknown.Raw, wrong.Raw)
	}
	for i := 0; i < 4; i++ {
		c.do("POST", "/api/v1/auth/login", map[string]string{"email": "a@topamiz.uz", "password": "wrongpass1"})
	}
	r := c.do("POST", "/api/v1/auth/login", map[string]string{"email": "a@topamiz.uz", "password": testPassword})
	if r.Status != 429 || r.errCode() != "login_locked" {
		t.Fatalf("expected lockout even with the right password, got %d %s", r.Status, r.Raw)
	}
	var n int
	e.pool.QueryRow(context.Background(), "SELECT count(*) FROM audit_logs WHERE action='auth.login_locked'").Scan(&n)
	if n != 1 {
		t.Fatalf("lockout not audited: %d", n)
	}
}

func TestRefreshRotationAndReuseDetection(t *testing.T) {
	e := newEnv(t)
	c := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	stolen := c.refreshCookie()

	r := c.mustStatus(c.do("POST", "/api/v1/auth/refresh", nil), 200)
	if r.Body["user"].(map[string]any)["email"] != "a@topamiz.uz" {
		t.Fatalf("refresh should return the user: %s", r.Raw)
	}
	rotated := c.refreshCookie()
	if rotated == "" || rotated == stolen {
		t.Fatal("refresh token was not rotated")
	}
	c.access = r.Body["access_token"].(string)

	// An attacker replays the old token: the whole session dies.
	attacker := e.client()
	attacker.setRefreshCookie(stolen)
	if r := attacker.do("POST", "/api/v1/auth/refresh", nil); r.Status != 401 {
		t.Fatalf("replayed token accepted: %d", r.Status)
	}
	if r := c.do("POST", "/api/v1/auth/refresh", nil); r.Status != 401 {
		t.Fatalf("legit token should die with the session: %d", r.Status)
	}
	if r := c.do("GET", "/api/v1/me", nil); r.Status != 401 {
		t.Fatalf("access token should stop working after session revocation: %d", r.Status)
	}
}

func TestRefreshGraceWindowReturnsConflict(t *testing.T) {
	e := newEnv(t, func(d *Deps) { d.Identity.RefreshGrace = time.Hour })
	c := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	old := c.refreshCookie()
	c.mustStatus(c.do("POST", "/api/v1/auth/refresh", nil), 200)

	other := e.client()
	other.setRefreshCookie(old)
	if r := other.do("POST", "/api/v1/auth/refresh", nil); r.Status != 409 {
		t.Fatalf("concurrent refresh should get 409, got %d", r.Status)
	}
	c.mustStatus(c.do("POST", "/api/v1/auth/refresh", nil), 200) // session survives
}

func TestRefreshCSRFProtection(t *testing.T) {
	e := newEnv(t)
	c := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	if r := c.do("POST", "/api/v1/auth/refresh", nil, "Origin", "https://evil.example"); r.Status != 403 {
		t.Fatalf("foreign origin accepted: %d", r.Status)
	}
	if r := c.do("POST", "/api/v1/auth/refresh", nil, "Origin", ""); r.Status != 403 {
		t.Fatalf("missing origin without X-Requested-With accepted: %d", r.Status)
	}
	c.mustStatus(c.do("POST", "/api/v1/auth/refresh", nil, "Origin", "", "X-Requested-With", "topamiz"), 200)
}

func TestLogoutRevokesSession(t *testing.T) {
	e := newEnv(t)
	c := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	c.mustStatus(c.do("POST", "/api/v1/auth/logout", nil), 204)
	if r := c.do("GET", "/api/v1/me", nil); r.Status != 401 {
		t.Fatalf("access token valid after logout: %d", r.Status)
	}
	if r := c.do("POST", "/api/v1/auth/refresh", nil); r.Status != 401 {
		t.Fatalf("refresh valid after logout: %d", r.Status)
	}
	c.mustStatus(c.do("POST", "/api/v1/auth/logout", nil), 204) // idempotent
}

func TestAuthRequired(t *testing.T) {
	e := newEnv(t)
	c := e.client()
	for _, tok := range []string{"", "garbage", "eyJhbGciOiJub25lIn0.e30."} {
		c.access = tok
		if r := c.do("GET", "/api/v1/me", nil); r.Status != 401 || r.Header.Get("WWW-Authenticate") == "" {
			t.Errorf("token %q: status %d", tok, r.Status)
		}
	}
}

func TestPasswordResetFlow(t *testing.T) {
	e := newEnv(t)
	laptop := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	anon := e.client()

	before := e.mail.Count("ghost@topamiz.uz")
	unknown := anon.mustStatus(anon.do("POST", "/api/v1/auth/forgot-password", map[string]string{"email": "ghost@topamiz.uz"}), 202)
	known := anon.mustStatus(anon.do("POST", "/api/v1/auth/forgot-password", map[string]string{"email": "a@topamiz.uz"}), 202)
	if string(unknown.Raw) != string(known.Raw) || e.mail.Count("ghost@topamiz.uz") != before {
		t.Fatal("forgot-password must not reveal registration")
	}
	tok := e.lastToken("a@topamiz.uz")

	if r := anon.do("POST", "/api/v1/auth/reset-password", map[string]string{"token": tok, "password": "weak"}); r.Status != 422 {
		t.Fatalf("weak password accepted: %d", r.Status)
	}
	anon.mustStatus(anon.do("POST", "/api/v1/auth/reset-password", map[string]string{"token": tok, "password": "yangiParol99"}), 204)
	if r := anon.do("POST", "/api/v1/auth/reset-password", map[string]string{"token": tok, "password": "boshqaParol99"}); r.Status != 400 {
		t.Fatalf("reset token reusable: %d", r.Status)
	}
	if r := laptop.do("GET", "/api/v1/me", nil); r.Status != 401 {
		t.Fatalf("existing sessions must be revoked after reset: %d", r.Status)
	}
	if r := anon.do("POST", "/api/v1/auth/login", map[string]string{"email": "a@topamiz.uz", "password": testPassword}); r.Status != 401 {
		t.Fatal("old password still works")
	}
	anon.login("a@topamiz.uz", "yangiParol99")
	if m, _ := e.mail.Last("a@topamiz.uz"); !strings.Contains(m.Subject, "o'zgartirildi") {
		t.Fatalf("password-changed notice not sent: %q", m.Subject)
	}
}

func TestChangePasswordAndSessions(t *testing.T) {
	e := newEnv(t)
	phone := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	laptop := e.client()
	laptop.login("a@topamiz.uz", testPassword)

	list := phone.mustStatus(phone.do("GET", "/api/v1/auth/sessions", nil), 200)
	items := list.Body["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(items))
	}
	current := 0
	for _, it := range items {
		if it.(map[string]any)["current"] == true {
			current++
		}
	}
	if current != 1 {
		t.Fatalf("exactly one session must be current, got %d", current)
	}

	r := phone.do("POST", "/api/v1/auth/change-password", map[string]string{"current_password": "wrongpass1", "new_password": "yangiParol99"})
	if r.Status != 422 || r.field("current_password") == "" {
		t.Fatalf("wrong current password accepted: %d %s", r.Status, r.Raw)
	}
	phone.mustStatus(phone.do("POST", "/api/v1/auth/change-password", map[string]string{"current_password": testPassword, "new_password": "yangiParol99"}), 204)
	phone.mustStatus(phone.do("GET", "/api/v1/me", nil), 200)
	if r := laptop.do("GET", "/api/v1/me", nil); r.Status != 401 {
		t.Fatalf("other sessions must be revoked: %d", r.Status)
	}
}

func TestRevokeOtherSessionsAndForeignSession(t *testing.T) {
	e := newEnv(t)
	a1 := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	a2 := e.client()
	a2.login("a@topamiz.uz", testPassword)
	b := e.registerAndLogin("b@topamiz.uz", "Botir Karimov")

	// B cannot revoke A's session.
	aSessions := a1.mustStatus(a1.do("GET", "/api/v1/auth/sessions", nil), 200).Body["items"].([]any)
	aID := aSessions[0].(map[string]any)["id"].(string)
	if r := b.do("DELETE", "/api/v1/auth/sessions/"+aID, nil); r.Status != 404 {
		t.Fatalf("foreign session revoke: %d", r.Status)
	}

	r := a1.mustStatus(a1.do("POST", "/api/v1/auth/sessions/revoke-others", nil), 200)
	if r.Body["revoked"].(float64) != 1 {
		t.Fatalf("revoked = %v", r.Body["revoked"])
	}
	if r := a2.do("GET", "/api/v1/me", nil); r.Status != 401 {
		t.Fatal("other session still active")
	}
	a1.mustStatus(a1.do("GET", "/api/v1/me", nil), 200)
}

func TestProfilePrivacy(t *testing.T) {
	e := newEnv(t)
	a := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")
	b := e.registerAndLogin("b@topamiz.uz", "Botir Karimov")

	if r := a.do("PATCH", "/api/v1/me", map[string]any{"full_name": "Ali Valiyev", "phone": "90 123"}); r.Status != 422 || r.field("phone") == "" {
		t.Fatalf("invalid phone accepted: %d %s", r.Status, r.Raw)
	}
	me := a.mustStatus(a.do("PATCH", "/api/v1/me", map[string]any{"full_name": "  Ali   Valiyev ", "phone": "+998 90 123-45-67"}), 200)
	if me.Body["phone"] != "+998901234567" || me.Body["full_name"] != "Ali Valiyev" {
		t.Fatalf("normalization failed: %s", me.Raw)
	}
	// Same phone on another account: rejected without confirming who owns it.
	if r := b.do("PATCH", "/api/v1/me", map[string]any{"full_name": "Botir Karimov", "phone": "+998901234567"}); r.Status != 422 || strings.Contains(string(r.Raw), "a@topamiz.uz") {
		t.Fatalf("duplicate phone: %d %s", r.Status, r.Raw)
	}

	id := me.Body["id"].(string)
	pub := b.mustStatus(b.do("GET", "/api/v1/users/"+id, nil), 200)
	raw := string(pub.Raw)
	for _, leak := range []string{"998901234567", "a@topamiz.uz", "phone\":", "email\":", "Valiyev"} {
		if strings.Contains(raw, leak) {
			t.Errorf("public profile leaks %q: %s", leak, raw)
		}
	}
	if pub.Body["display_name"] != "Ali V." {
		t.Errorf("display name = %v", pub.Body["display_name"])
	}

	var meta string
	e.pool.QueryRow(context.Background(), "SELECT metadata::text FROM audit_logs WHERE action='user.profile_updated' LIMIT 1").Scan(&meta)
	if strings.Contains(meta, "998") {
		t.Errorf("audit log contains phone number: %s", meta)
	}
}

func TestAvatarUpload(t *testing.T) {
	e := newEnv(t)
	a := e.registerAndLogin("a@topamiz.uz", "Ali Valiyev")

	if r := a.upload("/api/v1/me/avatar", "file", []byte("<svg onload=alert(1)>")); r.Status != 422 {
		t.Fatalf("svg accepted: %d", r.Status)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 800, 600))
	for x := 0; x < 800; x++ {
		img.Set(x, x%600, color.NRGBA{G: 180, A: 255})
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	if buf.Len() < 1<<10 {
		t.Fatal("setup")
	}
	me := a.mustStatus(a.upload("/api/v1/me/avatar", "file", buf.Bytes()), 200)
	url, _ := me.Body["avatar_url"].(string)
	if !strings.HasPrefix(url, "/api/v1/users/") {
		t.Fatalf("avatar_url = %q", url)
	}
	anon := e.client()
	r := anon.mustStatus(anon.do("GET", url, nil), 200)
	if r.Header.Get("Content-Type") != "image/jpeg" || !bytes.HasPrefix(r.Raw, []byte{0xFF, 0xD8}) {
		t.Fatalf("avatar not served as JPEG: %s", r.Header.Get("Content-Type"))
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(r.Raw))
	if err != nil || cfg.Width != 512 || cfg.Height != 384 {
		t.Fatalf("avatar not resized: %+v %v", cfg, err)
	}

	// Replacing the avatar deletes the old object.
	a.mustStatus(a.upload("/api/v1/me/avatar", "file", buf.Bytes()), 200)
	if e.store.Len() != 1 {
		t.Fatalf("old avatar not deleted: %d objects", e.store.Len())
	}
	me = a.mustStatus(a.do("DELETE", "/api/v1/me/avatar", nil), 200)
	if me.Body["avatar_url"] != nil || e.store.Len() != 0 {
		t.Fatal("avatar not removed")
	}
}

func TestAdminRBAC(t *testing.T) {
	e := newEnv(t)
	user := e.registerAndLogin("user@topamiz.uz", "Oddiy Foydalanuvchi")
	mod := e.registerAndLogin("mod@topamiz.uz", "Moderator Bek")
	admin := e.registerAndLogin("admin@topamiz.uz", "Admin Aka")
	e.setRole("mod@topamiz.uz", "moderator")
	e.setRole("admin@topamiz.uz", "admin")

	if r := user.do("GET", "/api/v1/admin/users", nil); r.Status != 403 {
		t.Fatalf("user reached admin list: %d", r.Status)
	}
	// The role comes from the database, so promotion applies without re-login.
	list := mod.mustStatus(mod.do("GET", "/api/v1/admin/users?query=admin&page_size=5", nil), 200)
	if list.Body["total"].(float64) != 1 {
		t.Fatalf("search failed: %s", list.Raw)
	}
	if strings.Contains(string(list.Raw), "password") {
		t.Fatal("admin list leaks password hash")
	}
	if r := mod.do("GET", "/api/v1/admin/users?query=%25", nil); r.Body["total"].(float64) != 0 {
		t.Fatalf("LIKE wildcard not escaped: %s", r.Raw)
	}

	userID := user.mustStatus(user.do("GET", "/api/v1/me", nil), 200).Body["id"].(string)
	adminID := admin.mustStatus(admin.do("GET", "/api/v1/me", nil), 200).Body["id"].(string)

	if r := mod.do("PATCH", "/api/v1/admin/users/"+userID+"/role", map[string]string{"role": "admin"}); r.Status != 403 {
		t.Fatalf("moderator changed a role: %d", r.Status)
	}
	if r := mod.do("PATCH", "/api/v1/admin/users/"+adminID+"/status", map[string]string{"status": "blocked", "reason": "x"}); r.Status != 403 {
		t.Fatalf("moderator blocked an admin: %d", r.Status)
	}
	if r := admin.do("PATCH", "/api/v1/admin/users/"+adminID+"/role", map[string]string{"role": "user"}); r.Status != 403 {
		t.Fatalf("admin changed own role: %d", r.Status)
	}
	if r := mod.do("PATCH", "/api/v1/admin/users/"+userID+"/status", map[string]string{"status": "suspended"}); r.Status != 422 {
		t.Fatalf("suspension without reason: %d", r.Status)
	}

	mod.mustStatus(mod.do("PATCH", "/api/v1/admin/users/"+userID+"/status", map[string]string{"status": "suspended", "reason": "Spam e'lonlar"}), 200)
	if r := user.do("GET", "/api/v1/me", nil); r.Status != 401 {
		t.Fatalf("suspended user's session should be revoked: %d", r.Status)
	}
	r := user.do("POST", "/api/v1/auth/login", map[string]string{"email": "user@topamiz.uz", "password": testPassword})
	if r.Status != 403 || r.errCode() != "account_inactive" {
		t.Fatalf("suspended user logged in: %d %s", r.Status, r.Raw)
	}

	admin.mustStatus(admin.do("PATCH", "/api/v1/admin/users/"+userID+"/status", map[string]string{"status": "active"}), 200)
	user.login("user@topamiz.uz", testPassword)
	admin.mustStatus(admin.do("PATCH", "/api/v1/admin/users/"+userID+"/role", map[string]string{"role": "moderator"}), 200)
	user.mustStatus(user.do("GET", "/api/v1/admin/users", nil), 200)

	var n int
	e.pool.QueryRow(context.Background(), "SELECT count(*) FROM audit_logs WHERE action LIKE 'admin.%'").Scan(&n)
	if n != 3 {
		t.Fatalf("expected 3 admin audit records, got %d", n)
	}
}
