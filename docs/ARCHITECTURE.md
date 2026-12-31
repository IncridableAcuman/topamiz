# TOPAMIZ arxitekturasi

## Umumiy ko'rinish

```
Brauzer (React SPA) ──HTTPS/JSON──► Go API (Chi) ──► PostgreSQL (LISTEN/NOTIFY → WebSocket)
                     ◄──WebSocket──              ├─► Redis (cache, rate limit, sessiyalar)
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
    imaging/          image validation, EXIF orientation, re-encode to variants (strips EXIF/GPS)
    i18n/             Accept-Language → uz/ru/en; xato xabarlari tarjimasi (katalog testi har
                      bir xabar tarjima qilinganini AST orqali tekshiradi)
    audit/            append-only audit_logs writer
    realtime/         WebSocket hub, pg_notify orqali hodisalar, qisqa muddatli ticket
    validate/         field validation (xabarlar i18n orqali tarjima qilinadi)
  identity/           register, login, refresh rotation, sessions, verify, reset
  users/              /me profile + avatar + locale, public profile, admin user control
  catalog/            kategoriyalar va viloyatlar (uz/ru/en nomlar, xotirada kesh)
  listings/           yo'qolgan/topilgan e'lonlar, rasmlar, imzolangan rasm havolalari
  matching/ claims/ rewards/ payments/ notifications/
  messaging/          yopiq chat va topshirish kodi (Phase 6); staff.go — shikoyatlar, nizo chati
  admin/              boshqaruv paneli: modullar statistikasi, audit jurnali, moslik sifati (o'z jadvali yo'q)
  reviews/ analytics/  ← keyingi bosqichlarda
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

## E'lonlar (Phase 2)

- Bitta `listings` moduli `kind = lost | found` bilan (ikki alohida modul o'rniga, T6).
- Holatlar: `active` → `closed` (sabab bilan) → qayta `active`; `expired` hisoblanadi
  (`expires_at`, 60 kun), alohida holat emas; o'chirish — soft delete.
- E'lon berish uchun email tasdiqlangan bo'lishi kerak; kuniga 20 ta.
- `private_details` (IMEI, yashirin belgilar) faqat egasiga qaytadi — ommaviy DTO'da maydon yo'q.
- Rasmlar private S3'da; API qisqa muddatli HMAC-imzoli havola beradi
  (`/api/v1/listing-images/{id}/{full|thumb}?exp=&sig=`). O'chirilgan e'lon rasmlari darhol 404.
- Sezgir toifalar (hujjatlar, bank kartalari): topilgan buyum rasmlari faqat topgan
  insonga ko'rinadi (`images_hidden: true`), T5.
- Har bir holat o'zgarishi `audit_logs` ga yoziladi.

## Qidiruv (Phase 3)

- `listings.search_text`: nom, joy, tavsif, brend va rang "folded" holda (kichik harf, kirill → lotin,
  apostroflar olib tashlangan; `internal/platform/textnorm`). `private_details` hech qachon kirmaydi.
- Har so'z `ILIKE` bilan (GIN trigram indeks), `relevance` saralash `similarity()` bo'yicha.
- Filtrlar: tur, toifa, viloyat, sana oralig'i, rang (uz/ru/en yozilishlari bitta kanonik rangga), brend,
  saralash. `/listings/stats/regions` xarita uchun viloyat bo'yicha sonlar beradi.

## Matching (Phase 3, `internal/matching`)

```
listings.Create/Update/Reopen ──tx──▶ match_queue (outbox) ──▶ worker (SKIP LOCKED, retry)
      ──▶ Score(lost, found) har nomzod uchun ──▶ matches (≥ MATCH_MIN_SCORE) ──▶ notifications (+ email ≥ 70)
