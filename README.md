# TOPAMIZ

**Yo'qotdingizmi? Topamiz.** — yo'qolgan buyumlarni egasiga xavfsiz qaytarish platformasi (O'zbekiston).

Stack: Go (Chi, pgx, sqlc, Goose) · PostgreSQL · Redis · React + Vite + TypeScript · Tailwind CSS · shadcn/ui · TanStack Query.

## Tez boshlash

Talablar: Go 1.26+, Node 24+, Docker.

```bash
cp .env.example .env               # kerak bo'lsa o'zgartiring
make up                            # PostgreSQL (5433), Redis (6380), S3/SeaweedFS (9000), Mailpit (8025)
make api                           # API: http://localhost:8080  (migrationlar avtomatik)
cd frontend && npm install && npm run dev   # Web: http://localhost:5173
```

Tekshirish: `curl localhost:8080/readyz` → `{"status":"ok",...}`.

- Emaillar (tasdiqlash, parol tiklash) dev'da **Mailpit**'ga tushadi: http://localhost:8025. `.env` da haqiqiy SMTP berilsa, `make api` haqiqiy xat yuboradi; E2E esa (`make api-e2e`) har doim Mailpit'dan foydalanadi.
- Matching API ichidagi fon worker'da ishlaydi (alohida jarayon kerak emas). Og'irliklar va chegaralar: `.env` dagi `MATCH_WEIGHTS`, `MATCH_MIN_SCORE` (taklif, default 50), `MATCH_EMAIL_SCORE` (email, default 70). Noto'g'ri `MATCH_WEIGHTS` bo'lsa API ishga tushmaydi.
- Egalik arizalari javoblari, e'lon maxfiy belgilari va topshirish kodi shifrlanadi: production'da `DATA_ENCRYPTION_KEY` majburiy (`openssl rand -base64 32`, secret manager'da saqlang — yo'qolsa javoblarni ochib bo'lmaydi). Dev'da bo'sh qoldirilsa kalit `JWT_SECRET` dan hosil qilinadi. Muddatlar: `CLAIM_REVIEW_TTL`, `CLAIM_ANSWER_TTL`.
- To'lovlar standart holatda o'chiq (`PAYMENTS_MODE=disabled`). Payme sandbox uchun `PAYMENTS_MODE=sandbox`, `PAYME_MERCHANT_ID`, `PAYME_KEY` (sandbox kabinetidan; `.env` da saqlang, commit qilmang). Callback: `POST /api/v1/payments/payme`. Haqiqiy pul (`live`) hali yoqilmagan — DECISIONS D4/D6.
- Birinchi administrator: ro'yxatdan o'ting, so'ng `make admin EMAIL=siz@example.uz`. Production'da `BOOTSTRAP_ADMIN_EMAILS` (email tasdiqlangach avtomatik).

Docker ichida API ham: `docker compose --profile full up --build`.

## Buyruqlar

| Buyruq | Vazifasi |
|--------|----------|
| `make test` | Backend + frontend testlari |
| `cd backend && go run ./cmd/loadtest -base http://localhost:18080` | Yuklama testi (faqat bir martalik bazaga qarshi) |
| `topamizctl rotate-keys [-dry-run]` | Shifrlash kalitini almashtirish (ENCRYPTION.md) |
| `make sqlc` | `queries/*.sql` dan Go kodini qayta generatsiya qilish |
| `cd frontend && npm run test:e2e` | Playwright E2E (frontend) |
| `cd frontend && npm run test:e2e:full` | To'liq stack E2E (`make up` kerak) |

To'liq stack E2E boshqa portlarda ham ishlaydi (masalan `make api` 8080'da ochiq bo'lsa):
`E2E_API_PORT=8081 E2E_WEB_PORT=4174 npm run test:e2e:full`.
| `make admin EMAIL=… [ROLE=moderator]` | Foydalanuvchiga rol berish |

Yangi migration: `backend/migrations/0000N_nom.sql` (Goose formati) — API ishga tushganda qo'llanadi.

## Production

Render Blueprint (`render.yaml`) + Neon Postgres: bitta Docker servis web ilova, API va WebSocket'ni
`https://topamiz.onrender.com` dan beradi. Qadamlar va barcha muhit o'zgaruvchilari: [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).
Production image'ni lokal sinash: `docker build -t topamiz .`

## Hujjatlar

- [Arxitektura](docs/ARCHITECTURE.md)
- [Product Owner qarorlari](docs/DECISIONS.md)
- [Bosqichlar rejasi](docs/ROADMAP.md)
- API: [`backend/api/openapi.yaml`](backend/api/openapi.yaml)
- [Deploy (Render + Neon)](docs/DEPLOYMENT.md)
- Xavfsizlik: [SECURITY](docs/security/SECURITY.md) · [Shifrlash](docs/security/ENCRYPTION.md) · [Saqlash muddatlari](docs/security/DATA_RETENTION.md)
- Operatsiyalar: [Zaxira va tiklash](docs/operations/BACKUP_AND_RECOVERY.md) · [Monitoring](docs/operations/MONITORING.md) · [Unumdorlik](docs/operations/PERFORMANCE.md) · [To'lovlar tayyorligi](docs/operations/PAYMENT_PRODUCTION_READINESS.md)
- [Phase 8 audit](docs/audits/PHASE_8_INITIAL_AUDIT.md)
