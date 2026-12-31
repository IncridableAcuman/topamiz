# Bosqichlar

| Bosqich | Mazmuni | Holat |
|---------|---------|-------|
| Phase 0 | Foundation: Go API, React, Postgres, Redis, Docker, CI, landing | ✅ Bajarildi |
| Phase 1 | Auth & users: register, login, refresh rotation, email verify, reset, RBAC | ✅ Bajarildi |
| Phase 2 | Lost & Found e'lonlari, kategoriyalar, rasmlar, hududlar; 3 til (uz/ru/en), light/dark/system | ✅ Bajarildi |
| Phase 3 | Qidiruv va matching engine (tushuntiriladigan ball), bildirishnomalar | ✅ Bajarildi |
| Phase 4 | Claims va egalikni tasdiqlash, dispute | ✅ Bajarildi |
| Phase 5 | Mukofot kelishuvi va to'lov (provayder adapteri) — PO qarori kerak | ⏳ Keyingi |
| Phase 6 | Yopiq chat (WebSocket) va topshirish kodi | |
| Phase 7 | Admin panel va moderatsiya | |
| Phase 8 | Production readiness | |

MVP tamoyili: avval e'lon → qidiruv → moslik → egalik tasdig'i → chat → qaytarish zanjiri;
to'lov majburiy emas (D3).

## Phase 1 dan qolganlar

- Telefon raqamini SMS bilan tasdiqlash — SMS provayderi qarori kerak (D-pending).
- Admin foydalanuvchilar UI — Phase 7 (API tayyor: `/api/v1/admin/users`).
- JS bundle vendor chunk'larga bo'linishi — Phase 8.

## Phase 2 dan qolganlar

- ~~To'liq matnli qidiruv, lotin↔kirill~~ — Phase 3 da bajarildi (folded `search_text` + trigram).
- E'lonlarni moderatsiya qilish (shikoyat, `removed` holati UI) — Phase 7.
- Muddati tugashidan oldin eslatma emaili — Notifications moduli bilan.
- Rasmlar tartibini o'zgartirish (drag & drop) — keyinroq.

## Phase 3 dan qolganlar

- Tumanlar va aniq nuqta (lat/lng) — hozir masofa viloyat markazlari bo'yicha. Joyni xaritada
  belgilash: Leaflet + OSM tasdiqlandi (DECISIONS D8), Phase 5 bilan birga yoki alohida.
- ~~`confirmed` moslik holati~~ — Phase 4 da: ariza tasdiqlanganda o'rnatiladi.
- Bildirishnomalar real vaqtda (WebSocket) — Phase 6; hozir 60 soniyada polling.
- Og'irliklarni `match_reports` asosida sozlash uchun admin hisobot — Phase 7.
- Rasm o'xshashligi (ixtiyoriy yordamchi omil, asosiy emas) — keyinroq.
- Kirill o'zbekcha va lotin imlo xatolariga chidamlilik (fonetik moslash) — keyinroq.

## Phase 4 dan qolganlar

- Tasdiqlangandan keyin: yopiq chat va topshirish kodi — Phase 6 (ariza sahifasida "keyingi qadam" matni).
- E'lonning `private_details` maydonini ham shifrlash (hozir faqat ariza javoblari va dalil shifrlangan) —
  alohida migratsiya va kalit aylantirish bilan, Phase 8 dan oldin (DECISIONS T16).
- Shifrlash kalitini aylantirish (key rotation) — format versiya baytiga ega, aylantirish vositasi Phase 8 da.
- Dalil sifatida rasm/chek yuklash — keyinroq (hozir faqat matn).
- Belgilangan (flagged) arizalar va nizolar uchun to'liq admin panel, tayinlash (assignee) UI — Phase 7.
- Ariza muddati tugashidan oldin eslatma emaili — keyinroq.