```

- Nomzodlar: qarama-qarshi tur, bir xil yoki yaqin toifa, sana oynasi (topilgan: yo'qotilgandan 1 kun
  oldin … 180 kun keyin), boshqa egasi, faol; ko'pi bilan 300 ta.
- `Score` sof funksiya: 8 omil, sozlanadigan og'irliklar, har omil uchun `{key, weight, points, verdict,
  lost, found, shared, km, days}` — UI shu ma'lumotdan tilga mos tushuntirish yasaydi.
- Matching e'lonlarni faqat `listings` servis interfeysi orqali o'qiydi (`MatchRecord`, `MatchCandidates`,
  `Views`, `OwnedIDs`); boshqa modul jadvaliga tegmaydi.
- Moslikni faqat ikki e'lon egalari ko'radi (boshqalarga 404). Har tomon faqat o'z `private_details` ini ko'radi.
- `status`: `suggested` (algoritm) / `confirmed` (egalik arizasi tasdiqlangach) / `rejected` (ariza rad etilgach).
  UI ularni aniq ajratadi: taklif — punktir chegara va "Algoritm taklifi", tasdiqlangan — yashil.
- Fikr: har tomon alohida `dismissed` / `reported` (sabab, izoh, ball `match_reports` ga, audit yozuvi).
- O'xshash e'lonlar (`/listings/{id}/similar`) — bir xil tur, ommaviy.

## Egalik arizalari va nizolar (Phase 4, `internal/claims`)

```
topuvchi: found e'lon + maxfiy savollar (≤5) ──▶ ega: claim-eligibility ──▶ ariza (javoblar + dalil, shifrlangan)
   ──▶ topuvchi ko'radi: javoblar ↔ o'z private_details ──▶ qo'shimcha savol (≤3 raund) / tasdiqlash / rad etish
   ──▶ tasdiqlansa: boshqa ochiq arizalar `other_approved` bilan rad, moslik `confirmed` ──▶ nizo (ixtiyoriy) ──▶ moderator
```

- Holatlar: `pending` → `info_requested` ↔ `pending` → `approved` | `rejected` | `cancelled` | `expired`.
  Bir e'longa faqat bitta `approved` (unique index), bir da'vogarga bitta ochiq ariza.
- Javoblar va dalil `secretbox` (AES-256-GCM, `DATA_ENCRYPTION_KEY`) bilan shifrlanadi; additional data
  ariza ID va maydonga bog'langan — shifrlangan qiymatni boshqa arizaga ko'chirib bo'lmaydi.
- Ko'rinish rolga qarab: da'vogar — o'z javoblari, xavf belgilarisiz; topuvchi — javoblar, o'z maxfiy
  belgilari, xavf belgilari; boshqalar — 404. Moderator ko'rishi `claim.viewed_by_staff` audit yozuvi bilan.
- Xavf belgilari (`new_account`, `many_rejections`, `many_claims`, `no_lost_listing`, `weak_match`,
  `busy_listing`) faqat ogohlantirish; avtomatik qaror qabul qilinmaydi.
- Cheklovlar: o'z e'loniga ariza yo'q; bitta e'longa 2 urinish; 7 kunda 5 ariza; 30 kunda 5 rad etilish → blok.
- Muddatlar: ko'rib chiqish `CLAIM_REVIEW_TTL` (14 kun), javob `CLAIM_ANSWER_TTL` (7 kun); soatlik job
  `Expire` qiladi. E'lon yopilsa/o'chirilsa ochiq arizalar `listing_closed` bilan rad etiladi (listings `ClosedHook`).
- Har bir harakat `claim_events` ga (tarix, moderator ismi ko'rsatilmaydi) va audit jurnaliga yoziladi.
- Nizolar: faqat qaror qilingan arizaga, bittadan ochiq; tavsifni faqat ochgan tomon va moderator ko'radi.
  Moderator: `investigate` → `resolve` (`upheld` / `overturned` — qaror teskari / `dismissed`), ikki tomon xabardor.

## Mukofot va to'lov (Phase 5, `internal/rewards`, `internal/payments`)

```
tasdiqlangan ariza ──▶ ega taklif ──▶ topuvchi qarshi taklif ⇄ (≤10 raund) ──▶ qabul (komissiya qotiriladi) ──▶ to'lov
                  └──▶ topuvchi "bepul qaytaraman" (free)          ega bekor qiladi (cancelled) ◀──┘
