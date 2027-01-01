# Bosqichlar

| Bosqich | Mazmuni | Holat |
|---------|---------|-------|
| Phase 0 | Foundation: Go API, React, Postgres, Redis, Docker, CI, landing | ✅ Bajarildi |
| Phase 1 | Auth & users: register, login, refresh rotation, email verify, reset, RBAC | ✅ Bajarildi |
| Phase 2 | Lost & Found e'lonlari, kategoriyalar, rasmlar, hududlar; 3 til (uz/ru/en), light/dark/system | ✅ Bajarildi |
| Phase 3 | Qidiruv va matching engine (tushuntiriladigan ball), bildirishnomalar | ✅ Bajarildi |
| Phase 4 | Claims va egalikni tasdiqlash, dispute | ✅ Bajarildi |
| Phase 5 | Mukofot kelishuvi va to'lov: Payme sandbox, 10% komissiya, refund, karta raqami himoyasi | ✅ Bajarildi (sandbox) |
| Phase 6 | Yopiq chat (WebSocket) va topshirish kodi | ✅ Bajarildi |
| Phase 7 | Admin panel va moderatsiya | ✅ Bajarildi |
| Phase 8 | Production readiness: shifrlash, xavfsizlik auditi, Render/Neon deploy, zaxira, yuklama testi, monitoring, moderatsiya, hisobni o'chirish | ✅ Kod bajarildi — tashqi bog'liqliklar kutilmoqda (pastda) |

MVP tamoyili: avval e'lon → qidiruv → moslik → egalik tasdig'i → chat → qaytarish zanjiri;
to'lov majburiy emas (D3).

## Phase 1 dan qolganlar

- Telefon raqamini SMS bilan tasdiqlash — SMS provayderi qarori kerak (D-pending).
- ~~Admin foydalanuvchilar UI~~ — Phase 7 da bajarildi.
- JS bundle vendor chunk'larga bo'linishi — Phase 8.

## Phase 2 dan qolganlar

- ~~To'liq matnli qidiruv, lotin↔kirill~~ — Phase 3 da bajarildi (folded `search_text` + trigram).
- ~~E'lonlarni moderatsiya qilish (shikoyat, `removed` holati UI)~~ — Phase 7 da bajarildi.
- Muddati tugashidan oldin eslatma emaili — Notifications moduli bilan.
- Rasmlar tartibini o'zgartirish (drag & drop) — keyinroq.

## Phase 3 dan qolganlar

- Tumanlar va aniq nuqta (lat/lng) — hozir masofa viloyat markazlari bo'yicha. Joyni xaritada
  belgilash: Leaflet + OSM tasdiqlandi (DECISIONS D8), Phase 5 bilan birga yoki alohida.
- ~~`confirmed` moslik holati~~ — Phase 4 da: ariza tasdiqlanganda o'rnatiladi.
- ~~Bildirishnomalar real vaqtda (WebSocket)~~ — Phase 6 da bajarildi.
- ~~Og'irliklarni `match_reports` asosida sozlash uchun admin hisobot~~ — Phase 7 da bajarildi (moslik sifati).
- Rasm o'xshashligi (ixtiyoriy yordamchi omil, asosiy emas) — keyinroq.
- Kirill o'zbekcha va lotin imlo xatolariga chidamlilik (fonetik moslash) — keyinroq.

## Phase 4 dan qolganlar

- ~~Tasdiqlangandan keyin: yopiq chat va topshirish kodi~~ — Phase 6 da bajarildi.
- E'lonning `private_details` maydonini ham shifrlash (hozir faqat ariza javoblari va dalil shifrlangan) —
  alohida migratsiya va kalit aylantirish bilan, Phase 8 dan oldin (DECISIONS T16).
- Shifrlash kalitini aylantirish (key rotation) — format versiya baytiga ega, aylantirish vositasi Phase 8 da.
- Dalil sifatida rasm/chek yuklash — keyinroq (hozir faqat matn).
- ~~Belgilangan arizalar va nizolar uchun admin panel~~ — Phase 7. Nizoni boshqa xodimga tayinlash (assignee) UI — keyinroq.
- Ariza muddati tugashidan oldin eslatma emaili — keyinroq.

## Phase 5 dan qolganlar

- **Haqiqiy pul** (`PAYMENTS_MODE=live`) — kod tayyor (D9: live checkout, IP allowlist, fiskal chek,
  `SetFiscalData`); yoqish Payme shartnomasi, production kalit, IKPU va yuridik tasdiqdan keyin konfiguratsiya orqali.
