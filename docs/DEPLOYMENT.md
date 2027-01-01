# Deploy: Render + Neon

Maqsad: `https://topamiz.onrender.com`. Bitta Docker web service SPA, API va WebSocket'ni bitta origin'dan
beradi. Ma'lumotlar Neon Postgres'da, rasmlar S3-mos storage'da (masalan Cloudflare R2), rate limit Render
Key Value'da. Blueprint: [`render.yaml`](../render.yaml).

> Bu hujjatda haqiqiy secret yo'q va bo'lmasligi kerak. Barcha qiymatlar Render dashboard'ida
> (`sync: false`) yoki secret manager'da saqlanadi.

## Arxitektura

```
Brauzer ──https──> Render (ohio) "topamiz" Docker web service
                    ├─ /            → SPA (PUBLIC_DIR=/app/public, CSP)
                    ├─ /api/v1/*    → Go API
                    └─ /api/v1/realtime → WebSocket
                         │            │              │
                    Neon Postgres   Render Key Value  S3 (R2) + SMTP
                    (us-east-2,     (rate limit,      (rasmlar, xatlar)
                     direct URL)     lockout)
```

Migratsiyalar API ishga tushganda avtomatik qo'llanadi (Goose, embedded). Startup'da eski ochiq maxfiy belgilar
shifrlanadi va `BOOTSTRAP_ADMIN_EMAILS` tekshiriladi.

## 1. Neon

1. Neon'da loyiha yarating. Region: **AWS us-east-2 (Ohio)**, Render ohio bilan bir joyda.
   Postgres 17.
2. Connection string'ni oling va **"Connection pooling" o'chirilgan** variantini tanlang. Host
   `ep-…-pooler.…` emas, `ep-….us-east-2.aws.neon.tech` bo'lishi kerak.
   Sabab: realtime `LISTEN/NOTIFY` ishlatadi, PgBouncer (transaction mode) uni qo'llab-quvvatlamaydi.
   Production config `-pooler.` host'ni **rad etadi** va API ishga tushmaydi.
3. Oxirida `?sslmode=require` bo'lsin (yoki `verify-full`). `sslmode`siz yoki `disable` bilan production
   ishga tushmaydi.
4. Tavsiya: Neon'ning pullik tarifi (Launch+) va kamida 7 kunlik history retention (PITR), compute
   autosuspend'ni o'chirish yoki minimal 0.25 CU. Autosuspend LISTEN ulanishini uzadi; API qayta ulanadi,
   lekin birinchi so'rov sekin bo'ladi.
5. Zaxira uchun faqat o'qiydigan rol: SQL [BACKUP_AND_RECOVERY.md](operations/BACKUP_AND_RECOVERY.md) da.

> ⚠️ Agar Neon connection string (paroli bilan) biror joyda ochiq ko'ringan bo'lsa (terminal tarixi, chat,
> skrinshot), Neon konsolida **parolni almashtiring** (Roles → Reset password) va yangi URL'ni faqat Render'ga
> kiriting.

## 2. Obyekt storage (rasmlar)

Cloudflare R2 (yoki Backblaze B2, AWS S3):

1. Private bucket yarating (masalan `topamiz-media`). Public access **o'chiq**: rasmlar faqat API orqali
   imzolangan havola bilan beriladi.
2. Faqat shu bucket uchun Object Read & Write API token yarating.
3. Qiymatlar: `S3_ENDPOINT=<account-id>.r2.cloudflarestorage.com` (sxemasiz), `S3_REGION=auto`,
   `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_USE_SSL=true`.
4. Media zaxirasi uchun ikkinchi bucket yoki boshqa provayder (`deploy/backup/media-backup.sh`).

## 3. SMTP (email)

Tranzaksion email provayderi (masalan Brevo, Mailgun, Postmark, Amazon SES, yoki Google Workspace SMTP relay).

- **Port 587 (STARTTLS).** Port 465 (implicit TLS) qo'llab-quvvatlanmaydi.
- `SMTP_FROM` domeni provayderda tasdiqlangan bo'lsin (SPF, DKIM, DMARC), aks holda xatlar spamga tushadi.
- Oddiy Gmail hisobining parolini ishlatmang. Kerak bo'lsa faqat App Password ishlating va kunlik limitni
  hisobga oling.

