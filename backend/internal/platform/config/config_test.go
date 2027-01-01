package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) (string, bool) {
	base := map[string]string{
		"JWT_SECRET":    "0123456789abcdef0123456789abcdef",
		"S3_ACCESS_KEY": "k",
		"S3_SECRET_KEY": "s",
	}
	return func(k string) (string, bool) {
		if v, ok := m[k]; ok {
			return v, true
		}
		v, ok := base[k]
		return v, ok
	}
}

func TestAuthValidation(t *testing.T) {
	_, err := Load(env(map[string]string{
		"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://x",
		"JWT_SECRET": "short", "ACCESS_TOKEN_TTL": "2h",
	}))
	if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") || !strings.Contains(err.Error(), "ACCESS_TOKEN_TTL") {
		t.Fatalf("expected auth errors, got %v", err)
	}
	_, err = Load(env(map[string]string{
		"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://x",
		"APP_ENV": "production", "COOKIE_SECURE": "false",
	}))
	if err == nil || !strings.Contains(err.Error(), "COOKIE_SECURE") {
		t.Fatalf("expected COOKIE_SECURE error, got %v", err)
	}
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"DATABASE_URL": "postgres://x",
		"REDIS_URL":    "redis://x",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Env != EnvDevelopment || cfg.HTTP.Addr != ":8080" || cfg.HTTP.ShutdownTimeout != 20*time.Second {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if len(cfg.CORS.AllowedOrigins) != 1 || cfg.CORS.AllowedOrigins[0] != "http://localhost:5173" {
		t.Fatalf("unexpected CORS default: %v", cfg.CORS.AllowedOrigins)
	}
}

func TestLoadMissingRequired(t *testing.T) {
	_, err := Load(func(string) (string, bool) { return "", false })
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") || !strings.Contains(err.Error(), "REDIS_URL") {
		t.Fatalf("expected required errors, got %v", err)
	}
}

func TestLoadInvalidValues(t *testing.T) {
	_, err := Load(env(map[string]string{
		"DATABASE_URL":       "postgres://x",
		"REDIS_URL":          "redis://x",
		"APP_ENV":            "staging",
		"HTTP_READ_TIMEOUT":  "soon",
		"DATABASE_MAX_CONNS": "many",
	}))
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{"APP_ENV", "HTTP_READ_TIMEOUT", "DATABASE_MAX_CONNS"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %s", err, want)
		}
	}
}

func TestProductionRejectsWildcardCORS(t *testing.T) {
	_, err := Load(env(map[string]string{
		"DATABASE_URL":         "postgres://x",
		"REDIS_URL":            "redis://x",
		"APP_ENV":              "production",
		"CORS_ALLOWED_ORIGINS": "https://topamiz.uz, *",
	}))
	if err == nil || !strings.Contains(err.Error(), "wildcard") {
		t.Fatalf("expected wildcard error, got %v", err)
	}
}

func TestDataEncryptionKey(t *testing.T) {
	db := map[string]string{"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://x"}
	with := func(kv ...string) map[string]string {
		m := map[string]string{}
		for k, v := range db {
			m[k] = v
		}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	// Development: derived from JWT_SECRET, stable across loads.
	a, err := Load(env(with()))
	if err != nil || len(a.DataKey) != 32 {
		t.Fatalf("derived key: %v %d", err, len(a.DataKey))
	}
	b, _ := Load(env(with()))
	if string(a.DataKey) != string(b.DataKey) || string(a.DataKey) == string(a.Auth.JWTSecret) {
		t.Fatal("derived key must be stable and differ from JWT_SECRET")
	}
	// Explicit key.
	c, err := Load(env(with("DATA_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")))
	if err != nil || string(c.DataKey) != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("explicit key: %v", err)
	}
	for _, bad := range []string{"not base64!", "c2hvcnQ="} {
		if _, err := Load(env(with("DATA_ENCRYPTION_KEY", bad))); err == nil || !strings.Contains(err.Error(), "DATA_ENCRYPTION_KEY") {
			t.Fatalf("%q accepted: %v", bad, err)
		}
	}
	// Production requires it.
	if _, err := Load(env(with("APP_ENV", "production"))); err == nil || !strings.Contains(err.Error(), "DATA_ENCRYPTION_KEY: required") {
		t.Fatalf("production without key: %v", err)
	}
}

