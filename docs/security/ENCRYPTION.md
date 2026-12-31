# Ma'lumotlarni shifrlash (at rest)

## Nima shifrlanadi

| Ustun | Mazmun | Associated data (AD) — qatorga bog'lash |
|---|---|---|
| `listings.private_details_enc` | E'lon egasining maxfiy belgilari (IMEI, yashirin belgilar) | `"listing-private:" + listing_id` |
| `claims.proof_enc` | Ariza beruvchining egalik dalili | `claim_id + "proof"` |
| `claim_answers.answer_enc` | Tekshiruv savollariga javoblar | `claim_id + "answer" + pozitsiya` |
| `handovers.code_enc` | Topshirish kodi | `"handover:" + handover_id` |

AD tufayli bir qatorning shifrlangan matnini boshqa qatorga ko'chirib bo'lmaydi: u ochilmaydi
(integratsion test: `TestListingPrivateDetailsEncryptedAtRest`). Parollar alohida — Argon2id xesh;
refresh token va bir martalik tokenlar — SHA-256 xesh (shifr emas, qaytarib bo'lmaydi).

Shifrlanmaydi (ataylab): ommaviy e'lon matni, chat xabarlari (moderator va nizo tekshiruvi uchun
o'qilishi kerak; transportda TLS, Neon diskida provayder shifrlashi). Chatni ham shifrlash —
DATA_RETENTION.md dagi ochiq savollar bilan birga PO qaroriga qoldirildi.

## Algoritm va format

`backend/internal/platform/secretbox`: AES-256-GCM, har bir yozuv uchun `crypto/rand` dan 12 baytlik
tasodifiy nonce (kalit boshiga 2³² yozuvgacha xavfsiz — bu loyiha uchun yetarlicha katta).

```
v1 (eski):  0x01 | nonce(12) | ciphertext+tag          → kalit 1 bilan ochiladi
v2:         0x02 | key_id(1) | nonce(12) | ciphertext+tag
```

Yangi yozuvlar doim v2 va faol kalit bilan. Ochish shifr matnidagi `key_id` bo'yicha kalitni tanlaydi;
noma'lum kalit, buzilgan matn yoki noto'g'ri AD — xato (bo'sh qiymat emas). API bunday holatda 500
qaytaradi va logga faqat `listing_id` va `key_id` yozadi — hech qachon matn yoki kalit emas.

## Kalitlar

| O'zgaruvchi | Ma'nosi |
|---|---|
| `DATA_ENCRYPTION_KEY` | Kalit ID 1, base64, 32 bayt (`openssl rand -base64 32`) |
| `DATA_ENCRYPTION_KEYS` | Qo'shimcha kalitlar: `2:<base64>,3:<base64>` (ID 1–255) |
| `DATA_ENCRYPTION_KEY_ID` | Yangi yozuvlar qaysi kalit bilan shifrlanadi (standart: eng katta ID) |

- Kalitlar faqat muhit o'zgaruvchisida (Render env, `sync: false`); bazada, repoda, zaxirada yo'q.
- **Production'da kalitsiz ishga tushmaydi** (`DATA_ENCRYPTION_KEY: required in production`).
  Kalit hech qachon avtomatik yaratilmaydi — `render.yaml` da ham `generateValue` ishlatilmaydi.
- Development/test: kalit berilmasa `JWT_SECRET` dan HKDF orqali olinadi va logda ogohlantirish chiqadi.
- Startup logida faqat kalit ID'lari: `"data encryption" active_key=1 keys=[1]`.

## Mavjud yozuvlarni ko'chirish (migratsiya 00012)

Migratsiya faqat `private_details_enc` ustunini qo'shadi — mavjud ma'lumotga tegmaydi. API ishga
tushganda `EncryptLegacyPrivate` har bir ochiq matnli qatorni: shifrlaydi → **shu zahoti ochib
solishtiradi** → faqat mos kelsa `UPDATE ... WHERE private_details = <o'qilgan matn>` bilan ochiq matnni
bo'shatadi. Tekshiruv o'tmasa ishga tushish to'xtaydi va ochiq matn joyida qoladi. Qayta ishga
tushirish xavfsiz (idempotent). Hali ko'chirilmagan qator egasiga ochiq matndan ko'rsatiladi.

## Kalitni almashtirish (rotation)

1. Yangi kalit: `openssl rand -base64 32` → oflayn nusxa.
2. Render env: `DATA_ENCRYPTION_KEYS=2:<yangi>` qo'shing, `DATA_ENCRYPTION_KEY_ID=2` → deploy.
   Endi yangi yozuvlar kalit 2 bilan, eskilari kalit 1 bilan ochiladi.
3. Render Shell: `/topamizctl rotate-keys -dry-run` → hammasi ochilishini tekshiradi, hech narsa yozmaydi.
4. `/topamizctl rotate-keys` → har bir eski qiymatni ochadi, faol kalit bilan shifrlaydi, qayta ochib
   tekshiradi va faqat qator o'zgarmagan bo'lsa yozadi (compare-and-set). Ochilmaganlar sanaladi va
   **yozilmaydi**; bunday holatda buyruq xato bilan tugaydi. Audit: `admin.data_keys_rotated`.
5. Hisobot `resealed 0 failed 0` bo'lgandan keyingina kalit 1 ni olib tashlash mumkin
   (eski zaxiralarni tiklash uchun kalit 1 nusxasini zaxira retention muddati tugaguncha saqlang).

Test: `TestKeyRotationReseals` (noto'g'ri kalit halqasi hech narsani o'zgartirmaydi; dry-run
yozmaydi; rotatsiyadan keyin faqat yangi kalit bilan hammasi ochiladi), `secretbox.TestKeyRotation`.

## Kalit oshkor bo'lsa

Yangi kalit qo'shing va faol qiling, `rotate-keys` ni ishga tushiring, eski kalitni olib tashlang.
Eski kalit bilan shifrlangan zaxira nusxalari baribir xavf ostida qoladi — ularni retention bo'yicha
yo'q qiling va voqeani hujjatlashtiring (shaxsiy ma'lumotlar bo'yicha xabar berish majburiyati —
yurist bilan).
