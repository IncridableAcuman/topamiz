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
