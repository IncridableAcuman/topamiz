# Ma'lumotlarni saqlash va o'chirish

> **Huquqiy ko'rib chiqish kerak.** Bu hujjat TOPAMIZ hozir nima qilishini va texnik tavsiyalarni tasvirlaydi.
> U yuridik xulosa emas. O'zbekiston Respublikasining "Shaxsga doir ma'lumotlar to'g'risida"gi qonuni
> (ZRU-547, 2019) va unga kiritilgan o'zgartishlar, jumladan fuqarolarning shaxsiy ma'lumotlarini
> O'zbekiston hududidagi serverlarda saqlash talabi (lokalizatsiya, 27¹-modda), soliq va buxgalteriya
> hujjatlarini saqlash muddatlari advokat tomonidan tekshirilishi kerak. **Ochiq savol:** Neon (AWS us-east-2)
> va Render (Ohio) AQShda joylashgan. Lokalizatsiya talabi bu sxemaga to'g'ri kelishini PO va yurist hal qilishi
> kerak (DECISIONS, kutilayotgan qarorlar).

## Nimani saqlaymiz va qancha vaqt (hozirgi holat)

| Ma'lumot | Qayerda | Hozirgi muddat | Avtomatik tozalash |
|---|---|---|---|
| Hisob: ism, email, telefon (ixtiyoriy), avatar | `users`, S3 | Hisob o'chirilguncha | Hisob o'chirilganda anonimlashtiriladi (pastda) |
| Parol | `users.password_hash` (Argon2id) | Hisob bilan | Hisob o'chirilganda yaroqsiz qiymat bilan almashtiriladi |
| Sessiyalar (IP, user-agent) | `sessions` | Muddati tugagandan keyin 30 kun | ✅ soatlik ish |
| Refresh token xeshlari | `refresh_tokens` | Muddati tugagandan keyin 1 kun | ✅ soatlik ish |
| Bir martalik tokenlar (email tasdiqlash, parol tiklash) | `one_time_tokens` | Muddati tugagandan keyin 1 kun | ✅ soatlik ish |
| E'lonlar | `listings` | Faol muddati 60 kun (uzaytirish mumkin). O'chirilgan/yopilgan e'lon qatori saqlanadi | ❌ |
| E'lon maxfiy belgilari (IMEI va h.k.) | `listings.private_details_enc` (AES-256-GCM) | E'lon bilan | Hisob o'chirilganda o'chiriladi |
| E'lon rasmlari | S3 (private) | E'lon bilan; rasm alohida o'chirilsa fayl ham o'chadi | ⚠️ O'chirilgan e'lon/hisob rasmlari faylda qoladi (API orqali ochilmaydi) |
| Egalik arizalari, javoblar, dalillar | `claims`, `claim_*` (javob va dalil shifrlangan) | Cheksiz | ❌ |
| Chat xabarlari | `messages` | Cheksiz | ❌ |
| Topshirish (kod shifrlangan) | `handovers` | Cheksiz | ❌ |
| To'lovlar, ledger | `payments`, `rewards` | Cheksiz (moliyaviy yozuv) | ❌ (o'chirilmasligi kerak) |
| Nizolar, shikoyatlar, e'tirozlar | `disputes`, `*_reports`, `listing_appeals` | Cheksiz | ❌ |
| Bildirishnomalar | `notifications` | Cheksiz | ❌ |
| Audit jurnali (IP, user-agent) | `audit_logs` | Cheksiz | ❌ |
| Zaxira nusxalar | Offsite bucket, Neon PITR | 35 kun kunlik, 12 oy oylik (BACKUP_AND_RECOVERY.md) | Bucket lifecycle |
| Server loglari | Render / log xizmati | Provayder sozlamasiga bog'liq | Provayder |

## Hisobni o'chirish (amalga oshirilgan)

Foydalanuvchi *Hisob → Xavfsizlik → Hisobni o'chirish* orqali parolini qayta kiritib hisobini o'chiradi
(`POST /api/v1/auth/delete-account`). Qator **o'chirilmaydi, anonimlashtiriladi**, chunki boshqa odamlarning
arizalari, chatlari, to'lovlari va nizolari unga bog'langan. Ularni o'chirish ikkinchi tomonning
dalillari va moliyaviy yozuvlarini buzadi.

