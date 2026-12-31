# Zaxira nusxa va tiklash

> Holat: skriptlar yozilgan va **lokal tiklash testi haqiqatan bajarilgan** (2026-12-31, quyida).
> Production'da hali ishga tushirilmagan: Neon loyihasi, offsite bucket va
> `BACKUP_*` secret'lari sozlanganidan keyin birinchi tiklash testini qayta bajarish shart.

## Nima zaxiralanadi

| Ma'lumot | Qayerda | Asosiy himoya | Qo'shimcha (offsite) |
|---|---|---|---|
| PostgreSQL (barcha biznes ma'lumotlari, audit, shifrlangan maydonlar) | Neon | Neon PITR (history retention) | Kunlik `pg_dump` → GPG AES-256 → S3-mos bucket (`.github/workflows/backup.yml`) |
| Rasmlar va avatarlar | S3-mos bucket (R2/B2) | Provayder chidamliligi | `deploy/backup/media-backup.sh` (rclone, faqat nusxalash, o'chirmaydi) boshqa bucket/provayderga |
| Shifrlash kaliti `DATA_ENCRYPTION_KEY` | Render env | — | **Oflayn nusxa** (parol menejeri + qog'oz/seyf). Zaxirada YO'Q — ataylab |
| Zaxira paroli `BACKUP_PASSPHRASE` | GitHub secret | — | Oflayn nusxa, shifrlash kalitidan alohida joyda |
| Redis (Key Value) | Render | — | Zaxira kerak emas: faqat rate limit hisoblagichlari |

Shifrlash kaliti zaxirada yo'qligi sababi: zaxira fayli o'g'irlansa ham maxfiy
tekshiruv ma'lumotlari (IMEI, javoblar, topshirish kodlari) ochilmaydi. Teskari
tomoni: **kalit yo'qolsa, bu ustunlar hech qaysi zaxiradan tiklanmaydi** —
kalitning oflayn nusxasi majburiy.

## Skriptlar

- `deploy/backup/pg-backup.sh` — `pg_dump -Fc --no-owner --no-acl` → `gpg --symmetric --cipher-algo AES256`
  (paket butunligi himoyalangan) → `.sha256`. Diskka shifrlanmagan nusxa yozilmaydi.
  Parol fayldan o'qiladi (buyruq qatorida va logda ko'rinmaydi). `BACKUP_S3_URI` bo'lsa yuklaydi,
  `RETENTION_DAYS` (standart 14) dan eski lokal fayllarni o'chiradi.
- `deploy/backup/pg-restore-test.sh <fayl>` — checksum → **yangi** `topamiz_restore_<vaqt>_<tasodifiy>`
  bazasini yaratadi (mavjud bo'lsa rad etadi) → shifrni ochib tiklaydi → migratsiya versiyasi,
  asosiy jadvallar soni va FK holatini tekshiradi → o'zi yaratgan scratch bazani o'chiradi
  (`--keep` bilan qoldiradi). Hech qachon mavjud bazaga yozmaydi.
- `deploy/backup/media-backup.sh` — `rclone copy` + `rclone check --one-way`.

## Jadval

`.github/workflows/backup.yml` har kuni 02:30 (Toshkent) ishlaydi: zaxira → offsite yuklash →
GitHub runner'dagi vaqtinchalik Postgres 17 ga **tiklash testi**. Secret'lar bo'lmasa, hech narsa qilmaydi.

Kerakli GitHub secret'lari:

| Secret | Qiymat |
|---|---|
| `BACKUP_DATABASE_URL` | Neon'dagi **faqat o'qish** huquqli rol bilan direct URL, `sslmode=require` |
| `BACKUP_PASSPHRASE` | `openssl rand -base64 48`; oflayn nusxasi bo'lsin |
| `BACKUP_S3_URI` | masalan `s3://topamiz-backups/db` (asosiy rasm bucket'idan alohida) |
| `BACKUP_S3_ENDPOINT` | R2: `https://<account>.r2.cloudflarestorage.com` |
| `BACKUP_S3_ACCESS_KEY`, `BACKUP_S3_SECRET_KEY` | faqat shu bucket'ga yozish huquqi (o'chirish huquqisiz) |

Faqat o'qiydigan rol (Neon SQL Editor'da, bir marta):

```sql
CREATE ROLE topamiz_backup LOGIN PASSWORD '<kuchli parol>';
GRANT CONNECT ON DATABASE neondb TO topamiz_backup;
GRANT USAGE ON SCHEMA public TO topamiz_backup;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO topamiz_backup;
GRANT SELECT ON ALL SEQUENCES IN SCHEMA public TO topamiz_backup;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO topamiz_backup;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON SEQUENCES TO topamiz_backup;
```

## Saqlash muddati (retention)

- Offsite bucket lifecycle qoidasi: kunlik nusxalar 35 kun; har oyning 1-sanasidagisi 12 oy
  (alohida prefiksga nusxalash yoki provayder qoidasi orqali). Bucket'da object lock / versiyalash
  bo'lsa yoqing — o'g'irlangan kalit bilan zaxiralarni o'chirib bo'lmasin.
- Neon PITR oynasi tarifga bog'liq (bepul tarifda qisqa). Production uchun pullik tarif va
  kamida 7 kunlik history retention tavsiya etiladi.
- Shaxsiy ma'lumotlarni saqlash muddatlari bilan bog'liqlik: `docs/security/DATA_RETENTION.md`.
  O'chirilgan hisob zaxiralarda retention muddati tugaguncha qoladi — maxfiylik siyosatida aytilishi kerak.

## RPO / RTO (maqsad)

| Ssenariy | RPO (yo'qotiladigan ma'lumot) | RTO (tiklash vaqti) | Usul |
|---|---|---|---|
| Xato migratsiya / noto'g'ri o'chirish | daqiqalar | 15–30 daqiqa | Neon PITR: kerakli vaqtga branch → tekshirish → `DATABASE_URL` ni almashtirish |
| Neon loyihasi yo'qolishi / akkaunt muammosi | ≤ 24 soat | 1–2 soat | Offsite `pg_dump` → yangi Postgres → `pg_restore` → API qayta ishga tushadi (migratsiyalar avtomatik) |
| Rasm bucket'i yo'qolishi | ≤ 24 soat (media-backup chastotasiga bog'liq) | soatlar (hajmga bog'liq) | `rclone copy backup: primary:` |
| `DATA_ENCRYPTION_KEY` yo'qolishi | maxfiy maydonlar **qaytarib bo'lmaydi** | — | Faqat oflayn kalit nusxasi himoya qiladi |

Hozirgi hajm uchun o'lchangan tiklash vaqti 2.7 soniya (quyida); real RTO asosan odam harakatlari
(qaror, URL almashtirish, tekshirish) bilan belgilanadi.

## Bajarilgan tiklash testi (2026-12-31, lokal)

Manba: lokal dev bazasi (`topamiz`, Postgres 17.12, 12 MB), `pg_dump` 18.1. Maqsad: o'sha serverdagi
yangi scratch baza. Mavjud bazalarga yozilmadi.

```
backup written: topamiz-20261231T132122Z.dump.gpg (220K)
1/5 checksum
2/5 create scratch database topamiz_restore_20261231132123_24833
3/5 decrypt and restore
4/5 verify
  migration version: 13
  users 163 · listings 76 · claims 25 · claim_answers 24 · conversations 23
  messages 34 · handovers 6 · reward_agreements 7 · payments 7 · audit_logs 923 · listing_appeals 1
5/5 done in 2s            (real 0m2.700s)
scratch database dropped
```

Salbiy testlar: bitta bayti o'zgartirilgan fayl → `sha256sum: FAILED`, tiklash boshlanmadi;
noto'g'ri parol → `gpg: decryption failed: Bad session key`, scratch baza o'chirildi.

## Tiklash bo'yicha qo'llanma (production)

1. **To'xtash qarori**: yozishni to'xtatish kerak bo'lsa, Render'da xizmatni *Suspend* qiling.
2. **Neon PITR** (afzal): Neon → Branches → *Create branch* → "Point in time" → voqeadan oldingi vaqt.
   Branch'ning **direct** connection string'ini oling, avval `pg-restore-test.sh` emas, balki
   SQL bilan tekshiring (oxirgi yozuvlar, `goose_db_version`).
3. Render → Environment → `DATABASE_URL` ni yangi branch URL'iga almashtiring → deploy.
4. **Offsite zaxiradan** (Neon ishlamasa): yangi Postgres (Neon yangi loyiha yoki boshqa provayder) →
   `gpg --decrypt fayl | pg_restore --no-owner --no-acl --dbname=<yangi URL>` → `DATABASE_URL` ni almashtiring.
   API ishga tushganda yetishmayotgan migratsiyalarni o'zi qo'llaydi.
5. `DATA_ENCRYPTION_KEY(S)` avvalgisi bilan bir xil ekanini tekshiring (aks holda API ochilmaydigan
   shifrlangan qatorlar uchun 500 qaytaradi, logda `key_id` bilan).
6. Voqea yozuvi: nima bo'ldi, RPO/RTO amalda qancha bo'ldi.
