package app

import "testing"

func TestSystemStatusIsAdminOnly(t *testing.T) {
	e := newEnv(t)
	admin := e.registerAndLogin("admin@topamiz.uz", "Admin Bek")
	e.setRole("admin@topamiz.uz", "admin")
	admin.login("admin@topamiz.uz", testPassword)
	mod := e.registerAndLogin("mod@topamiz.uz", "Moderator Aka")
	e.setRole("mod@topamiz.uz", "moderator")
	mod.login("mod@topamiz.uz", testPassword)
	if r := mod.do("GET", "/api/v1/admin/system", nil); r.Status != 403 {
		t.Fatalf("moderator: %d", r.Status)
	}
	if r := e.client().do("GET", "/api/v1/admin/system", nil); r.Status != 401 {
		t.Fatalf("anonymous: %d", r.Status)
	}
	s := admin.mustStatus(admin.do("GET", "/api/v1/admin/system", nil), 200).Body
	db := s["db"].(map[string]any)
	if db["max_conns"].(float64) < 1 || s["goroutines"].(float64) < 1 || s["matching"] == nil {
		t.Fatalf("system: %v", s)
	}
	if p := s["payments"].(map[string]any); p["mode"] != "disabled" {
		t.Fatalf("payments: %v", p)
	}
}

func TestSystemStatusShowsLivePayments(t *testing.T) {
	e := newEnv(t, withLivePayme)
	admin := e.registerAndLogin("admin@topamiz.uz", "Admin Bek")
	e.setRole("admin@topamiz.uz", "admin")
	admin.login("admin@topamiz.uz", testPassword)
	p := admin.mustStatus(admin.do("GET", "/api/v1/admin/system", nil), 200).Body["payments"].(map[string]any)
	if p["mode"] != "live" || p["fiscal_receipt"] != true || p["ip_allowlist"] != false {
		t.Fatalf("payments: %v", p)
	}
}