Bitta tranzaksiyada:

- email `deleted-<id>@deleted.invalid` ga, ism "O'chirilgan foydalanuvchi" ga almashtiriladi; telefon, telefon
  tasdig'i va avatar o'chiriladi (avatar fayli tranzaksiyadan keyin o'chadi);
- parol xeshi yaroqsiz qiymatga almashtiriladi, rol `user` ga tushiriladi, holat `deleted` bo'ladi;
- barcha sessiyalar va bir martalik tokenlar bekor qilinadi;
- e'lonlar o'chiriladi va ulardagi maxfiy belgilar (ochiq va shifrlangan) tozalanadi;
- audit: `auth.account_deleted`, faqat foydalanuvchi ID bilan (email yozilmaydi).

O'chirish **rad etiladi** (409 `account_busy`), agar foydalanuvchida quyidagilar bo'lsa:

- ko'rib chiqilmagan ariza (`pending`, `info_requested`) yoki ochiq nizo;
- tugallanmagan topshirish (`pending`, `handed_over`);
- yo'ldagi pul: `pending` yoki `refund_requested` to'lov, yoki `pending_payout` / `on_hold` payout.

O'chirilgandan keyin o'sha email bilan yangi, bog'liq bo'lmagan hisob ochish mumkin. Xodim o'chirilgan hisobni
qayta faollashtira yoki unga rol bera olmaydi (404).

**Saqlanib qoladi:** chatda foydalanuvchi yozgan xabar matni, ariza javoblari (shifrlangan), to'lov yozuvlari
va audit. Bularda ism yo'q, lekin xabar matnining o'zida shaxsiy ma'lumot bo'lishi mumkin. Shuning uchun
quyidagi muddatlarni belgilash kerak. Zaxira nusxalarda o'chirilgan hisob retention muddati (35 kun / 12 oy)
tugaguncha qoladi. Bu maxfiylik siyosatida aytilishi kerak.

## Tavsiya etilgan muddatlar (PO + yurist tasdig'i kerak)

| Ma'lumot | Tavsiya | Asos |
|---|---|---|
| Chat xabarlari | Ariza yopilgandan 12 oy keyin matnni o'chirish (nizo bo'lsa yopilgandan 12 oy) | Nizo uchun dalil; undan keyin keraksiz |
| Bildirishnomalar | O'qilgan: 90 kun; o'qilmagan: 180 kun | Operatsion ma'lumot |
| O'chirilgan e'lon rasmlari (fayl) | 30 kun ichida o'chirish (nizo bo'lmasa) | Hujjat va karta rasmlari sezgir (T5) |
| Ariza javoblari va dalillar | Ariza yopilgandan 12 oy keyin | Egalik nizosi muddati |
| Audit jurnali | 3 yil; IP va user-agent 12 oydan keyin tozalanadi | Xavfsizlik tekshiruvi |
| To'lov va ledger | Qonun talab qilgan muddat (taxminan 5 yil, yurist aniqlaydi) | Soliq/buxgalteriya |
| Server loglari | 30 kun | Debug va hodisa tekshiruvi |

Bu muddatlar tasdiqlangach har biri soatlik/kunlik fon ishi sifatida qo'shiladi. Har bir tozalash ishi:
hajmni cheklab (batch), auditga umumiy son yozib, avval `-dry-run` bilan ishlaydi.

## Foydalanuvchi huquqlari

| Huquq | Holat |
|---|---|
| O'z ma'lumotlarini ko'rish | Profil, e'lonlar, arizalar, chatlar, to'lovlar UI'da ko'rinadi |
| Tuzatish | Ism, telefon, avatar, e'lonlar tahrirlanadi |
| O'chirish | ✅ Hisobni o'chirish (yuqorida) |
| Ma'lumotni eksport qilish (JSON) | ❌ Hali yo'q. Qonun talab qilsa qo'shiladi |
| Rozilik | Ro'yxatdan o'tishda shartlarga rozilik belgisi bor. Maxfiylik siyosati matni **qoralama** (`/privacy`) |
