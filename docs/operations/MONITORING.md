# Monitoring va ogohlantirishlar

Maqsad: muammoni foydalanuvchi xabar berishidan oldin bilish, shu bilan birga loglarga shaxsiy ma'lumot
yozmaslik.

## Mavjud signallar (kodda)

| Signal | Qayerda | Nima ko'rsatadi |
|---|---|---|
| `GET /healthz` | ochiq | Jarayon tirik (har doim 200) |
| `GET /readyz` | ochiq | Postgres, Redis va S3 tekshiruvi. Biri ishlamasa 503 va `checks` ichida `unavailable`. Ichki xato matni chiqmaydi |
| `GET /api/v1/admin/system` | faqat admin | Versiya, uptime, goroutine, heap; DB pool (max/total/acquired/idle, **wait_count**, wait vaqti, ping); matching navbati (pending, retrying, eng eski yozuv yoshi). Shaxsiy ma'lumot yo'q |
| `GET /api/v1/admin/dashboard` | xodim | Ish yuki: shikoyatlar, e'tirozlar, nizolar, turib qolgan topshirishlar, to'lov holatlari |
| So'rov logi | stdout, JSON | Har bir so'rov uchun bitta qator: `request_id`, method, path (**query string'siz**), status, bytes, duration. 5xx `level=ERROR` bilan |
| Xato loglari | stdout, JSON | Quyidagi jadval |

Loglar `slog` orqali JSON formatda yoziladi. `password`, `token`, `secret`, `authorization`, `cookie`, `phone`,
`verification_answer`, `card`, `api_key` kalitli atributlar avtomatik `[REDACTED]` qilinadi
(`internal/platform/logger`). Query string loglanmaydi, chunki tasdiqlash havolalarida token bor. Maxfiy
belgilar va ariza javoblari hech qachon loglanmaydi: shifrlash xatosida faqat `listing_id` va `key_id` yoziladi.
Email manzili ataylab redaktsiya qilinmaydi (Phase 1 qarori, `logger_test`). Hozir kod uni hech qayerda
loglamaydi.

## Ogohlantirish beradigan log xabarlari

| Xabar (`msg`) | Jiddiylik | Ma'nosi / harakat |
|---|---|---|
| `panic recovered` | **Yuqori** | Kodda xato. Stack tracega qarang, `request_id` bilan foydalanuvchi so'rovini toping |
| `unhandled error` | Yuqori | 500 qaytgan kutilmagan xato |
| `payme: callback failed`, `payme: transaction failed` | **Yuqori** | To'lov callback'i bajarilmadi. Payme qayta yuboradi, lekin takrorlansa darhol tekshiring |
| `listing private details do not decrypt (wrong or missing key?)` | **Kritik** | Shifrlash kaliti noto'g'ri yoki yo'qolgan. `DATA_ENCRYPTION_KEY(S)`ni tekshiring, kalit almashtirmang |
| `audit write failed` | Yuqori | Audit yozuvi yozilmadi (qoida 9) |
| `dependency not ready` | Yuqori | `/readyz` 503 (DB, Redis yoki S3) |
| `rate limiter unavailable`, `login failure counter unavailable`, `email limiter unavailable` | O'rta | Redis ishlamayapti. Login va qat'iy limitli endpointlar **yopiq holatda ishlaydi** (503) |
| `realtime: listener stopped, retrying` | O'rta | LISTEN ulanishi uzildi. Pooler URL ishlatilgan bo'lishi mumkin |
| `email send failed` | O'rta | SMTP ishlamayapti: tasdiqlash va parol tiklash xatlari bormaydi |
| `matching: listing failed`, `matching: drain failed` | Past–O'rta | Matching qayta urinadi (5 marta) |
| `claim expiry failed`, `handover reminders failed`, `auth cleanup failed` | Past | Soatlik fon ishi bajarilmadi |
| `bootstrap admins failed` | Past | Startup'da admin tayinlash bajarilmadi |

## Tavsiya etilgan sozlash (production)

Hozir repoda tashqi monitoring xizmati **ulanmagan**. Uni ishga tushirishdan oldin sozlash kerak:

1. **Uptime monitor** (masalan Better Stack, UptimeRobot yoki Render'ning o'zi): `https://topamiz.onrender.com/readyz`
   ni har 1 daqiqada tekshirsin, 2 marta ketma-ket 200 bo'lmasa xabar bersin (Telegram yoki email).
   Render health check (`healthCheckPath: /readyz`) muvaffaqiyatsiz deployni o'zi qaytaradi va instance'ni
   qayta ishga tushiradi, lekin xabar bermaydi.
2. **Log oqimi**: Render → Log Streams → syslog/HTTP qabul qiluvchi (Better Stack Logs, Grafana Loki,
   Axiom). Ogohlantirish qoidalari:
   - `level = "ERROR"` 5 daqiqada > 5 ta → xabar;
   - `msg = "panic recovered"` yoki `msg ~ "payme:"` yoki `msg ~ "do not decrypt"` → darhol xabar;
   - `status >= 500` ulushi 5 daqiqada > 2% → xabar;
   - `path = /api/v1/auth/login` va `status = 429` keskin o'ssa → brute-force urinishi.
3. **Neon**: Neon konsolida ulanishlar soni va saqlash hajmi uchun ogohlantirish. `wait_count`
   (`/admin/system`) tez o'sayotgan bo'lsa, pool yetishmayapti.
4. **Zaxira nusxa**: `.github/workflows/backup.yml` muvaffaqiyatsiz tugasa GitHub repo egasiga email yuboradi.
   Repo Settings → Notifications'da Actions xabarlari yoqilganini tekshiring.
5. **Haftalik tekshiruv** (admin): `/admin/system` da `matching.oldest_seconds` < 300, `db.wait_count` barqaror,
   `heap_mib` < 300; dashboard'da turib qolgan topshirish va eski `refund_requested` yo'qligi.

## Chegaralar (taxminiy, PERFORMANCE.md o'lchovlari asosida)

| Ko'rsatkich | Ogohlantirish | Kritik |
|---|---|---|
| `/readyz` | 2 marta ketma-ket xato | 5 daqiqa xato |
| p95 kechikish (so'rov logidan) | > 500 ms | > 2 s |
| 5xx ulushi | > 1% | > 5% |
| Instance xotirasi | > 420 MiB | OOM restart |
| `matching.oldest_seconds` | > 300 | > 3600 |
| `db.acquired_conns` | = `max_conns` uzoq vaqt | `wait_count` daqiqada +100 |
| `db.ping_ms` | > 50 | > 500 |
| matching navbati (`pending + retrying`) | > 100 | > 1000 |
| `heap_mib` | > 300 | > 420 |

`/admin/system` sahifasi (admin panel → "Tizim") har 15 soniyada yangilanadi va ogohlantirish chegarasidan
oshgan qiymatni qizil bilan ko'rsatadi. U yerda to'lov rejimi (`disabled`/`sandbox`/`live`), fiskal chek va
Payme IP allowlist holati ham ko'rinadi: live'ga o'tgandan keyin birinchi tekshiriladigan joy.

## Hali yo'q (keyingi qadamlar)

- Prometheus/OpenTelemetry metrikalari va trace. Hozircha log-asosli monitoring va `/admin/system` yetarli
  deb hisoblandi: bitta instance, ortiqcha infratuzilma yo'q.
- Frontend xatolarini yig'ish (masalan Sentry). Bu uchinchi tomonga ma'lumot yuborish demak, shuning uchun
  maxfiylik siyosatida ko'rsatish va PO qarori kerak.
