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
    health/           /healthz (liveness), /readyz (Postgres + Redis)
  identity/ users/ categories/ lostitems/ founditems/ media/ locations/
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

## Frontend (`frontend/`)

```
src/
  app/                providers (TanStack Query, Toaster), routes
  components/ui/      shadcn/ui (Base UI asosida)
  components/layout/  header, footer, root layout
  components/listings kartalar va badge'lar
  features/<modul>/   har modulning API hook'lari (useQuery/useMutation)
  pages/              sahifalar
  lib/api.ts          fetch client: base URL, credentials, timeout, ApiError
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
