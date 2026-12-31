# Xavfsizlik

Bu hujjat TOPAMIZ'ning xavfsizlik modeli, amaldagi himoyalar va ochiq xavflarni bir joyda jamlaydi.
Batafsil topilmalar: [PHASE_8_INITIAL_AUDIT.md](../audits/PHASE_8_INITIAL_AUDIT.md). Shifrlash:
[ENCRYPTION.md](ENCRYPTION.md). Saqlash muddatlari: [DATA_RETENTION.md](DATA_RETENTION.md).

## Zaiflik haqida xabar berish

Zaiflik topsangiz, ochiq issue yaratmang. Loyiha egasiga GitHub orqali shaxsiy xabar yuboring
(Security → Report a vulnerability, yoqilgan bo'lsa). Xabarda qadamlar, ta'sir va iloji bo'lsa PoC bo'lsin.
Haqiqiy foydalanuvchi ma'lumotlarida sinab ko'rmang.

## Asosiy tamoyillar (biznes qoidalari)

1. Telefon va shaxsiy kontaktlar hech qachon ochilmaydi. Aloqa faqat platforma chatida. Chatda karta va
   telefon raqami rad etiladi; havola, @username va email ikkala tomonga ogohlantirish bilan yetkaziladi va
   moderatorga belgilanadi.
2. Maxfiy tekshiruv ma'lumotlari (IMEI, belgilar, javoblar, dalillar) ommaviy API'da yo'q, bazada shifrlangan.
3. Egalik tasdiqlanmaguncha chat ham, topshirish ham yo'q. Moslik balli egalikni ochmaydi.
4. Pul muvaffaqiyati faqat imzosi tekshirilgan provayder callback'idan keladi va idempotent qayta ishlanadi.
5. Har bir moliyaviy holat o'zgarishi va xodim harakati audit jurnaliga yoziladi.

## Autentifikatsiya va sessiyalar

- Parol: Argon2id (m=64 MiB, t=3, p=2, 16 bayt tuz). Bir vaqtdagi hashlar soni cheklangan
  (`ARGON2_MAX_CONCURRENT`). Noma'lum email uchun dummy verify qilinadi (vaqt orqali email aniqlanmaydi).
  Uzunlik ikkala joyda belgida sanaladi (≤128).
- Access token: JWT HS256 (algoritm qotirilgan), 15 daqiqa, iss/aud/exp tekshiriladi. Rol har so'rovda bazadan
  olinadi. Har so'rovda sessiya bekor qilinmagani va foydalanuvchi faolligi tekshiriladi.
- Refresh token: 256-bit, bazada SHA-256 xeshi, har ishlatilganda aylantiriladi. 10 s dan keyin qayta
  ishlatilsa sessiya bekor qilinadi va audit yoziladi. Cookie: `HttpOnly; Secure; SameSite=Strict;
  Path=/api/v1/auth`. Refresh va logout ishonchli `Origin` talab qiladi.
- Login bloki: email+IP bo'yicha 5 xato / 15 daqiqa; email uchun umumiy chegara 50. Redis ishlamasa login
  503 qaytaradi (yopiq holatda ishlaydi).
- Parolni tiklash barcha sessiyalarni bekor qiladi, parolni o'zgartirish esa boshqa sessiyalarni. Bloklash
  barcha sessiyalarni bekor qiladi.
- Hisobni o'chirish parolni qayta so'raydi va anonimlashtiradi (DATA_RETENTION.md).

## Avtorizatsiya

- Rollar: `user`, `moderator`, `admin`. Ochiq ro'yxatdan o'tish hech qachon admin bermaydi. Birinchi admin
  `BOOTSTRAP_ADMIN_EMAILS` orqali tayinlanadi, faqat email tasdiqlangandan keyin va audit bilan.
- Har bir resurs egasi tekshiriladi (IDOR topilmadi). Moderator faqat oddiy foydalanuvchiga nisbatan harakat
  qiladi, rol o'zgartirish faqat admin uchun, hech kim o'zini o'zgartira olmaydi.
- **O'z ishiga xodim aralasha olmaydi:** nizo, chat shikoyati, refund, e'lon olib tashlash/tiklash va
  e'tirozda xodim tomon bo'lsa 403 qaytadi. E'tirozni e'lonni olib tashlagan moderator emas, boshqasi hal qiladi.
- Xodimning shaxsiy ma'lumotga kirishi minimal va audit qilinadi: chat shikoyati bo'yicha 16 xabar, butun chat
  faqat nizoda (T28). Maxfiy javoblar faqat nizo tekshiruvida (T29). Audit jurnali faqat admin uchun (T30).
  `/api/v1/admin/system` faqat admin uchun.

## Kirish nazorati va suiiste'mol

- Rate limit: Redis'da, IP bo'yicha. Login, ro'yxatdan o'tish, parol tiklash, ariza, nizo, to'lov, topshirish
  kodi, rasm yuklash va shikoyatlarga alohida limit. Proksi ortida mijoz IP'si `X-Forwarded-For`ning ishonchli
  uchidan olinadi (`TRUSTED_PROXY_HOPS`) yoki bitta ishonchli header'dan (`CLIENT_IP_HEADER`). Mijoz yuborgan
  `True-Client-IP` va `X-Real-IP` e'tiborga olinmaydi.
- Kiruvchi ma'lumotlar validatsiya qilinadi, JSON hajmi cheklangan. Rasm: 24 MP gacha, 2 ta parallel decode,
  EXIF olib tashlanadi, qayta kodlanadi.
- Taqiqlangan buyumlar (qurol, giyohvand modda, sotuv va h.k.) e'lonlari moderatorga avtomatik belgilanadi,
  lekin avtomatik yashirilmaydi (T32).

## Ma'lumotlarni himoyalash

- Tranzitda: production TLS'siz ishga tushmaydi (`APP_BASE_URL` https, DB `sslmode=require`, `S3_USE_SSL=true`),
  HSTS 1 yil.
- Saqlashda: e'lon maxfiy belgilari, ariza javoblari va dalillari, topshirish kodi AES-256-GCM bilan
  shifrlanadi. Kalitlar versiyalangan, `topamizctl rotate-keys` bilan almashtiriladi.
- Fayllar: private S3 bucket. Rasmlar API orqali imzolangan, muddatli havola bilan beriladi. Hujjat va karta
  toifasidagi topilgan buyum rasmlari faqat topgan odamga ko'rinadi (T5).
- Zaxira nusxalar: `gpg` AES-256 bilan shifrlangan, SHA-256 bilan tekshiriladi, offsite saqlanadi.
- Loglar: parol, token, secret, cookie, telefon, karta va javob kalitlari redaktsiya qilinadi. Query string
  loglanmaydi.

## HTTP sarlavhalari

API: `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'`, `X-Content-Type-Options: nosniff`,
`Referrer-Policy`, `X-Frame-Options: DENY`; production'da HSTS. SPA: hash'langan inline-script bilan qat'iy CSP,
`frame-ancestors 'none'`. Hash'langan assetlar 1 yil, `index.html` esa `no-cache`.

## To'lovlar

Payme callback: avval manzil `PAYME_ALLOWED_IPS` bo'yicha (production'da majburiy), so'ng Basic auth konstant vaqtda solishtiriladi — ikkalasi body o'qilishidan oldin; idempotent (Payme ID bo'yicha), har chaqiriq bitta
tranzaksiyada, konkurent takrorlar bilan test qilingan. Real pul (`PAYMENTS_MODE=live`) kodda rad etiladi.
Shartnoma va payout modeli tasdiqlanmaguncha yoqilmaydi. Soxta escrow yo'q.
Batafsil: [PAYMENT_PRODUCTION_READINESS.md](../operations/PAYMENT_PRODUCTION_READINESS.md).

## Secretlar

- Hech bir secret repoda yo'q (`.env` ignore qilingan). Render'da `sync: false` yoki `generateValue`.
- `DATA_ENCRYPTION_KEY` hech qachon avtomatik yaratilmaydi. U oflayn nusxa bilan saqlanadi: yo'qolsa,
  shifrlangan ma'lumot tiklanmaydi.
- Har vazifaga alohida kalit: `JWT_SECRET` faqat access token uchun, `MEDIA_SIGNING_KEY` rasm havolalari va WebSocket ticketlari uchun (production'da farqli bo'lishi shart), `DATA_ENCRYPTION_KEY` shifrlash uchun.
- Kalit va parollar loglarga chiqmaydi (startup faqat kalit ID'larini yozadi).

## Ochiq xavflar

| ID | Xavf | Reja |
|---|---|---|
| MEDIUM-1 | Ro'yxatdan o'tish email mavjudligini ochadi | PO qarori (DECISIONS) |
| MEDIUM-6 | Moderatorlar nizoli arizaning maxfiy javoblarini ko'radi | PO qarori |
| — | Shaxsiy ma'lumotlar lokalizatsiyasi (Neon/Render AQShda) | Yurist + PO |
| — | Tashqi monitoring va ogohlantirish ulanmagan | Deploydan oldin (MONITORING.md) |