- **Payout** — topuvchi ulushi `pending_payout` da turadi; qonuniy model tasdiqlangach (D6, kutilayotgan qaror).
- ~~Fiskalizatsiya: `CheckPerformTransaction` javobida `detail` (IKPU, QQS)~~ — D9 da bajarildi; qiymatlar buxgalterdan.
- Click va Uzum adapterlari (`payments.Provider` interfeysi tayyor).
- To'lov paytida nizo ochilsa yangi to'lov avtomatik `on_hold` ga o'tmaydi (faqat mavjud `pending_payout`) — kichik holat.
- Minimal komissiya qarori (kutilayotgan qarorlar jadvalida).
- Leaflet + OSM xarita (D8) — hali amalga oshirilmagan; Phase 6 bilan yoki alohida.
- To'lov va mukofot email xabarnomalari — hozir faqat ilova ichida.
- ~~Karta/telefon himoyasi (D7) chatga ham qo'llanadi~~ — Phase 6 da bajarildi.

## Phase 6 dan qolganlar

- ~~Xabar shikoyatlarini ko'rib chiqish, nizo bo'yicha chatni moderator ko'rishi~~ — Phase 7 da bajarildi.
- ~~Ega tasdiqlamay qolgan topshirish: eslatma va xodim ro'yxati~~ — Phase 7 da bajarildi.
- Chatda rasm/fayl yuborish — keyinroq (private S3 va imzolangan havola bilan).
- Xabarlar uchun email/push xabarnoma (oflayn foydalanuvchiga) — hozir faqat ilova ichida.
- Payout'ni topshirish yakunlanishiga bog'lash — payout modeli tasdiqlangach (D6).
- ~~Chatda Telegram/email kabi boshqa kontaktlar~~ — Phase 8 da ogohlantirish + belgi (T34).
- Chat tarixini saqlash muddati — PO qarori kutilmoqda.
- Yozayotganini ko'rsatish (typing) va onlayn holati — ixtiyoriy, keyinroq.

## Phase 7 dan qolganlar

- ~~Olib tashlangan e'lon egasi uchun e'tiroz (apellyatsiya) oqimi~~ — Phase 8 da bajarildi.
- ~~Chatda boshqa kontaktlar uchun ogohlantirish va avtomatik belgi~~ — Phase 8 da bajarildi.
- Nizolarni xodimga tayinlash va "menga tayinlangan" filtri.
- Foydalanuvchiga ogohlantirish yuborish (to'xtatmasdan) — hozir faqat to'xtatish/blok.
- Statistika grafiklari (kunlik dinamika) va CSV eksport — hozircha faqat joriy sonlar.
- Audit jurnalini arxivlash/saqlash muddati — tavsiya DATA_RETENTION.md'da, PO/yurist qarori kutilmoqda.
- Moderatsiya harakatlari uchun email xabarnoma — hozir faqat ilova ichida.

## Phase 8 natijasi va ishga tushirishdan oldin qolganlar

Bajarildi (kod, test, hujjat): e'lon maxfiy belgilarini shifrlash va kalit rotatsiyasi; xavfsizlik auditi va
HIGH/MEDIUM tuzatishlar; Render Blueprint + production Docker image (bitta origin); bootstrap admin;
shifrlangan zaxira va tiklash testi; Payme callback deadlock tuzatildi; yuklama testi va xotira chegarasi;
`/api/v1/admin/system`; e'tirozlar, avtomatik belgilar, navbat ustuvorligi, info sahifalar; hisobni
anonimlashtirish orqali o'chirish. Hisobot: `docs/audits/PHASE_8_INITIAL_AUDIT.md`.

**Tashqi bog'liqliklar (bloklovchi):**

- Neon, R2/S3, SMTP va Render hisoblarini yaratish, secretlarni kiritish (`docs/DEPLOYMENT.md`).
- Birinchi production zaxirasi va tiklash testi, uptime monitor va log ogohlantirishlari.
- Yurist: shaxsiy ma'lumotlar lokalizatsiyasi (hosting AQShda), maxfiylik siyosati va shartlar matni (hozir qoralama),
  saqlash muddatlari.
- PO qarorlari: MEDIUM-1 (ro'yxatdan o'tishda email mavjudligi), MEDIUM-6 (moderatorning maxfiy javoblarga kirishi).

**Real pul uchun (alohida):** Payme shartnomasi, payout modeli (D6), fiskalizatsiya, Payme callback IP manzillari (allowlist kodi tayyor — `PAYME_ALLOWED_IPS`).

**Keyinroq:** saqlash muddatlari uchun tozalash ishlari (qaror bilan), ma'lumot eksporti, frontend xato
yig'ish, WebSocket ko'p ulanishli yuklama testi, Render+Neon'da qayta o'lchov, ~~admin "Tizim" sahifasi (UI)~~ — bajarildi.
