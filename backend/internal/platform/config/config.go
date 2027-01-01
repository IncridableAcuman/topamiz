// Package config loads application configuration from environment variables.
// Secrets are never hardcoded; every value comes from the environment
// (optionally populated from a .env file in development).
package config

import (
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

type Env string

const (
	EnvDevelopment Env = "development"
	EnvTest        Env = "test"
	EnvProduction  Env = "production"
)

type Config struct {
	Env      Env
	HTTP     HTTPConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Log      LogConfig
	CORS     CORSConfig
	Auth     AuthConfig
	SMTP     SMTPConfig
	S3       S3Config
	Matching MatchingConfig
	// DataKey (32 bytes) encrypts ownership-verification answers at rest.
	// DATA_ENCRYPTION_KEY, base64; required in production. Development and
	// test derive one from JWT_SECRET when it is unset.
	DataKey []byte
	// DataKeys is the key ring by ID: DATA_ENCRYPTION_KEY is ID 1 and
	// DATA_ENCRYPTION_KEYS adds "2:<base64>,3:<base64>" for rotation.
	// DataKeyID (DATA_ENCRYPTION_KEY_ID, default: highest ID) seals new values.
	DataKeys  map[byte][]byte
	DataKeyID byte
	// BootstrapAdmins (BOOTSTRAP_ADMIN_EMAILS) are made admins once their
	// email is verified — never on registration alone.
	BootstrapAdmins []string
	// PublicDir (PUBLIC_DIR) serves the built web app from the API process,
	// so the site and the API share one origin in production.
	PublicDir string
	// Claims tuning.
	Claims ClaimsConfig
	// Payments: online reward payments (D4).
	Payments PaymentsConfig
	// RateLimitMultiplier scales every per-IP budget (E2E runs only; must be 1 in production).
	RateLimitMultiplier int
	// AppBaseURL is the public web app URL used in email links.
	AppBaseURL string
	// TrustProxy enables X-Forwarded-For / X-Real-IP handling. Enable only
	// behind a reverse proxy that overwrites these headers.
	TrustProxy bool
	// ProxyHops (TRUSTED_PROXY_HOPS, default 1): which X-Forwarded-For entry,
	// counted from the right, is the client. ClientIPHeader (CLIENT_IP_HEADER)
	// instead names one header the edge proxy always overwrites.
	ProxyHops      int
	ClientIPHeader string
}

type AuthConfig struct {
	JWTSecret []byte
	// MediaSigningKey (MEDIA_SIGNING_KEY) signs listing image URLs and
	// realtime tickets, so that a leak or rotation of one secret does not
	// touch the other. Required in production and must differ from
	// JWT_SECRET; in development and tests it falls back to JWT_SECRET.
	MediaSigningKey []byte
	JWTIssuer       string
	AccessTTL       time.Duration
	RefreshTTL      time.Duration
	SessionMaxAge   time.Duration
	CookieSecure    bool
	CookieDomain    string
	Argon2Memory    uint32 // KiB
	Argon2Time      uint32
	Argon2Threads   uint8
	// Argon2MaxConcurrent (ARGON2_MAX_CONCURRENT): simultaneous hashes; with
	// 64 MiB each, 3 fits a 512 MB instance.
	Argon2MaxConcurrent int
}

// PaymentsConfig: PAYMENTS_MODE is "disabled" (default), "sandbox" (Payme
// test cabinet, test cards) or "live" (real money). Live runs only in
// production, against the live checkout, behind the callback allowlist and
// with the fiscal receipt fields filled in (DECISIONS D4, D9). The finder's
// share stays pending_payout until a payout model is approved (D6).
type PaymentsConfig struct {
	Mode             string
	PaymeMerchantID  string
	PaymeKey         string
	PaymeCheckoutURL string
	PaymeAccount     string
	// PaymeAllowedIPs (PAYME_ALLOWED_IPS): addresses or CIDRs Payme calls
	// from; callbacks from anywhere else are refused before the body is
	// read. Required in production whenever payments are on.
	PaymeAllowedIPs []netip.Prefix
	// Fiscal receipt line Payme prints for each payment (CheckPerformTransaction
	// "detail"): PAYME_FISCAL_IKPU (MXIK/IKPU code, 17 digits),
	// PAYME_FISCAL_PACKAGE_CODE, PAYME_FISCAL_VAT_PERCENT (0–100),
	// PAYME_FISCAL_TITLE. Required in live mode; the values come from the
	// accountant (tasnif.soliq.uz).
	FiscalIKPU        string
	FiscalPackageCode string
	FiscalVATPercent  int
	FiscalTitle       string
}

const (
	PaymentsDisabled = "disabled"
	PaymentsSandbox  = "sandbox"
	PaymentsLive     = "live"

	PaymeSandboxCheckout = "https://checkout.test.paycom.uz"
	PaymeLiveCheckout    = "https://checkout.paycom.uz"
)

// On reports whether a payment provider is configured at all.
func (p PaymentsConfig) On() bool { return p.Mode == PaymentsSandbox || p.Mode == PaymentsLive }

type ClaimsConfig struct {
	ReviewTTL time.Duration // finder must answer a claim within this
	AnswerTTL time.Duration // claimant must answer follow-up questions within this
}

// MatchingConfig tunes the matching engine. Weights are parsed by the
// matching package ("category=15,title=20,…"); empty means defaults.
type MatchingConfig struct {
	Weights    string
	MinScore   int // suggestions below this are not stored
	EmailScore int // suggestions at or above this are also emailed
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

type S3Config struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
	UseSSL    bool
}

type HTTPConfig struct {
	Addr            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type DatabaseConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
}

type RedisConfig struct {
	URL string
}

type LogConfig struct {
	Level  string // debug | info | warn | error
	Format string // json | text
}

type CORSConfig struct {
	AllowedOrigins []string
}

// Load reads configuration using the provided lookup function (os.LookupEnv
// in production code, a map in tests).
func Load(lookup func(string) (string, bool)) (*Config, error) {
	l := loader{lookup: lookup}
	paymentsMode := l.str("PAYMENTS_MODE", PaymentsDisabled)
	checkoutDefault := PaymeSandboxCheckout
	if paymentsMode == PaymentsLive {
		checkoutDefault = PaymeLiveCheckout
	}

	cfg := &Config{
		Env: Env(l.str("APP_ENV", string(EnvDevelopment))),
		HTTP: HTTPConfig{
			Addr:            l.str("HTTP_ADDR", ":8080"),
			ReadTimeout:     l.dur("HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:    l.dur("HTTP_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:     l.dur("HTTP_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout: l.dur("HTTP_SHUTDOWN_TIMEOUT", 20*time.Second),
		},
		Database: DatabaseConfig{
			URL:             l.required("DATABASE_URL"),
			MaxConns:        int32(l.int("DATABASE_MAX_CONNS", 20)),
			MinConns:        int32(l.int("DATABASE_MIN_CONNS", 2)),
			MaxConnLifetime: l.dur("DATABASE_MAX_CONN_LIFETIME", time.Hour),
		},
		Redis: RedisConfig{
			URL: l.required("REDIS_URL"),
		},
		Log: LogConfig{
			Level:  l.str("LOG_LEVEL", "info"),
			Format: l.str("LOG_FORMAT", "json"),
		},
		CORS: CORSConfig{
			AllowedOrigins: l.list("CORS_ALLOWED_ORIGINS", []string{"http://localhost:5173"}),
		},
		Auth: AuthConfig{
			JWTSecret:           []byte(l.required("JWT_SECRET")),
			MediaSigningKey:     []byte(l.str("MEDIA_SIGNING_KEY", "")),
			JWTIssuer:           l.str("JWT_ISSUER", "topamiz"),
			AccessTTL:           l.dur("ACCESS_TOKEN_TTL", 15*time.Minute),
			RefreshTTL:          l.dur("REFRESH_TOKEN_TTL", 30*24*time.Hour),
			SessionMaxAge:       l.dur("SESSION_MAX_AGE", 90*24*time.Hour),
			CookieSecure:        l.bool("COOKIE_SECURE", true),
			CookieDomain:        l.str("COOKIE_DOMAIN", ""),
			Argon2Memory:        uint32(l.int("ARGON2_MEMORY_KIB", 64*1024)),
			Argon2Time:          uint32(l.int("ARGON2_ITERATIONS", 3)),
			Argon2Threads:       uint8(l.int("ARGON2_PARALLELISM", 2)),
			Argon2MaxConcurrent: l.int("ARGON2_MAX_CONCURRENT", 4),
		},
		SMTP: SMTPConfig{
			Host:     l.str("SMTP_HOST", "localhost"),
			Port:     l.int("SMTP_PORT", 1025),
			Username: l.str("SMTP_USERNAME", ""),
			Password: l.str("SMTP_PASSWORD", ""),
			From:     l.str("SMTP_FROM", "TOPAMIZ <no-reply@topamiz.uz>"),
		},
		S3: S3Config{
			Endpoint:  l.str("S3_ENDPOINT", "localhost:9000"),
			Region:    l.str("S3_REGION", "us-east-1"),
			Bucket:    l.str("S3_BUCKET", "topamiz"),
			AccessKey: l.required("S3_ACCESS_KEY"),
			SecretKey: l.required("S3_SECRET_KEY"),
			UseSSL:    l.bool("S3_USE_SSL", false),
		},
		Matching: MatchingConfig{
			Weights:    l.str("MATCH_WEIGHTS", ""),
			MinScore:   l.int("MATCH_MIN_SCORE", 50),
			EmailScore: l.int("MATCH_EMAIL_SCORE", 70),
		},
		Payments: PaymentsConfig{
			Mode:              paymentsMode,
			PaymeMerchantID:   l.str("PAYME_MERCHANT_ID", ""),
			PaymeKey:          l.str("PAYME_KEY", ""),
			PaymeCheckoutURL:  strings.TrimRight(l.str("PAYME_CHECKOUT_URL", checkoutDefault), "/"),
			PaymeAccount:      l.str("PAYME_ACCOUNT_FIELD", "order_id"),
			PaymeAllowedIPs:   l.prefixes("PAYME_ALLOWED_IPS"),
			FiscalIKPU:        l.str("PAYME_FISCAL_IKPU", ""),
			FiscalPackageCode: l.str("PAYME_FISCAL_PACKAGE_CODE", ""),
			FiscalVATPercent:  l.int("PAYME_FISCAL_VAT_PERCENT", -1),
			FiscalTitle:       l.str("PAYME_FISCAL_TITLE", "Topamiz: topilgan buyum uchun mukofot"),
		},
		RateLimitMultiplier: l.int("RATE_LIMIT_MULTIPLIER", 1),
		Claims: ClaimsConfig{
			ReviewTTL: l.dur("CLAIM_REVIEW_TTL", 14*24*time.Hour),
			AnswerTTL: l.dur("CLAIM_ANSWER_TTL", 7*24*time.Hour),
		},
		AppBaseURL:     strings.TrimRight(l.str("APP_BASE_URL", "http://localhost:5173"), "/"),
		TrustProxy:     l.bool("TRUST_PROXY", false),
		ProxyHops:      l.int("TRUSTED_PROXY_HOPS", 1),
		ClientIPHeader: l.str("CLIENT_IP_HEADER", ""),
	}

	if len(cfg.Auth.JWTSecret) > 0 && len(cfg.Auth.JWTSecret) < 32 {
		l.errs = append(l.errs, errors.New("JWT_SECRET: must be at least 32 bytes"))
	}
	switch {
	case len(cfg.Auth.MediaSigningKey) == 0 && cfg.Env == EnvProduction:
		l.errs = append(l.errs, errors.New("MEDIA_SIGNING_KEY: required in production (separate from JWT_SECRET)"))
	case len(cfg.Auth.MediaSigningKey) == 0:
		cfg.Auth.MediaSigningKey = cfg.Auth.JWTSecret // development and tests only
	case len(cfg.Auth.MediaSigningKey) < 32:
		l.errs = append(l.errs, errors.New("MEDIA_SIGNING_KEY: must be at least 32 bytes"))
	case cfg.Env == EnvProduction && string(cfg.Auth.MediaSigningKey) == string(cfg.Auth.JWTSecret):
		l.errs = append(l.errs, errors.New("MEDIA_SIGNING_KEY: must differ from JWT_SECRET"))
	}
	if cfg.Auth.AccessTTL > time.Hour {
		l.errs = append(l.errs, errors.New("ACCESS_TOKEN_TTL: must not exceed 1h"))
	}
	if cfg.Auth.RefreshTTL > cfg.Auth.SessionMaxAge {
		l.errs = append(l.errs, errors.New("REFRESH_TOKEN_TTL: must not exceed SESSION_MAX_AGE"))
	}

	cfg.DataKeys = map[byte][]byte{}
	decodeKey := func(name, raw string) []byte {
		k, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw))
		if err != nil || len(k) != 32 {
			l.errs = append(l.errs, fmt.Errorf("%s: must be 32 bytes, base64 (openssl rand -base64 32)", name))
			return nil
		}
		return k
	}
	if raw := l.str("DATA_ENCRYPTION_KEY", ""); raw != "" {
		cfg.DataKeys[1] = decodeKey("DATA_ENCRYPTION_KEY", raw)
	}
	for _, item := range l.list("DATA_ENCRYPTION_KEYS", nil) {
		idStr, raw, ok := strings.Cut(item, ":")
		id, err := strconv.Atoi(strings.TrimSpace(idStr))
		if !ok || err != nil || id < 1 || id > 255 {
			l.errs = append(l.errs, errors.New(`DATA_ENCRYPTION_KEYS: entries are "<id 1-255>:<base64 key>"`))
			continue
		}
		if _, dup := cfg.DataKeys[byte(id)]; dup {
			l.errs = append(l.errs, fmt.Errorf("DATA_ENCRYPTION_KEYS: key %d given twice", id))
			continue
		}
		cfg.DataKeys[byte(id)] = decodeKey(fmt.Sprintf("DATA_ENCRYPTION_KEYS[%d]", id), raw)
	}
	if len(cfg.DataKeys) == 0 {
		if cfg.Env == EnvProduction {
			// Never invent a production key: records sealed with it would be
			// lost with the next deploy.
			l.errs = append(l.errs, errors.New("DATA_ENCRYPTION_KEY: required in production"))
		} else if len(cfg.Auth.JWTSecret) >= 32 {
			k, _ := hkdf.Key(sha256.New, cfg.Auth.JWTSecret, nil, "topamiz-data-key-v1", 32)
			cfg.DataKeys[1] = k
		}
	}
	if len(cfg.DataKeys) > 0 {
		for id := range cfg.DataKeys {
			cfg.DataKeyID = max(cfg.DataKeyID, id)
		}
		if raw := l.str("DATA_ENCRYPTION_KEY_ID", ""); raw != "" {
			id, err := strconv.Atoi(raw)
			if _, ok := cfg.DataKeys[byte(id)]; err != nil || id < 1 || id > 255 || !ok {
				l.errs = append(l.errs, errors.New("DATA_ENCRYPTION_KEY_ID: must name a configured key"))
			} else {
				cfg.DataKeyID = byte(id)
			}
		}
		cfg.DataKey = cfg.DataKeys[cfg.DataKeyID]
	}
	cfg.BootstrapAdmins = l.list("BOOTSTRAP_ADMIN_EMAILS", nil)
	cfg.PublicDir = l.str("PUBLIC_DIR", "")
	if cfg.Claims.ReviewTTL < time.Hour || cfg.Claims.AnswerTTL < time.Hour {
		l.errs = append(l.errs, errors.New("CLAIM_REVIEW_TTL / CLAIM_ANSWER_TTL: at least 1h"))
	}

	if m := cfg.Matching; m.MinScore < 1 || m.MinScore > 100 || m.EmailScore < m.MinScore || m.EmailScore > 100 {
		l.errs = append(l.errs, errors.New("MATCH_MIN_SCORE / MATCH_EMAIL_SCORE: need 1 ≤ min ≤ email ≤ 100"))
	}

	switch cfg.Env {
	case EnvDevelopment, EnvTest, EnvProduction:
	default:
		l.errs = append(l.errs, fmt.Errorf("APP_ENV: unsupported value %q", cfg.Env))
	}
	switch cfg.Payments.Mode {
	case PaymentsDisabled:
	case PaymentsSandbox:
		if cfg.Payments.PaymeMerchantID == "" || cfg.Payments.PaymeKey == "" {
			l.errs = append(l.errs, errors.New("PAYMENTS_MODE=sandbox: PAYME_MERCHANT_ID and PAYME_KEY are required"))
		}
		if strings.Contains(cfg.Payments.PaymeCheckoutURL, "//checkout.paycom.uz") {
			l.errs = append(l.errs, errors.New("PAYME_CHECKOUT_URL: the live checkout is not allowed in sandbox mode"))
		}
		if cfg.Env == EnvProduction && len(cfg.Payments.PaymeAllowedIPs) == 0 {
			l.errs = append(l.errs, errors.New("PAYME_ALLOWED_IPS: required in production when payments are on (Payme's callback addresses)"))
		}
	case PaymentsLive:
		p := cfg.Payments
		if p.PaymeMerchantID == "" || p.PaymeKey == "" {
			l.errs = append(l.errs, errors.New("PAYMENTS_MODE=live: PAYME_MERCHANT_ID and PAYME_KEY are required"))
		}
		if cfg.Env != EnvProduction {
			l.errs = append(l.errs, errors.New("PAYMENTS_MODE=live: only with APP_ENV=production (use sandbox elsewhere)"))
		}
		if p.PaymeCheckoutURL != PaymeLiveCheckout {
			l.errs = append(l.errs, fmt.Errorf("PAYME_CHECKOUT_URL: live mode needs %s", PaymeLiveCheckout))
		}
		if len(p.PaymeAllowedIPs) == 0 {
			l.errs = append(l.errs, errors.New("PAYME_ALLOWED_IPS: required in live mode (Payme's callback addresses)"))
		}
		if p.FiscalIKPU == "" || p.FiscalPackageCode == "" || p.FiscalVATPercent < 0 {
			l.errs = append(l.errs, errors.New("PAYMENTS_MODE=live: PAYME_FISCAL_IKPU, PAYME_FISCAL_PACKAGE_CODE and PAYME_FISCAL_VAT_PERCENT are required (fiscal receipt)"))
		}
	default:
		l.errs = append(l.errs, fmt.Errorf("PAYMENTS_MODE: unsupported value %q", cfg.Payments.Mode))
	}
	if p := cfg.Payments; p.On() {
		if p.FiscalIKPU != "" && !digits(p.FiscalIKPU, 17, 17) {
			l.errs = append(l.errs, errors.New("PAYME_FISCAL_IKPU: 17 digits (MXIK code)"))
		}
		if p.FiscalPackageCode != "" && !digits(p.FiscalPackageCode, 1, 20) {
			l.errs = append(l.errs, errors.New("PAYME_FISCAL_PACKAGE_CODE: digits only"))
		}
		if p.FiscalVATPercent > 100 || p.FiscalVATPercent < -1 {
			l.errs = append(l.errs, errors.New("PAYME_FISCAL_VAT_PERCENT: between 0 and 100"))
		}
		if (p.FiscalIKPU == "") != (p.FiscalPackageCode == "") || (p.FiscalIKPU != "" && p.FiscalVATPercent < 0) {
			l.errs = append(l.errs, errors.New("PAYME_FISCAL_*: set IKPU, package code and VAT percent together"))
		}
		if t := strings.TrimSpace(p.FiscalTitle); t == "" || len([]rune(t)) > 128 {
			l.errs = append(l.errs, errors.New("PAYME_FISCAL_TITLE: 1–128 characters"))
		}
	}
	if cfg.RateLimitMultiplier < 1 || cfg.RateLimitMultiplier > 1000 {
		l.errs = append(l.errs, errors.New("RATE_LIMIT_MULTIPLIER: between 1 and 1000"))
	}
	if cfg.Env == EnvProduction {
		if cfg.RateLimitMultiplier != 1 {
			l.errs = append(l.errs, errors.New("RATE_LIMIT_MULTIPLIER: must be 1 in production"))
		}
		if !cfg.Auth.CookieSecure {
			l.errs = append(l.errs, errors.New("COOKIE_SECURE: must be true in production"))
		}
		if cfg.Auth.Argon2Memory < 19*1024 {
			l.errs = append(l.errs, errors.New("ARGON2_MEMORY_KIB: at least 19456 in production"))
		}
		if !strings.HasPrefix(cfg.AppBaseURL, "https://") {
			l.errs = append(l.errs, errors.New("APP_BASE_URL: must be https in production"))
		}
		if strings.Contains(cfg.Database.URL, "sslmode=disable") {
			l.errs = append(l.errs, errors.New("DATABASE_URL: TLS is required in production (sslmode=require or verify-full)"))
		}
		if !strings.Contains(cfg.Database.URL, "sslmode=") {
			l.errs = append(l.errs, errors.New("DATABASE_URL: set sslmode=require (or verify-full) in production"))
		}
		// Realtime uses LISTEN/NOTIFY, which a transaction-mode pooler (Neon's
		// "-pooler" host, PgBouncer) does not carry: use the direct endpoint.
		if strings.Contains(cfg.Database.URL, "-pooler.") {
			l.errs = append(l.errs, errors.New("DATABASE_URL: use the direct (non-pooler) endpoint; realtime needs LISTEN/NOTIFY"))
		}
		if !cfg.S3.UseSSL {
			l.errs = append(l.errs, errors.New("S3_USE_SSL: must be true in production"))
		}
		for _, o := range cfg.CORS.AllowedOrigins {
			if o == "*" {
				l.errs = append(l.errs, errors.New("CORS_ALLOWED_ORIGINS: wildcard is not allowed in production"))
			}
		}
	}

	if len(l.errs) > 0 {
		return nil, errors.Join(l.errs...)
	}
	return cfg, nil
}

// FromEnv loads configuration from the process environment.
func FromEnv() (*Config, error) { return Load(os.LookupEnv) }

type loader struct {
	lookup func(string) (string, bool)
	errs   []error
}

func (l *loader) get(key string) (string, bool) {
	v, ok := l.lookup(key)
	v = strings.TrimSpace(v)
	return v, ok && v != ""
}

func (l *loader) str(key, def string) string {
	if v, ok := l.get(key); ok {
		return v
	}
	return def
}

func (l *loader) required(key string) string {
	v, ok := l.get(key)
	if !ok {
		l.errs = append(l.errs, fmt.Errorf("%s: required", key))
	}
	return v
}

func (l *loader) int(key string, def int) int {
	v, ok := l.get(key)
	if !ok {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s: invalid integer %q", key, v))
		return def
	}
	return n
}

func (l *loader) bool(key string, def bool) bool {
	v, ok := l.get(key)
	if !ok {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s: invalid boolean %q", key, v))
		return def
	}
	return b
}

func (l *loader) dur(key string, def time.Duration) time.Duration {
	v, ok := l.get(key)
	if !ok {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s: invalid duration %q", key, v))
		return def
	}
	return d
}

// prefixes parses a comma-separated list of IP addresses and CIDRs.
func (l *loader) prefixes(key string) []netip.Prefix {
	var out []netip.Prefix
	for _, s := range l.list(key, nil) {
		if p, err := netip.ParsePrefix(s); err == nil {
			out = append(out, p.Masked())
			continue
		}
		a, err := netip.ParseAddr(s)
		if err != nil {
			l.errs = append(l.errs, fmt.Errorf("%s: %q is not an IP address or CIDR", key, s))
			continue
		}
		a = a.Unmap()
		out = append(out, netip.PrefixFrom(a, a.BitLen()))
	}
	return out
}

func (l *loader) list(key string, def []string) []string {
	v, ok := l.get(key)
	if !ok {
		return def
	}
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// digits reports whether s is only ASCII digits, with length in [min, max].
func digits(s string, min, max int) bool {
	if len(s) < min || len(s) > max {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
