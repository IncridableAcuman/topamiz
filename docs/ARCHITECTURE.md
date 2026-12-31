# TOPAMIZ arxitekturasi

## Umumiy ko'rinish

```
Brauzer (React SPA) ──HTTPS/JSON──► Go API (Chi) ──► PostgreSQL
                     ◄──WebSocket── (Phase 6)    ├─► Redis (cache, rate limit, sessiyalar)
                                                 └─► S3 (dev'da SeaweedFS) — rasmlar
```

**Modulli monolit**: bitta Go binary, ichida mustaqil biznes modullari. Har modul
o'z handler → service → repository qatlamiga ega; modullar bir-birining
jadvallariga to'g'ridan-to'g'ri murojaat qilmaydi, faqat service interfeyslari orqali.

## Backend (`backend/`)

```
cmd/api/              main: config → DB → migrations → Redis → HTTP server, graceful shutdown
api/openapi.yaml      OpenAPI 3.1 — har bir endpoint shu yerda hujjatlanadi
migrations/           Goose SQL migrationlari (binary ichiga embed qilingan)
queries/              sqlc uchun SQL so'rovlar
internal/
  app/                router: middleware va modullarni ulash
  platform/           umumiy infratuzilma (biznes logikasiz)
    config/           env o'zgaruvchilardan konfiguratsiya, validatsiya
    logger/           slog, maxfiy maydonlarni [REDACTED] qilish
    httpx/            JSON javob, xato konverti, middleware (request id, log, recover, security headers)
    database/         pgx pool, migratsiya; sqlc/ — generatsiya qilingan kod
    cache/            Redis client
    health/           /healthz (liveness), /readyz (Postgres + Redis + S3)
    auth/             Bearer JWT middleware, RBAC (user / moderator / admin)
    password/         Argon2id (PHC format)
    token/            JWT access tokens, opaque tokens + SHA-256
    ratelimit/        Redis fixed-window counters, per-IP middleware
    mailer/           SMTP (Mailpit in dev)
    storage/          S3 client (SeaweedFS in dev), private bucket
    imaging/          image validation + re-encode (strips EXIF/GPS)
    audit/            append-only audit_logs writer
    validate/         field validation with Uzbek messages
  identity/           register, login, refresh rotation, sessions, verify, reset
  users/              /me profile + avatar, public profile, admin user control
  categories/ lostitems/ founditems/ media/ locations/
  search/ matching/ claims/ rewards/ payments/ transactions/ messaging/
  notifications/ reviews/ moderation/ analytics/      ← keyingi bosqichlarda
```

### Qoidalar
- HTTP handlerda biznes logika yo'q — faqat decode → service → encode.
- Bir nechta yozuvga tegadigan operatsiyalar DB tranzaksiyasida.
- Pul summalari — `BIGINT` tiyinda. Float hech qachon.
- Xato javobi doim bir xil: `{"error":{"code","message","fields?"},"request_id"}`.
  Ichki xato tafsilotlari logga yoziladi, mijozga qaytarilmaydi.
- Loglarda `password`, `token`, `phone`, `secret`… kalitlari avtomatik yashiriladi.
- Konfiguratsiya faqat env orqali; production'da CORS `*` taqiqlangan.

## Autentifikatsiya

```
login ──► access token (JWT HS256, 15 daq, faqat xotirada)
      └─► refresh token (tasodifiy 256 bit, HttpOnly SameSite=Strict cookie,
          Path=/api/v1/auth; DB'da faqat SHA-256 hash)
```

- **Sessiya** = bitta qurilma (`sessions` jadvali). Access token `sid` ni olib yuradi;
  har so'rovda sessiya tirikligi va foydalanuvchi holati DB'dan tekshiriladi, shuning
  uchun logout / sessiyani yopish / bloklash **darhol** kuchga kiradi. Rol ham token emas,
  DB'dan olinadi.
- **Rotation**: har refresh'da yangi token beriladi, eskisi `used_at` bilan belgilanadi.
  Ishlatilgan token qayta kelsa (o'g'irlangan) — butun sessiya yopiladi. Bir necha soniya
  ichidagi takror (bir nechta tab) — `409`, frontend qayta urinadi.
- **CSRF**: cookie endpointlari (`/refresh`, `/logout`) `Origin` ni tekshiradi.
- **Enumeration himoyasi**: register va forgot-password har doim `202`; noma'lum email
  uchun ham Argon2 bajariladi (timing bir xil).
- **Brute-force**: email bo'yicha 5 xato → 15 daqiqa blok; IP bo'yicha rate limit.
- **Parol tiklash / o'zgartirish** boshqa sessiyalarni yopadi va xabar emaili yuboradi.
- Birinchi admin faqat CLI orqali: `make admin EMAIL=...` (HTTP orqali imkonsiz).

## Frontend (`frontend/`)

```
src/
  app/                providers (TanStack Query, Toaster), routes
  components/ui/      shadcn/ui (Base UI asosida)
  components/layout/  header, footer, root layout
  components/listings kartalar va badge'lar
  features/<modul>/   har modulning API hook'lari (useQuery/useMutation)
  pages/              sahifalar
  lib/api.ts          fetch client: base URL, credentials, timeout, ApiError,
                      401 → bitta umumiy refresh → qayta so'rov
  features/auth/      store (zustand), session (refresh/bootstrap), hooks, guards, schemas
  data/               vaqtinchalik statik ma'lumotlar (kategoriyalar, hududlar)
```

### Dizayn tizimi
- Brend rangi: teal (`--primary`). Semantik ranglar: `lost` (to'q sariq), `found` (yashil) —
  `bg-lost`, `text-found`, `bg-found-soft` va h.k. Tailwind utility sifatida mavjud.
- Shrift: Geist Variable. Radius 0.75rem. Light/dark tokenlar `src/index.css` da.
- Mobile-first; har sahifa 375px kenglikda gorizontal skrollsiz ishlashi E2E testda tekshiriladi.

## Lokal ishga tushirish

Qarang: [README](../README.md).

## Testlar

| Qatlam | Vosita | Buyruq |
|--------|--------|--------|
| Go unit/handler | `go test` | `make test-backend` |
| Go integratsiya (DB) | `TEST_DATABASE_URL` bo'lsa ishlaydi | `make test-backend` |
| Frontend unit/komponent | Vitest + Testing Library | `cd frontend && npm test` |
| E2E | Playwright (desktop + mobil) | `cd frontend && npm run test:e2e` |
| E2E full stack | API + DB + Redis + S3 + Mailpit | `make up && cd frontend && npm run test:e2e:full` |
