# Bosqichlar

| Bosqich | Mazmuni | Holat |
|---------|---------|-------|
| Phase 0 | Foundation: Go API, React, Postgres, Redis, Docker, CI, landing | ✅ Bajarildi |
| Phase 1 | Auth & users: register, login, refresh rotation, email verify, reset, RBAC | ✅ Bajarildi |
| Phase 2 | Lost & Found e'lonlari, kategoriyalar, rasmlar, hududlar | ⏳ Keyingi |
| Phase 3 | Qidiruv va matching engine (tushuntiriladigan ball) | |
| Phase 4 | Claims va egalikni tasdiqlash, dispute | |
| Phase 5 | Mukofot kelishuvi va to'lov (provayder adapteri) — PO qarori kerak | |
| Phase 6 | Yopiq chat (WebSocket) va topshirish kodi | |
| Phase 7 | Admin panel va moderatsiya | |
| Phase 8 | Production readiness | |

MVP tamoyili: avval e'lon → qidiruv → moslik → egalik tasdig'i → chat → qaytarish zanjiri;
to'lov majburiy emas (D3).

## Phase 1 dan qolganlar

- Telefon raqamini SMS bilan tasdiqlash — SMS provayderi qarori kerak (D-pending).
- Admin foydalanuvchilar UI — Phase 7 (API tayyor: `/api/v1/admin/users`).
- Telefondagi rasmlar uchun EXIF orientation (aylantirish) — Phase 2 media modulida.
- JS bundle (gzip ~198 KB) vendor chunk'larga bo'linishi — Phase 8.
