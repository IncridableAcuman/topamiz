# Phase 8: dastlabki audit va natijalar

Sana: 2026-12-31. Boshlang'ich nuqta: `76f6d66` (Phase 7 yakuni, origin/main).
Usul: kodni o'qish (backend + frontend), konfiguratsiya, migratsiyalar, testlar va deploy fayllari; alohida
faqat o'qiydigan xavfsizlik auditi (backend + frontend auth). Har bir topilma oxirida holati ko'rsatilgan.

Daraja: **CRITICAL**: production'ga chiqishni bloklaydi; **HIGH**: jiddiy xavf, tuzatish shart;
**MEDIUM**: aniq xavf, cheklangan ta'sir; **LOW**: mustahkamlash; **INFO**: kuzatuv yoki siyosat savoli.

## 1. Production tayyorgarligi bo'yicha bo'shliqlar

| # | Daraja | Topilma | Holat |
|---|---|---|---|
| P1 | CRITICAL | E'lonning `private_details` (IMEI, maxfiy belgilar) bazada ochiq matnda (T16). Zaxira nusxa yoki SQL kirish ularni ochadi | ✅ AES-256-GCM, versiyalangan key ring, eski yozuvlar tekshirilgan holda ko'chiriladi (`b39e78a`), `rotate-keys` (`4142a7d`). ENCRYPTION.md |
| P2 | CRITICAL | Production deploy konfiguratsiyasi yo'q (Neon/Render) | ✅ `render.yaml`, root `Dockerfile`, bitta origin (SPA + API + WS) (`4c8bc18`, `b946c5a`). DEPLOYMENT.md |
| P3 | CRITICAL | Zaxira nusxa va tiklash jarayoni yo'q | ✅ Shifrlangan `pg_dump`, alohida bazaga tiklash testi, media nusxasi, kunlik workflow (`4062dbc`). Haqiqiy lokal tiklash testi o'tkazildi. BACKUP_AND_RECOVERY.md. ⚠️ Production'da secretlar berilgandan keyin birinchi tiklash testi kerak |
| P4 | HIGH | Production'da kalitsiz ishga tushish mumkin edi (kalit `JWT_SECRET`dan hosil qilinardi) | ✅ Production `DATA_ENCRYPTION_KEY(S)`siz ishga tushmaydi |
| P5 | HIGH | Production config TLS'ni majburlamaydi (DB `sslmode`, S3, `APP_BASE_URL`) | ✅ Barchasi tekshiriladi; Neon `-pooler` URL rad etiladi (LISTEN/NOTIFY ishlamaydi) |
| P6 | HIGH | Birinchi admin faqat CLI orqali (`make admin`), Render'da shell qulay emas | ✅ `BOOTSTRAP_ADMIN_EMAILS`: faqat email tasdiqlangandan keyin, audit bilan |
| P7 | HIGH | **Ish paytida topildi:** bir vaqtdagi Payme callback'lari connection pool'ni deadlock qilardi: 30 s osilish, Payme'ga "System error" | ✅ `99d976e`; yana 2 ta shunday joy tuzatildi; konkurent test qo'shildi |
| P8 | HIGH | **Yuklama testida topildi:** 30 ta bir vaqtdagi login 512 MB instance xotirasini to'ldiradi (Argon2id 64 MiB/hash) | ✅ `ARGON2_MAX_CONCURRENT`, `GOMEMLIMIT` (`8c67ec5`). PERFORMANCE.md |
| P9 | MEDIUM | Monitoring yo'q: faqat `/readyz` va so'rov logi | ✅ qisman: `/api/v1/admin/system`, ogohlantirish qoidalari MONITORING.md'da. ⚠️ Tashqi uptime/log xizmati hali ulanmagan |
| P10 | MEDIUM | Moderatsiya: e'tiroz (apellyatsiya), shikoyat ustuvorligi, taqiqlangan buyumlar siyosati yo'q | ✅ `9969254` |
| P11 | MEDIUM | Chatda Telegram, email va havolalar nazoratsiz | ✅ Ogohlantirish + moderatorga avtomatik belgi (variant c). Karta va telefon avvalgidek rad etiladi (D7) |
| P12 | MEDIUM | Hisobni o'chirish yo'q; saqlash muddatlari aniqlanmagan | ✅ Anonimlashtirish orqali o'chirish (`ceea0bf`). ⚠️ Muddatlar PO va yurist qarorini kutmoqda. DATA_RETENTION.md |
| P13 | MEDIUM | Footer'dagi `/terms`, `/privacy`, `/safety`, `/contact` 404 qaytarardi | ✅ Sahifalar qo'shildi. ⚠️ Shartlar va maxfiylik matni **qoralama**, yurist ko'rib chiqishi kerak |
| P14 | LOW | Yuklama sinovi vositasi va o'lchovlar yo'q | ✅ `cmd/loadtest`, PERFORMANCE.md |
| P15 | INFO | Real pul: Payme shartnomasi va payout modeli tasdiqlanmagan (D4–D6) | ⏳ Kod `live` rejimni rad etadi. PAYMENT_PRODUCTION_READINESS.md |

## 2. Xavfsizlik auditi