## 4. Render Blueprint

1. Render → **New → Blueprint** → GitHub repo `topamiz`, branch `main`. Render `render.yaml`ni o'qiydi va
   `topamiz` (web) hamda `topamiz-redis` (Key Value) servislarini taklif qiladi.
2. Service nomi `topamiz` bo'sh bo'lsa, manzil `https://topamiz.onrender.com` bo'ladi. Band bo'lsa, Render
   suffiks qo'shadi (`topamiz-xxxx.onrender.com`). Unda `APP_BASE_URL` va `CORS_ALLOWED_ORIGINS`ni haqiqiy
   manzilga o'zgartiring, yoki o'z domeningizni ulang (Settings → Custom Domains, masalan `topamiz.uz`) va
   ikkala o'zgaruvchini shu domenga qo'ying.
3. Render `sync: false` qiymatlarini so'raydi:

   | O'zgaruvchi | Qiymat |
   |---|---|
   | `DATABASE_URL` | Neon **direct** URL, `sslmode=require` bilan |
   | `DATA_ENCRYPTION_KEY` | `openssl rand -base64 32`. Uni **o'zingiz** yarating va oflayn nusxasini saqlang (parol menejeri + qog'oz/seyf). Render'ga generatsiya qildirmang |
   | `S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY` | 2-bo'limdan |
   | `SMTP_HOST`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | 3-bo'limdan |
   | `BOOTSTRAP_ADMIN_EMAILS` | Asosiy admin emaili (5-bo'lim) |

   `JWT_SECRET` va `MEDIA_SIGNING_KEY`ni Render o'zi yaratadi (`generateValue`). `REDIS_URL` Key Value'dan avtomatik keladi.
4. **Apply**. Birinchi build ~3–5 daqiqa. Health check: `/readyz` 200 qaytarishi kerak (Postgres, Redis, S3).
5. Tarif: `starter` (0.5 CPU, 512 MB). **Free tarifda instance uxlaydi**: WebSocket, matching worker va soatlik
   ishlar to'xtaydi, shuning uchun production uchun yaroqsiz.

## 5. Asosiy admin

`BOOTSTRAP_ADMIN_EMAILS` repoda yo'q: Blueprint qo'llanganda Render uni so'raydi (`sync: false`). Asosiy admin emailini shu yerga kiriting (bir nechta bo'lsa vergul bilan).

1. Deploydan keyin shu email bilan saytda **ro'yxatdan o'ting**.
2. Kelgan xatdagi havola orqali emailni **tasdiqlang**. Shu zahoti hisob `admin` bo'ladi va audit jurnaliga
   `admin.user_role_changed` (`via: bootstrap`) yoziladi. Tasdiqlanmagan hisob hech qachon admin bo'lmaydi: birov emailni
   oldindan band qilib qo'ysa ham, tasdiqlash havolasi faqat haqiqiy egaga boradi.
3. Agar hisob avval yaratilgan va tasdiqlangan bo'lsa, keyingi restartda admin bo'ladi.
4. Boshqa adminlarni keyin admin panelidan tayinlang. Ro'yxatga yangi email qo'shish uchun o'zgaruvchini
   tahrirlang (vergul bilan ajratiladi).

## 6. Deploydan keyingi tekshiruv

```bash
curl -s https://topamiz.onrender.com/readyz          # {"status":"ok",...,"checks":{"postgres":"ok","redis":"ok","storage":"ok"}}
curl -sI https://topamiz.onrender.com/ | grep -i -E 'strict-transport|content-security'
```