func TestRateLimitMultiplier(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://x"}
	cfg, err := Load(env(base))
	if err != nil || cfg.RateLimitMultiplier != 1 {
		t.Fatalf("default: %v %d", err, cfg.RateLimitMultiplier)
	}
	base["RATE_LIMIT_MULTIPLIER"] = "50"
	if cfg, err = Load(env(base)); err != nil || cfg.RateLimitMultiplier != 50 {
		t.Fatalf("dev override: %v", err)
	}
	base["APP_ENV"] = "production"
	if _, err := Load(env(base)); err == nil || !strings.Contains(err.Error(), "RATE_LIMIT_MULTIPLIER: must be 1 in production") {
		t.Fatalf("production must refuse a multiplier: %v", err)
	}
}

func TestPaymentsMode(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://x"}
	cfg, err := Load(env(base))
	if err != nil || cfg.Payments.Mode != PaymentsDisabled {
		t.Fatalf("default: %v %q", err, cfg.Payments.Mode)
	}
	base["PAYMENTS_MODE"] = "sandbox"
	if _, err := Load(env(base)); err == nil || !strings.Contains(err.Error(), "PAYME_MERCHANT_ID and PAYME_KEY") {
		t.Fatalf("sandbox without credentials: %v", err)
	}
	base["PAYME_MERCHANT_ID"], base["PAYME_KEY"] = "m", "k"
	if cfg, err = Load(env(base)); err != nil || cfg.Payments.PaymeCheckoutURL != "https://checkout.test.paycom.uz" {
		t.Fatalf("sandbox: %v %q", err, cfg.Payments.PaymeCheckoutURL)
	}
	base["PAYME_CHECKOUT_URL"] = "https://checkout.paycom.uz"
	if _, err := Load(env(base)); err == nil || !strings.Contains(err.Error(), "live checkout") {
		t.Fatalf("live checkout in sandbox: %v", err)
	}
	base["PAYMENTS_MODE"] = "live"
	if _, err := Load(env(base)); err == nil || !strings.Contains(err.Error(), "only with APP_ENV=production") {
		t.Fatalf("live outside production must be refused: %v", err)
	}
}

// prodLive is a production config with live Payme fully set up.
func prodLive() map[string]string {
	return map[string]string{"APP_ENV": "production", "REDIS_URL": "rediss://red-x:6379", "COOKIE_SECURE": "true",
		"DATABASE_URL": "postgresql://u:p@ep-quiet-sky-123456.us-east-2.aws.neon.tech/neondb?sslmode=require",
		"JWT_SECRET":   strings.Repeat("s", 40), "MEDIA_SIGNING_KEY": strings.Repeat("m", 40), "S3_ACCESS_KEY": "a", "S3_SECRET_KEY": "b", "S3_USE_SSL": "true",
		"APP_BASE_URL": "https://topamiz.onrender.com", "CORS_ALLOWED_ORIGINS": "https://topamiz.onrender.com",
		"DATA_ENCRYPTION_KEY": "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=",
		"PAYMENTS_MODE":       "live", "PAYME_MERCHANT_ID": "m", "PAYME_KEY": "k", "PAYME_ALLOWED_IPS": "185.234.113.0/28",
		"PAYME_FISCAL_IKPU": "10305008001000000", "PAYME_FISCAL_PACKAGE_CODE": "1545643", "PAYME_FISCAL_VAT_PERCENT": "12"}
}

func TestPaymentsLive(t *testing.T) {
	cfg, err := Load(env(prodLive()))
	if err != nil {
		t.Fatalf("complete live config rejected: %v", err)
	}
	p := cfg.Payments
	if p.PaymeCheckoutURL != PaymeLiveCheckout || !p.On() || p.FiscalVATPercent != 12 || p.FiscalTitle == "" {
		t.Fatalf("live defaults: %+v", p)
	}
	cases := []struct {
		name, key, value, want string
	}{
		{"sandbox checkout", "PAYME_CHECKOUT_URL", "https://checkout.test.paycom.uz", "live mode needs"},
		{"no allowlist", "PAYME_ALLOWED_IPS", "", "PAYME_ALLOWED_IPS"},
		{"no key", "PAYME_KEY", "", "PAYME_MERCHANT_ID and PAYME_KEY"},
		{"no IKPU", "PAYME_FISCAL_IKPU", "", "fiscal receipt"},
		{"short IKPU", "PAYME_FISCAL_IKPU", "1030500800", "17 digits"},
		{"letters in package code", "PAYME_FISCAL_PACKAGE_CODE", "15x", "digits only"},
		{"no VAT", "PAYME_FISCAL_VAT_PERCENT", "-1", "fiscal receipt"},
		{"VAT over 100", "PAYME_FISCAL_VAT_PERCENT", "112", "between 0 and 100"},
		{"development", "APP_ENV", "development", "only with APP_ENV=production"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := prodLive()
			m[c.key] = c.value
			if c.value == "" {
				delete(m, c.key)
			}
			if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want %q, got %v", c.want, err)
			}
		})
	}
	// Sandbox may carry fiscal fields (to test receipts) but not half of them.
	m := prodLive()
	m["PAYMENTS_MODE"], m["PAYME_CHECKOUT_URL"] = "sandbox", PaymeSandboxCheckout
	if _, err := Load(env(m)); err != nil {
		t.Fatalf("sandbox with fiscal fields: %v", err)
	}
	delete(m, "PAYME_FISCAL_PACKAGE_CODE")
	if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), "together") {
		t.Fatalf("partial fiscal fields: %v", err)
	}
}