| # | Daraja | Topilma | Holat |
|---|---|---|---|
| HIGH-1 | HIGH | Moderator o'zi tomon bo'lgan nizoni hal qila olardi (o'z arizasini `overturned` qilib, chat, kod va mukofotga yo'l ochish). Xuddi shunday chat shikoyati, refund va e'lon olib tashlash/tiklashda | ✅ `5855f5d`: `auth.ErrOwnCase` guard'lari; e'tirozni olib tashlagan moderator emas, boshqasi hal qiladi. Test: `TestStaffCannotDecideOwnCase` |
| HIGH-2 | HIGH | `TRUST_PROXY=true` da chi `RealIP` mijoz yuborgan `True-Client-IP`/`X-Real-IP`ga ishonardi: barcha IP limitlarini aylanib o'tish va audit IP'larini soxtalashtirish mumkin edi | ✅ `httpx.TrustedProxy`: `X-Forwarded-For`ning ishonchli uchidan `TRUSTED_PROXY_HOPS` bo'yicha, yoki `CLIENT_IP_HEADER`. Test: `TestLoginLockoutIsPerClientIP` |
| MEDIUM-1 | MEDIUM | Ro'yxatdan o'tish email mavjudligini ochadi (201 / 202) | ⏳ Avvalgi mahsulot qarori (T4). Variantlar DECISIONS'da, **PO savoli** |
| MEDIUM-2 | MEDIUM | Har kim istalgan hisobni email bo'yicha bloklab qo'ya olardi (5 xato / 15 daqiqa) | ✅ Blok email+IP bo'yicha; email uchun umumiy chegara 10 baravar yuqori |
| MEDIUM-3 | MEDIUM | Redis ishlamasa rate limit va login bloki o'chib qolardi | ✅ Login va qat'iy limitlar yopiq holatda ishlaydi (503 `auth_unavailable`) |
| MEDIUM-4 | MEDIUM | Rasm yuklash xotirani tugatishi mumkin edi (40 MP, cheklanmagan parallel decode) | ✅ 24 MP, 2 ta parallel decode |
| MEDIUM-5 | MEDIUM | Payme callback faqat Basic auth bilan himoyalangan: IP allowlist va muvaffaqiyatsiz urinishlar limiti yo'q | ✅ `PAYME_ALLOWED_IPS`: ro'yxatda bo'lmagan manzil body o'qilmasdan rad etiladi (-32504); Basic auth ham body'dan oldin tekshiriladi; production'da to'lov yoqilsa majburiy. IP proksi ortida ishonchli hop'dan olinadi (soxta `X-Forwarded-For`/`X-Real-IP` test qilingan). Muvaffaqiyatsiz urinishlar limiti qo'shilmadi — allowlist begona manzillarni arzon rad etadi |
| MEDIUM-6 | MEDIUM | Moderatorlar har qanday nizoli arizaning maxfiy javoblari va dalilini ko'radi (audit qilinadi) | ⏳ Siyosat savoli: faqat admin yoki tayinlangan tekshiruvchimi? **PO savoli** |
| LOW-1 | LOW | Imzolangan rasm havolalari 6–12 soat amal qiladi va olib tashlangan e'lon rasmlarini ham ochadi | Qabul qilindi: ega va xodim e'tiroz/tekshiruv uchun ko'rishi kerak. Havola tomoshabin bilan bog'lanmagan |
| LOW-2 | LOW | HSTS yo'q; SPA uchun CSP yo'q | ✅ Production'da HSTS; SPA hash'langan CSP, `frame-ancestors 'none'` bilan |
| LOW-3 | LOW | Login parol uzunligini baytda, ro'yxatdan o'tish belgida sanardi | ✅ Ikkalasi ham belgida |
| LOW-4 | LOW | Topshirish va mukofot tekshiruvi tranzaksiyadan tashqarida edi | ✅ `claims.LockApproved` tranzaksiya ichida |
| LOW-5 | LOW | `JWT_SECRET` media imzosi va WS ticket uchun ham ildiz (HKDF bilan ajratilgan) | ✅ Alohida `MEDIA_SIGNING_KEY`: production'da majburiy va `JWT_SECRET`dan farqli bo'lishi shart; Render uni o'zi yaratadi |
| LOW-6 | LOW | Audit filtridagi LIKE wildcard'lar ekranlanmagan (faqat admin) | ✅ `audit.go` da `\`, `%`, `_` ekranlanadi (`72d7a3a`); admin foydalanuvchi qidiruvi ham |
| INFO | INFO | WS ticket 30 s ichida takror ishlatilishi mumkin (sessiya har 2 daqiqada tekshiriladi); WS ulanish limiti instance bo'yicha; logger redaktsiya ro'yxatida `answer`/`proof` yo'q (hozir loglanmaydi); moderatorlar foydalanuvchi emailini ko'radi; Payme `CreateTransaction` replay summani qayta solishtirmaydi (summa yaratilishda qotadi) | Qayd etildi |

**Tekshirildi va to'g'ri deb topildi:** Argon2id parametrlari va dummy verify; JWT (HS256 pinned, iss/aud/exp,
rol har so'rovda bazadan olinadi); har so'rovda sessiya va foydalanuvchi holati tekshiriladi; refresh token
xeshlanadi va poyga holatida ham xavfsiz aylantiriladi, qayta ishlatish sessiyani bekor qiladi; bir martalik
tokenlar; cookie (HttpOnly, SameSite=Strict, Secure); CORS; IDOR topilmadi (e'lonlar, arizalar, nizolar, chat,
topshirish, to'lovlar); maxfiy ma'lumot ommaviy javoblarda yo'q; karta va telefon raqami chatda rad etiladi.

## 3. Ochiq qolganlar (gate uchun)

- Production infratuzilmasi hali yaratilmagan: Neon, R2/S3, SMTP, Render. Birinchi deploydan keyingi tiklash
  testi va uptime monitor.
- Huquqiy: shaxsiy ma'lumotlar lokalizatsiyasi, maxfiylik siyosati va shartlar, saqlash muddatlari.
- To'lov: Payme shartnomasi, payout modeli, Payme callback IP manzillari (qiymat).
- PO savollari: MEDIUM-1, MEDIUM-6, chat saqlash muddati.
