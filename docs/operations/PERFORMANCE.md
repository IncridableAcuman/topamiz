# Unumdorlik va yuklama testlari

Oxirgi o'lchov: 2026-12-31, lokal mashina. Bu production o'lchovi **emas**: tarmoq kechikishi yo'q, Postgres
o'sha mashinada. Render + Neon'da har bir DB so'roviga bir necha ms qo'shiladi. Production'ga chiqqandan keyin
xuddi shu vosita bilan staging'da qayta o'lchash kerak.

## Vosita

`backend/cmd/loadtest`: tashqi bog'liqliksiz Go dasturi. U bir nechta virtual foydalanuvchi bilan og'irlik
bo'yicha aralash so'rovlar yuboradi va har bir endpoint uchun p50/p95/p99, RPS va 2xx bo'lmagan javoblarni
chiqaradi. `onrender.com` va `topamiz.uz` hostlarini rad etadi: uni production'ga qarshi ishga tushirib bo'lmaydi.

```bash
cd backend
go run ./cmd/loadtest -base http://localhost:18080 -c 50 -d 45s            # faqat anonim o'qish
go run ./cmd/loadtest -base http://localhost:18080 -c 50 -d 45s \
   -users 40 -verify-dsn "postgres://…/topamiz_smoke?sslmode=disable"      # + kirgan foydalanuvchi va yozish
```

`-verify-dsn` faqat **bir martalik** bazada ishlatiladi: u `loadtest-*@example.test` hisoblarini tasdiqlangan
deb belgilaydi.

So'rovlar aralashmasi (og'irlik): lenta 30, filtr 10, qidiruv (`q=`) 15, e'lon sahifasi 25, toifalar 5,
hudud statistikasi 3. Kirgan foydalanuvchi uchun qo'shimcha: `/me` 4, o'qilmagan bildirishnomalar soni 4,
mening e'lonlarim 2, e'lon yaratish 2 (shifrlangan maxfiy belgi bilan).

## Muhit

- Production Docker image (`Dockerfile`, distroless, 12.9 MB).
- Konteyner **Render Starter'ga teng** qilib cheklangan: `--cpus=0.5 --memory=512m`.
- `DATABASE_MAX_CONNS=10` (render.yaml bilan bir xil).
- Baza: alohida `topamiz_smoke` (dev bazasi emas). Unga 2 000 foydalanuvchi va **20 000 faol e'lon** ekilgan,
  13 toifa va 14 hudud bo'yicha taqsimlangan. Bu Toshkent uchun birinchi yilning taxminiy hajmi.
- Postgres 17 va Redis 7 o'sha mashinada (`make up`).
- `RATE_LIMIT_MULTIPLIER=1000`. Busiz bitta IP dan yuborilgan yuklama limitga tushadi; production'da 1.

## Natijalar: aralash yuklama, 45 soniyadan

| Virtual foydalanuvchi | RPS | p50 | p95 | p99 | max | Xatolar |
|---|---|---|---|---|---|---|
| 10 | 649 | 4.4 ms | 67 ms | 116 ms | 219 ms | 0 * |
| 50 | 588–722 | 70–89 ms | 123–170 ms | 162–199 ms | 303 ms | 0 |
| 100 | 726 | 141 ms | 210 ms | 252 ms | 354 ms | 0 * |

\* Birinchi o'lchovda `POST /listings` hamma so'rovda 403 qaytargan, chunki yuklama hisoblari tasdiqlanmagan edi.
Bu vositadagi xato edi (2% so'rov). Tuzatilgandan keyin 50 foydalanuvchi bilan qayta o'lchandi: **0 xato**,
shu jumladan 526 ta e'lon yaratish.

Endpointlar bo'yicha (50 foydalanuvchi, tuzatilgan o'lchov):

| Endpoint | RPS | p50 | p95 | p99 |
|---|---|---|---|---|
| `GET /listings` (lenta) | 174 | 88 ms | 135 ms | 190 ms |
| `GET /listings?q=` (trigram qidiruv) | 90 | 111 ms | 194 ms | 252 ms |
| `GET /listings/{id}` | 148 | 86 ms | 128 ms | 185 ms |
| `GET /categories` (kesh) | 29 | 0.3 ms | 2.3 ms | 28 ms |
| `POST /listings` (shifrlash + matching navbati) | 12 | 146 ms | 215 ms | 285 ms |