func TestDataEncryptionKeyRing(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://x",
		"DATA_ENCRYPTION_KEY": "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="}
	with := func(kv ...string) map[string]string {
		m := map[string]string{}
		for k, v := range base {
			m[k] = v
		}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	k2 := "MjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjI=" // "2" × 32
	c, err := Load(env(with("DATA_ENCRYPTION_KEYS", "2:"+k2)))
	if err != nil || len(c.DataKeys) != 2 || c.DataKeyID != 2 || string(c.DataKey) != strings.Repeat("2", 32) {
		t.Fatalf("ring: %v keys=%d active=%d", err, len(c.DataKeys), c.DataKeyID)
	}
	// Keep sealing with key 1 while key 2 is being distributed.
	if c, err = Load(env(with("DATA_ENCRYPTION_KEYS", "2:"+k2, "DATA_ENCRYPTION_KEY_ID", "1"))); err != nil || c.DataKeyID != 1 {
		t.Fatalf("explicit active: %v %d", err, c.DataKeyID)
	}
	for _, bad := range [][]string{
		{"DATA_ENCRYPTION_KEYS", "x:" + k2},
		{"DATA_ENCRYPTION_KEYS", "1:" + k2},
		{"DATA_ENCRYPTION_KEYS", "2:short"},
		{"DATA_ENCRYPTION_KEY_ID", "5"},
	} {
		if _, err := Load(env(with(bad...))); err == nil || !strings.Contains(err.Error(), "DATA_ENCRYPTION_KEY") {
			t.Fatalf("%v accepted: %v", bad, err)
		}
	}
}

func TestProductionRequiresTLSAndHTTPS(t *testing.T) {
	m := map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://x?sslmode=disable", "REDIS_URL": "redis://x",
		"JWT_SECRET": strings.Repeat("s", 40), "S3_ACCESS_KEY": "a", "S3_SECRET_KEY": "b", "APP_BASE_URL": "http://topamiz.example",
		"DATA_ENCRYPTION_KEY": "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="}
	_, err := Load(env(m))
	if err == nil || !strings.Contains(err.Error(), "sslmode") || !strings.Contains(err.Error(), "APP_BASE_URL") {
		t.Fatalf("want TLS and https errors, got %v", err)
	}
}

func TestProductionRenderNeonConfig(t *testing.T) {
	m := map[string]string{"APP_ENV": "production", "REDIS_URL": "rediss://red-x:6379", "COOKIE_SECURE": "true",
		"DATABASE_URL": "postgresql://u:p@ep-quiet-sky-123456.us-east-2.aws.neon.tech/neondb?sslmode=require",
		"JWT_SECRET":   strings.Repeat("s", 40), "MEDIA_SIGNING_KEY": strings.Repeat("m", 40), "S3_ACCESS_KEY": "a", "S3_SECRET_KEY": "b", "S3_USE_SSL": "true",
		"APP_BASE_URL": "https://topamiz.onrender.com", "CORS_ALLOWED_ORIGINS": "https://topamiz.onrender.com",
		"DATA_ENCRYPTION_KEY": "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=", "BOOTSTRAP_ADMIN_EMAILS": "boss@topamiz.uz",
		"PUBLIC_DIR": "/app/public", "TRUST_PROXY": "true"}
	cfg, err := Load(env(m))
	if err != nil {
		t.Fatalf("render config rejected: %v", err)
	}
	if len(cfg.BootstrapAdmins) != 1 || cfg.PublicDir != "/app/public" || cfg.ProxyHops != 1 {
		t.Fatalf("cfg %+v", cfg.BootstrapAdmins)
	}
	// Neon's pooled endpoint cannot carry LISTEN/NOTIFY.
	m["DATABASE_URL"] = "postgresql://u:p@ep-quiet-sky-123456-pooler.us-east-2.aws.neon.tech/neondb?sslmode=require"
	if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), "pooler") {
		t.Fatalf("pooler accepted: %v", err)
	}
	m["DATABASE_URL"] = "postgresql://u:p@ep-quiet-sky-123456.us-east-2.aws.neon.tech/neondb?sslmode=require"
	m["S3_USE_SSL"] = "false"
	if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), "S3_USE_SSL") {
		t.Fatalf("plain S3 accepted: %v", err)
	}
}