to'lov: POST /claims/{id}/reward/payments ──▶ Payme checkout ──▶ Payme JSON-RPC callback ──▶ Ledger.Paid
```

- Kelishuv holatlari: `negotiating` → `agreed` → `paid` | `free` | `cancelled` | `refunded`. Summa butun so'm,
  1 000 – 50 000 000 so'm; `amount = commission + finder_amount`. Komissiya `platform_settings.reward.commission_bps`
  (standart 1000 = 10%, admin o'zgartiradi, audit), kelishuv paytida qotiriladi, yaxlitlash half-up.
- `payments.Provider` (checkout URL) va `payments.Ledger` (Payable/Paid/Cancelled/Refunded) — provayder adapteri
  modul jadvallariga tegmaydi. Payme adapteri (`internal/payments/payme`): Basic auth (constant-time), har chaqiriq
  bitta tranzaksiyada, Payme ID bo'yicha idempotent, 12 soat timeout (reason 4). To'lov muvaffaqiyati faqat
  `PerformTransaction` dan — frontend faqat holatni so'raydi.
- To'langach: `payout_status = pending_payout` (D6 — pul harakati simulyatsiya qilinmaydi). Nizo ochilsa `on_hold`,
  yopilsa qaytadi. Ariza teskari qilinsa: to'lanmagan kelishuv bekor, to'langani `refund_requested`.
  Refund: xodim Payme kabinetida qaytaradi, Payme `CancelTransaction` (state -2) → `refunded`.
- `PAYMENTS_MODE`: `disabled` (standart; UI "to'lov yoqilmagan" deydi) yoki `sandbox` (`PAYME_*` majburiy,
  production checkout URL rad etiladi). `live` hali rad etiladi.
- Karta/telefon himoyasi (`platform/contactguard`, D7): Luhn-valid 16–19 raqamli karta (ma'lum IIN prefiksi bilan)
  va +998/operator kodli telefonlar e'lon, ariza, izoh va nizo matnlarida 422 bilan rad etiladi; maxfiy javoblarda
  faqat karta (IMEI kabi raqamlar ruxsat).

## Yopiq chat va topshirish (Phase 6, `internal/messaging`)

```
ariza tasdiqlandi ──hook──▶ conversations (open) + tizim xabari "chat.opened"
   ega ⇄ topuvchi: matn xabarlari (karta/telefon rad etiladi) ──▶ o'qilganlik belgisi
ega: kod oladi (6 raqam, 72 soat) ──▶ uchrashuvda aytadi ──▶ topuvchi kiritadi (handed_over)
   ──▶ ega "Buyumni oldim" (completed) ──▶ e'lonlar "returned" bilan yopiladi
