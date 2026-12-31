package app

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/topamiz/topamiz/backend/internal/platform/secretbox"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/identity"
	"github.com/topamiz/topamiz/backend/internal/platform/config"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/mailer"
	"github.com/topamiz/topamiz/backend/internal/platform/password"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
	"github.com/topamiz/topamiz/backend/internal/platform/storage"
	"github.com/topamiz/topamiz/backend/internal/platform/token"
)

const testOrigin = "http://localhost:5173"

type env struct {
	t     *testing.T
	app   *App
	srv   *httptest.Server
	pool  *pgxpool.Pool
	mail  *mailer.Capture
	store *storage.Memory
}

type envOpt func(*Deps)

// newEnv starts the full API against the test database with in-memory
// Redis, storage and mail replacements. Tables are truncated per test.
func newEnv(t *testing.T, opts ...envOpt) *env {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	pool, err := database.Connect(ctx, config.DatabaseConfig{URL: dsn, MaxConns: 8, MinConns: 1, MaxConnLifetime: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := database.Migrate(ctx, pool, log); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE users, audit_logs, match_queue CASCADE"); err != nil {
		t.Fatal(err)
	}
	// Settings an admin can change in a test go back to their defaults.
	if _, err := pool.Exec(ctx, "UPDATE platform_settings SET value = '1000' WHERE key = 'reward.commission_bps'"); err != nil {
		t.Fatal(err)
	}

	e := &env{t: t, pool: pool, mail: &mailer.Capture{}, store: storage.NewMemory()}
	idCfg := identity.DefaultConfig("http://localhost:5173", time.Hour, 24*time.Hour)
	idCfg.RefreshGrace = 0
	d := Deps{
		Log: log, Version: "test", AllowedOrigins: []string{testOrigin},
		Pool: pool, Limits: ratelimit.NewMemoryStore(), Storage: e.store, Mailer: e.mail,
		Hasher:   password.NewHasher(password.TestParams),
		Issuer:   token.NewIssuer([]byte("integration-test-secret-0123456789abcdef"), "topamiz", 5*time.Minute),
		Identity: idCfg, Cookie: identity.CookieConfig{Secure: false}, SyncEmail: true,
		MediaSecret: []byte("integration-media-secret"),
		DataBox:     testBox(t),
	}
	for _, o := range opts {
		o(&d)
	}
	e.app = New(d)
	e.srv = httptest.NewServer(e.app.Handler)
	t.Cleanup(e.srv.Close)
	return e
}

// client is one browser: it keeps the refresh cookie and the access token.
type client struct {
	e      *env
	hc     *http.Client
	access string
}

func (e *env) client() *client {
	jar, _ := cookiejar.New(nil)
	return &client{e: e, hc: &http.Client{Jar: jar}}
}

type resp struct {
	Status int
	Body   map[string]any
	Raw    []byte
	Header http.Header
}

func (r resp) errCode() string {
	if e, ok := r.Body["error"].(map[string]any); ok {
		s, _ := e["code"].(string)
		return s
	}
	return ""
}

func (r resp) field(name string) string {
	if e, ok := r.Body["error"].(map[string]any); ok {
		if f, ok := e["fields"].(map[string]any); ok {
			s, _ := f[name].(string)
			return s
		}
	}
	return ""
}

func (c *client) do(method, path string, body any, hdr ...string) resp {
	c.e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.e.srv.URL+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", testOrigin)
	if c.access != "" {
		req.Header.Set("Authorization", "Bearer "+c.access)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		if hdr[i+1] == "" {
			req.Header.Del(hdr[i])
		} else {
			req.Header.Set(hdr[i], hdr[i+1])
		}
	}
	return c.send(req)
}

func (c *client) send(req *http.Request) resp {
	c.e.t.Helper()
	res, err := c.hc.Do(req)
	if err != nil {
		c.e.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := resp{Status: res.StatusCode, Raw: raw, Header: res.Header}
	_ = json.Unmarshal(raw, &out.Body)
	return out
}

func (c *client) upload(path, field string, data []byte) resp {
	c.e.t.Helper()
	return c.uploadWith(http.MethodPut, path, field, data)
}

func (c *client) uploadWith(method, path, field string, data []byte) resp {
	c.e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile(field, "photo.png")
	fw.Write(data)
	mw.Close()
	req, _ := http.NewRequest(method, c.e.srv.URL+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+c.access)
	return c.send(req)
}

func (c *client) refreshCookie() string {
	u, _ := url.Parse(c.e.srv.URL + "/api/v1/auth/refresh")
	for _, ck := range c.hc.Jar.Cookies(u) {
		if ck.Name == identity.RefreshCookie {
			return ck.Value
		}
	}
	return ""
}

func (c *client) setRefreshCookie(v string) {
	u, _ := url.Parse(c.e.srv.URL + "/api/v1/auth/")
	c.hc.Jar.SetCookies(u, []*http.Cookie{{Name: identity.RefreshCookie, Value: v, Path: "/api/v1/auth"}})
}

func (c *client) mustStatus(r resp, want int) resp {
	c.e.t.Helper()
	if r.Status != want {
		c.e.t.Fatalf("status %d, want %d: %s", r.Status, want, r.Raw)
	}
	return r
}

var tokenRe = regexp.MustCompile(`token=([A-Za-z0-9_-]{43})`)

// lastToken extracts the single-use token from the last email sent to addr.
func (e *env) lastToken(addr string) string {
	e.t.Helper()
	m, ok := e.mail.Last(addr)
	if !ok {
		e.t.Fatalf("no email sent to %s", addr)
	}
	mm := tokenRe.FindStringSubmatch(m.Text)
	if mm == nil {
		e.t.Fatalf("no token in email %q", m.Text)
	}
	return mm[1]
}

const testPassword = "parol2026x"

// registerAndLogin creates a verified user and returns a signed-in client.
func (e *env) registerAndLogin(email, name string) *client {
	e.t.Helper()
	c := e.client()
	// Registration signs the user in (one session); then the email is verified.
	r := c.mustStatus(c.do("POST", "/api/v1/auth/register", map[string]string{"email": email, "password": testPassword, "full_name": name}), 201)
	c.access = r.Body["access_token"].(string)
	c.mustStatus(c.do("POST", "/api/v1/auth/verify-email", map[string]string{"token": e.lastToken(email)}), 200)
	return c
}

func (c *client) login(email, pw string) resp {
	c.e.t.Helper()
	r := c.mustStatus(c.do("POST", "/api/v1/auth/login", map[string]string{"email": email, "password": pw}), 200)
	c.access = r.Body["access_token"].(string)
	return r
}

func (e *env) setRole(email, role string) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), "UPDATE users SET role=$2 WHERE email=$1", email, role); err != nil {
		e.t.Fatal(err)
	}
}

// drainMatching runs queued matching jobs now (the worker is not started in tests).
func (e *env) drainMatching() {
	e.t.Helper()
	if err := e.app.Matching.Drain(context.Background()); err != nil {
		e.t.Fatal(err)
	}
}

func testBox(t *testing.T) *secretbox.Box {
	t.Helper()
	b, err := secretbox.New([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