func TestPaymeAllowedIPs(t *testing.T) {
	m := map[string]string{"APP_ENV": "production", "REDIS_URL": "rediss://red-x:6379", "COOKIE_SECURE": "true",
		"DATABASE_URL": "postgresql://u:p@ep-quiet-sky-123456.us-east-2.aws.neon.tech/neondb?sslmode=require",
		"JWT_SECRET":   strings.Repeat("s", 40), "MEDIA_SIGNING_KEY": strings.Repeat("m", 40), "S3_ACCESS_KEY": "a", "S3_SECRET_KEY": "b", "S3_USE_SSL": "true",
		"APP_BASE_URL": "https://topamiz.onrender.com", "CORS_ALLOWED_ORIGINS": "https://topamiz.onrender.com",
		"DATA_ENCRYPTION_KEY": "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=",
		"PAYMENTS_MODE":       "sandbox", "PAYME_MERCHANT_ID": "m", "PAYME_KEY": "k"}
	// Payments on in production without an allowlist: refused.
	if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), "PAYME_ALLOWED_IPS") {
		t.Fatalf("missing allowlist accepted: %v", err)
	}
	m["PAYME_ALLOWED_IPS"] = "185.234.113.0/28, 203.0.113.7 ,2001:db8::/32,::ffff:198.51.100.1"
	cfg, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, p := range cfg.Payments.PaymeAllowedIPs {
		got = append(got, p.String())
	}
	want := "185.234.113.0/28 203.0.113.7/32 2001:db8::/32 198.51.100.1/32"
	if strings.Join(got, " ") != want {
		t.Fatalf("parsed %v, want %s", got, want)
	}
	m["PAYME_ALLOWED_IPS"] = "185.234.113.0/28,payme.uz"
	if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), `"payme.uz"`) {
		t.Fatalf("invalid entry accepted: %v", err)
	}
	// Payments off: no allowlist needed.
	delete(m, "PAYME_ALLOWED_IPS")
	m["PAYMENTS_MODE"] = "disabled"
	if _, err := Load(env(m)); err != nil {
		t.Fatalf("disabled payments: %v", err)
	}
}

func TestMediaSigningKey(t *testing.T) {
	m := map[string]string{"APP_ENV": "production", "REDIS_URL": "rediss://red-x:6379", "COOKIE_SECURE": "true",
		"DATABASE_URL": "postgresql://u:p@ep-quiet-sky-123456.us-east-2.aws.neon.tech/neondb?sslmode=require",
		"JWT_SECRET":   strings.Repeat("s", 40), "S3_ACCESS_KEY": "a", "S3_SECRET_KEY": "b", "S3_USE_SSL": "true",
		"APP_BASE_URL": "https://topamiz.onrender.com", "CORS_ALLOWED_ORIGINS": "https://topamiz.onrender.com",
		"DATA_ENCRYPTION_KEY": "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="}
	for _, tc := range []struct{ key, wantErr string }{
		{"", "required in production"},
		{"short", "must be at least 32 bytes"},
		{strings.Repeat("s", 40), "must differ from JWT_SECRET"},
	} {
		if tc.key == "" {
			delete(m, "MEDIA_SIGNING_KEY")
		} else {
			m["MEDIA_SIGNING_KEY"] = tc.key
		}
		if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), "MEDIA_SIGNING_KEY: "+tc.wantErr) {
			t.Fatalf("key %q: %v", tc.key, err)
		}
	}
	m["MEDIA_SIGNING_KEY"] = strings.Repeat("m", 40)
	cfg, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if string(cfg.Auth.MediaSigningKey) != strings.Repeat("m", 40) {
		t.Fatal("media key not loaded")
	}
	// Development: falls back to JWT_SECRET so local setups keep working.
	dev := map[string]string{"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://x", "JWT_SECRET": strings.Repeat("j", 32),
		"S3_ACCESS_KEY": "a", "S3_SECRET_KEY": "b"}
	cfg, err = Load(env(dev))
	if err != nil {
		t.Fatal(err)
	}
	if string(cfg.Auth.MediaSigningKey) != strings.Repeat("j", 32) {
		t.Fatal("development fallback missing")
	}
}