tasdiq bekor qilindi (nizo) ──hook──▶ chat yopiladi (faqat o'qish), topshirish cancelled
```

- Claims modul `DecisionHook` ni bir nechta modulga beradi (`AddDecisionHook`): `ClaimApproved`, `ClaimReversed`,
  `DisputeOpened/Closed` — rewards va messaging shu orqali tinglaydi, claims jadvaliga tegmaydi.
- Suhbatni faqat ikki tomon ko'radi (boshqalarga 404); javobda boshqa tomon faqat ommaviy profil sifatida
  (kontakt yo'q). Xabar 1–2000 belgi, `contactguard` karta/telefonni rad etadi (422, D7), 20/daqiqa va 400/kun.
  `client_id` takroriy yuborishni idempotent qiladi. Tizim xabarlari (`kind = system`) kalit sifatida saqlanadi,
  UI tarjima qiladi; ular o'qilmaganlar soniga kirmaydi.
- O'qilganlik: har tomonning `*_read_id` belgisi faqat oldinga va oxirgi xabardan oshmaydi. Bildirishnoma `message.new`
  faqat o'qilmagan xabarlar seriyasining birinchisiga (spam bo'lmasligi uchun).
- Shikoyat: faqat ikkinchi tomonning matn xabariga, bittadan; `message_reports` + audit. Ko'rib chiqish UI — Phase 7.
- Topshirish kodi `secretbox` bilan shifrlanadi (additional data = handover ID), faqat egaga ko'rsatiladi; 5 xato →
  bloklanadi, egasiga xabar boradi, yangi kod urinishlarni tiklaydi (kuniga 10 ta kod). Kelishilgan-u to'lanmagan yoki
  muhokamadagi mukofot bo'lsa topshirish bloklanadi (`handover_reward_unsettled`) — topuvchini himoya qiladi.
  Har qadam audit qilinadi (`handover.code_issued/code_failed/handed_over/completed/cancelled`).

## Real vaqt (`platform/realtime`)

```
tx: ... + pg_notify('topamiz_events', {to, type, data}) ──commit──▶ har API nusxasidagi LISTEN ulanishi
   ──▶ Hub ──▶ shu foydalanuvchining WebSocket'lari ──▶ brauzer so'rovlarni qayta oladi (REST)
```

- Hodisa tranzaksiya ichida yoziladi: rollback bo'lsa hech narsa yuborilmaydi, commit bo'lsa barcha nusxalarga yetadi
  (Redis pub/sub shart emas). Hodisa faqat ishora (`message.new {conversation_id, message_id}`) — matn yoki maxfiy
  ma'lumot yo'q; ma'lumot REST orqali kirish huquqi qayta tekshirilib olinadi.
- Ulanish: `POST /realtime/ticket` (Bearer) → 30 soniyalik HMAC ticket → `GET /realtime?ticket=`. JWT URL'ga tushmaydi.
  Origin CORS ro'yxati bo'yicha, sessiya ulanishda va har 2 daqiqada tekshiriladi (logout/blok → 1008), ping 25 s,
  foydalanuvchiga 8 ta ulanish, sekin mijoz uziladi. LISTEN uzilsa backoff bilan qayta ulanadi va mijozlarga `resync`.
- WebSocket yo'li 30 soniyalik so'rov timeout'idan tashqarida; server read/write deadline'lari hijack'dan oldin tozalanadi.
- Frontend: `useRealtime` (RootLayout) qayta ulanishda eksponensial backoff, `resync` da hamma narsani qayta oladi;
  ulanish bor paytda bildirishnoma va o'qilmagan xabar polling'i to'xtaydi.

## Moderatsiya va admin panel (Phase 7)

```
foydalanuvchi: "Shikoyat qilish" ──▶ listing_reports (bittadan) ──▶ /admin/reports navbati
moderator: olib tashlash (sabab + izoh) ──▶ status=removed, shikoyatlar actioned, ochiq arizalar rad,
           egaga bildirishnoma; ega sababni e'lon sahifasida ko'radi ──▶ qayta tiklash mumkin
xabar shikoyati ──▶ 10 ta oldingi + 5 ta keyingi xabar (audit) ──▶ actioned / dismissed
nizo ochilgan ariza ──▶ butun chat (tugma bosilganda, audit)
```

- E'lon moderatsiyasi `listings` modulida (`moderation.go`): moderator ko'rinishi rasmlarni ko'rsatadi,
  lekin **maxfiy tekshiruv ma'lumotlarini hech qachon** (nizo tekshiruvidagi `viewInvestigate` dan farqli).
  Olib tashlash `ClosedHook` orqali ochiq arizalarni yopadi, tiklash matching'ni qayta ishga tushiradi.
- Chatga xodim kirishi ikki darajali (T28): shikoyat konteksti (16 ta xabar) yoki nizo bo'lsa butun chat.
  Har bir ochilish `conversation.viewed_by_staff` (scope bilan) audit qilinadi; topshirish kodi hech qachon ko'rsatilmaydi.
  Shikoyatni ko'rib chiqish faqat natijani yozadi; jazo (to'xtatish/blok) foydalanuvchilar bo'limi orqali.
- Turib qolgan topshirish: ega 24 soatda bir marta eslatma oladi (soatlik ish, `FOR UPDATE SKIP LOCKED`),
  48 soatdan keyin xodimlar ro'yxatida ko'rinadi. Xodim yakunlay olmaydi (qoida 10).
- `internal/admin` hech qanday jadvalga ega emas: har modulning `Stats()` metodini parallel chaqiradi
  (`errgroup`), audit jurnalini `audit.Recorder.List` (prefiks filtri, `LIKE` belgilar ekranlanadi, keyset sahifalash)
  orqali o'qiydi. Audit jurnali faqat adminlarga (IP va user-agent bor); moderatorlar 403.
- Moslik sifati: ball oralig'i bo'yicha takliflar, tasdiqlangan arizaga aylanganlar va "xato" deb belgilanganlar —
  `MATCH_WEIGHTS` ni ma'lumotga qarab sozlash uchun.
- Frontend: `/admin` bo'limi umumiy tablar bilan (umumiy, shikoyatlar, nizolar, to'lovlar, foydalanuvchilar,
  audit — oxirgisi faqat admin). Foydalanuvchi menyusida bitta "Boshqaruv paneli" bandi.

## Production readiness (Phase 8)

**Shifrlash (`platform/secretbox`).** AES-256-GCM key ring. v2 shifrmatn `0x02 | keyID | nonce | ct`, eski v1
(`0x01 | nonce | ct`) 1-kalit bilan ochiladi. Associated data shifrmatnni qatorga bog'laydi: e'lon uchun
`listing-private:<id>`, shuningdek ariza dalili, javoblari va topshirish kodi. Ochilmasa xato "baland ovozda"
qaytadi va logga faqat ID va key_id yoziladi. `internal/rekey` + `topamizctl rotate-keys` barcha
shifrmatnlarni faol kalit bilan qayta shifrlaydi: keyset batch, round-trip tekshiruvi va compare-and-set.

**Bitta origin (`platform/webapp`).** `PUBLIC_DIR` berilsa API jarayoni SPA'ni ham beradi: hash'langan assetlar
`immutable`, `index.html` `no-cache`, inline-script hash'i bilan CSP. `/api/*` va GET bo'lmagan so'rovlar SPA'ga
tushmaydi (JSON 404). Root `Dockerfile`: node → web build (`VITE_API_URL=""`), golang → `api` + `topamizctl`,
distroless nonroot.

**Proksi va IP (`httpx.TrustedProxy`).** Mijoz IP'si `X-Forwarded-For`ning o'ng tomonidan `TRUSTED_PROXY_HOPS`
bo'yicha yoki bitta `CLIENT_IP_HEADER` dan olinadi. Rate limit, login bloki (email+IP) va audit shu IP'ni
ishlatadi.

**Tranzaksiya ichida o'qish.** Qator qulfi ushlab turilgan paytda ikkinchi pool ulanishi orqali o'qish
taqiqlangan, aks holda konkurent so'rovlar pool'ni deadlock qiladi. Modullar `…Tx(ctx, q, …)` variantlarini
beradi (`claims.PartiesTx`, `listings.MatchRecordTx`, `claims.LockApproved`).

**Hisobni o'chirish (`identity.AccountHook`).** `identity.DeleteAccount` bitta tranzaksiyada har modulning
hook'ini chaqiradi. Claims, messaging va rewards ochiq ish bo'lsa rad etadi; listings e'lonlarni va maxfiy
belgilarni tozalaydi; users avatar faylini commit'dan keyin o'chiradi. So'ng `users` qatori anonimlashtiriladi
(`status = 'deleted'`). Modullar bir-birining jadvaliga tegmaydi: har biri o'z so'rovi bilan, berilgan `q` orqali.

**Moderatsiya qo'shimchalari.** `listings/appeals.go` (e'tiroz, boshqa moderator hal qiladi), `listings/policy.go`
(taqiqlangan buyumlar regex'i → `FlagListing`, `reporter_id` NULL bo'lgan tizim shikoyati),
`platform/contactguard.FindExternal` (havola, @handle, email → `messages.contact_flag` + `contact_detected`
shikoyati), navbat vaznli `priority` bo'yicha.

**Operatsiyalar.** `GET /api/v1/admin/system` (faqat admin): runtime, DB pool va matching navbati.
`cmd/loadtest`: yuklama vositasi. `deploy/backup/*`: shifrlangan zaxira, alohida bazaga tiklash testi, media
nusxasi. Batafsil: `docs/DEPLOYMENT.md`, `docs/operations/*`, `docs/security/*`.

## Bildirishnomalar (`internal/notifications`)

- `notifications` jadvali (`kind`, `data` jsonb, `read_at`): `match.new`, `claim.*`, `dispute.*`, `reward.*`, `payment.*`,
  `message.new`, `handover.*` (shu jumladan `handover.reminder`), `listing.removed`, `listing.restored`.
- Yangi bildirishnoma o'sha tranzaksiyada `notification.new` hodisasini yuboradi; polling (60 s) faqat ulanish yo'qda.

## Tillar

- UI: uz (lotin, asosiy), ru, en — `src/i18n/locales/*.ts`, kalitlar TypeScript orqali tekshiriladi.
- API `Accept-Language` bo'yicha xato xabarlarini tarjima qiladi; katalog nomlari uchala tilda keladi.
- Foydalanuvchi tanlagan til `users.locale` ga saqlanadi (`PUT /me/locale`), emaillar shu tilda.

## Frontend (`frontend/`)

```
src/
  app/                providers (TanStack Query, Toaster), routes
  components/ui/      shadcn/ui (Base UI asosida)
  components/layout/  header, footer, root layout
  components/listings kartalar, badge'lar, galereya, forma maydonlari, rasm tanlagich
  features/<modul>/   har modulning API hook'lari (useQuery/useMutation)
  pages/              sahifalar
  lib/api.ts          fetch client: base URL, credentials, timeout, ApiError,
                      401 → bitta umumiy refresh → qayta so'rov
  features/auth/      store (zustand), session (refresh/bootstrap), hooks, guards, schemas
  features/catalog/   kategoriya/viloyat hook'lari, ikonkalar
  features/listings/  API, hook'lar, Zod sxemasi, holat yordamchilari
  features/theme/     light / dark / system (next-themes)
  i18n/               i18next, uz/ru/en lug'atlari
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
| Yuklama | `cmd/loadtest` (bir martalik baza) | `cd backend && go run ./cmd/loadtest -base …` |
| Production image | Docker | `docker build -t topamiz .` |