Resurslar (yuklama davomida har 1–2 soniyada o'lchandi):

- **CPU**: hamma darajada ~50%, ya'ni 0.5 CPU limitiga tegib turibdi. **Cheklovchi omil CPU.** 50 dan
  100 foydalanuvchiga o'tganda RPS o'smaydi, faqat kechikish ikki baravar oshadi.
- **Xotira**: oddiy so'rovlarda 16–27 MiB. GC'dan oldin vaqti-vaqti bilan 135–144 MiB gacha chiqadi.
- **DB ulanishlari**: 11 (pool 10 + LISTEN ulanishi). Bir vaqtda faol: 0–9. Pool to'lib qolmadi.

## Topilgan muammo: login portlashida xotira tugashi

Argon2id har bir hash uchun 64 MiB ajratadi. 512 MB konteynerga **30 ta bir vaqtdagi login** (60 so'rov,
`ab -c 30`) yuborilganda xotira **511.7 / 512 MiB** ga yetdi. Bir so'rov muvaffaqiyatsiz tugadi. Konteyner
o'ldirilmadi, lekin chegarada edi.

Tuzatish (commit `8c67ec5`):

- `ARGON2_MAX_CONCURRENT` (standart 4, render.yaml'da 3): bir vaqtda bajariladigan hashlar soni cheklanadi,
  qolganlari navbatda kutadi.
- `GOMEMLIMIT=400MiB` (render.yaml): GC limitdan oldin xotirani qaytaradi.

Xuddi shu portlash tuzatishdan keyin: cho'qqi **395.7 MiB**, OOM yo'q, 60/60 javob. Login p50 ≈ 10 s,
chunki 0.5 CPU'da hash qimmat va ataylab sekin. Bu ataylab qilingan: brute-force'ga qarshi va xotirani
himoya qiladi. Oddiy holatda bitta login ~0.3–0.5 s.

## Xulosa va sig'im

- Render Starter (0.5 CPU) ~**600–700 RPS** aralash o'qishni p95 < 200 ms bilan ko'taradi. Tarmoq kechikishi
  qo'shilsa ham ishga tushish davri uchun yetarli. Kuniga 10 000 faol foydalanuvchi o'rtacha 1–5 RPS beradi.
- Birinchi bo'lib CPU tugaydi. Keyingi qadam: Render **Standard** (1 CPU) yoki 2 ta instance.
  Ilova stateless: rate limit Redis'da, realtime `LISTEN/NOTIFY` orqali.
- Eng qimmat so'rov: trigram qidiruv (`q=`). 20 000 e'londa p95 ~190 ms. 200 000+ e'londa
  `EXPLAIN ANALYZE` bilan qayta tekshirish kerak.
- Neon: `DATABASE_MAX_CONNS=10`. Neon Free/Launch'da direct ulanishlar soni cheklangan. 2 instance bo'lsa
  2×(10+1) = 22 ulanish.

## Frontend bundle

`npm run build` (2026-12-31):

| Chunk | Oldin | Keyin |
|---|---|---|
| Asosiy `index-*.js` | 901 KB (gzip **285 KB**) | 771 KB (gzip **247 KB**) |
| `ru-*.js` (faqat rus tilida) | asosiy chunk ichida | 80 KB (gzip 21 KB) |
| `en-*.js` (faqat ingliz tilida) | asosiy chunk ichida | 50 KB (gzip 17 KB) |
| CSS | 112 KB (gzip 19 KB) | o'zgarmadi |

Rus va ingliz matnlari endi talab bo'yicha yuklanadi. Aniqlangan til ilova render qilinishidan oldin yuklanadi,
shuning uchun o'zbekcha matn bir lahzaga ham ko'rinmaydi. Til yuklanmasa, joriy til saqlanib qoladi. Sahifalar
avvaldan lazy. Asosiy chunk hali ham 500 KB ogohlantirishidan katta (React, Base UI, router, TanStack Query,
i18next). Keyingi qadamlar: vendor chunk'ini alohida keshlash va `form-errors` chunk'ini (zod, 121 KB)
tekshirish.

## Hali o'lchanmagan

- WebSocket'ning ko'p ulanishdagi xatti-harakati (1 000+ ochiq ulanish).
- Rasm yuklash (imaging, 2 slot) yuklama ostida.
- Haqiqiy Render + Neon tarmoq kechikishi bilan o'lchov.