- Ro'yxatdan o'tish → email keladi → tasdiqlash → e'lon (rasm bilan) → boshqa hisobdan qidiruv.
- Admin sifatida `GET /api/v1/admin/system` (hozircha UI'siz, JSON): `db.ping_ms`, `matching.pending`.
- Chat: ikki brauzerda xabar darhol kelishi kerak (WebSocket). Kelmasa `DATABASE_URL` pooler emasligini
  tekshiring.
- Birinchi zaxira va tiklash testini qo'lda ishga tushiring (BACKUP_AND_RECOVERY.md).
- Uptime monitor va log ogohlantirishlarini ulang ([MONITORING.md](operations/MONITORING.md)).

## 7. Operatsiyalar

- **Yangilash:** `main`ga push → Render avtomatik build va deploy qiladi (`autoDeploy: true`). Migratsiya
  muvaffaqiyatsiz bo'lsa yangi instance ishga tushmaydi, eski versiya ishlashda davom etadi.
- **Orqaga qaytarish:** Render → Deploys → oldingi deploy → Rollback. Migratsiyalar orqaga qaytmaydi:
  sxema o'zgarishlari faqat qo'shuvchi bo'lishi kerak.
- **Kalitni almashtirish:** [ENCRYPTION.md](security/ENCRYPTION.md). Qisqasi: `DATA_ENCRYPTION_KEYS`ga yangi
  kalit qo'shiladi, `DATA_ENCRYPTION_KEY_ID` yangisiga o'tkaziladi, deploy qilinadi, so'ng
  `/topamizctl rotate-keys -dry-run`, keyin `-dry-run`siz ishga tushiriladi (Render Shell yoki
  `DATABASE_URL` + kalitlar bilan lokal).
- **Rol berish:** admin panel, yoki `/topamizctl set-role -email <email> -role moderator` (Render Shell).
- **Zaxira:** GitHub Actions `backup.yml` (kunlik). `BACKUP_*` secretlar qo'shilmaguncha ishlamaydi.
- **Masshtab:** CPU birinchi tugaydi (PERFORMANCE.md). Standard (1 CPU) yoki 2 instance. Ilova stateless.
  2 instance'da Neon ulanishlari 2×(`DATABASE_MAX_CONNS`+1).

## Muhit o'zgaruvchilari (to'liq ro'yxat)

**Majburiy** (production): `DATABASE_URL`, `REDIS_URL`, `JWT_SECRET` (≥32 bayt), `MEDIA_SIGNING_KEY` (≥32 bayt, `JWT_SECRET`dan farqli), `S3_ACCESS_KEY`,
`S3_SECRET_KEY`, `DATA_ENCRYPTION_KEY` yoki `DATA_ENCRYPTION_KEYS`.

| O'zgaruvchi | Standart | Render qiymati | Izoh |
|---|---|---|---|
| `APP_ENV` | `development` | `production` | `production` qat'iy tekshiruvlarni yoqadi |
| `APP_BASE_URL` | `http://localhost:5173` | `https://topamiz.onrender.com` | Email havolalari uchun; production'da https |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173` | `https://topamiz.onrender.com` | Vergul bilan; production'da `*` taqiqlangan |
| `PUBLIC_DIR` | bo'sh | `/app/public` | Bo'sh bo'lsa SPA berilmaydi (faqat API) |
| `HTTP_ADDR` | `:8080` | `:8080` | `PORT` ham `8080` (Render uchun) |
| `HTTP_READ_TIMEOUT` / `HTTP_WRITE_TIMEOUT` / `HTTP_IDLE_TIMEOUT` / `HTTP_SHUTDOWN_TIMEOUT` | 10s / 15s / 60s / 20s | standart | |
| `LOG_LEVEL` / `LOG_FORMAT` | `info` / `json` | `info` / `json` | |
| `TRUST_PROXY` | `false` | `true` | Proksi ortida mijoz IP'si |
| `TRUSTED_PROXY_HOPS` | `1` | `1` | `X-Forwarded-For`ning o'ngidan nechta proksi |
| `CLIENT_IP_HEADER` | bo'sh | — | Bitta ishonchli header (masalan `CF-Connecting-IP`, Cloudflare ortida) |
| `DATABASE_URL` | — | secret | Neon direct, `sslmode=require` |
| `DATABASE_MAX_CONNS` / `DATABASE_MIN_CONNS` / `DATABASE_MAX_CONN_LIFETIME` | 20 / 2 / 1h | 10 / 2 / 1h | +1 LISTEN ulanishi |
| `REDIS_URL` | — | Key Value'dan | |
| `JWT_SECRET` | — | generateValue | Faqat access token imzosi |
| `MEDIA_SIGNING_KEY` | dev'da `JWT_SECRET` | generateValue | Rasm havolalari va WS ticket imzosi. Almashtirilsa faqat ochiq rasm havolalari (6–12 soat) va 30 soniyalik ticketlar eskiradi |
| `JWT_ISSUER` | `topamiz` | standart | |
| `ACCESS_TOKEN_TTL` / `REFRESH_TOKEN_TTL` / `SESSION_MAX_AGE` | 15m / 720h / 2160h | standart | Access ≤ 1h |
| `COOKIE_SECURE` / `COOKIE_DOMAIN` | `true` / bo'sh | `true` / bo'sh | Production'da Secure majburiy |
| `ARGON2_MEMORY_KIB` / `ARGON2_ITERATIONS` / `ARGON2_PARALLELISM` | 65536 / 3 / 2 | standart | Production'da xotira ≥ 19456 |
| `ARGON2_MAX_CONCURRENT` | `4` | `3` | Bir vaqtdagi hashlar (64 MiB har biri) |
| `GOMEMLIMIT` | — | `400MiB` | Go runtime; 512 MB instance uchun |
| `DATA_ENCRYPTION_KEY` | — | secret | base64, 32 bayt; key ID 1 |
| `DATA_ENCRYPTION_KEYS` / `DATA_ENCRYPTION_KEY_ID` | — | rotatsiyada | `1:<b64>,2:<b64>` va faol ID |
| `S3_ENDPOINT` / `S3_REGION` / `S3_BUCKET` | `localhost:9000` / `us-east-1` / `topamiz` | secret / `auto` / secret | |
| `S3_ACCESS_KEY` / `S3_SECRET_KEY` | — | secret | |
| `S3_USE_SSL` | `false` | `true` | Production'da majburiy |
| `SMTP_HOST` / `SMTP_PORT` | `localhost` / `1025` | secret / `587` | STARTTLS |
| `SMTP_USERNAME` / `SMTP_PASSWORD` / `SMTP_FROM` | bo'sh / bo'sh / `TOPAMIZ <no-reply@topamiz.uz>` | secret | |
| `BOOTSTRAP_ADMIN_EMAILS` | bo'sh | secret | Email tasdiqlangach admin |
| `RATE_LIMIT_MULTIPLIER` | `1` | `1` | Faqat E2E/yuklama testi uchun; production'da 1 |
| `MATCH_WEIGHTS` / `MATCH_MIN_SCORE` / `MATCH_EMAIL_SCORE` | standart / 50 / 70 | standart | T9–T11 |
| `CLAIM_REVIEW_TTL` / `CLAIM_ANSWER_TTL` | 336h / 168h | standart | T17 |
| `PAYMENTS_MODE` | `disabled` | `disabled` | `sandbox` — test kartalari; `live` — haqiqiy pul (faqat production, pastdagi barcha Payme qiymatlari bilan) |
| `PAYME_MERCHANT_ID` / `PAYME_KEY` / `PAYME_CHECKOUT_URL` / `PAYME_ACCOUNT_FIELD` | — / — / rejimga qarab / `order_id` | to'lov yoqilganda | Checkout: sandbox'da `checkout.test.paycom.uz`, live'da faqat `https://checkout.paycom.uz` |
| `PAYME_FISCAL_IKPU` / `PAYME_FISCAL_PACKAGE_CODE` / `PAYME_FISCAL_VAT_PERCENT` / `PAYME_FISCAL_TITLE` | — | live'da | Fiskal chek qatori (IKPU 17 raqam, qadoq kodi, QQS %); buxgalterdan. Sandbox'da ixtiyoriy |
| `PAYME_ALLOWED_IPS` | bo'sh (hamma) | to'lov yoqilganda | Payme callback manzillari (IP/CIDR, vergul bilan). Production'da to'lov yoqilsa majburiy; Payme'dan rasman oling |

Zaxira workflow secretlari (GitHub Actions): [BACKUP_AND_RECOVERY.md](operations/BACKUP_AND_RECOVERY.md).
Frontend build: `VITE_API_URL` Dockerfile'da bo'sh (bitta origin). Alohida domen'da API bo'lsa to'liq URL
beriladi.
