# To'lovlarning production'ga tayyorligi

**Xulosa: live integratsiya kodda tayyor (D9), lekin haqiqiy pul hali yoqilmagan.** `PAYMENTS_MODE=live`
qo'riqlovchi shartlar bilan ishlaydi (pastda). Yoqish — faqat konfiguratsiya, tashqi shartlar (shartnoma,
production kalit, IKPU, Payme IP'lari) bajarilgach. `render.yaml` da hozir `PAYMENTS_MODE=disabled`.

## Live rejim (D9)

API quyidagilarsiz **ishga tushmaydi** (`config.Load` xato beradi):

| Shart | Nima uchun |
|---|---|
| `APP_ENV=production` | Dev/test muhitida haqiqiy pul olinmasin |
| `PAYME_CHECKOUT_URL=https://checkout.paycom.uz` (live'da standart) | Sandbox checkout bilan live kalit aralashmasin; sandbox rejimida esa live checkout rad etiladi |
| `PAYME_MERCHANT_ID`, `PAYME_KEY` | Production kabinetidan (sandbox kalitidan boshqa) |
| `PAYME_ALLOWED_IPS` | Callback faqat Payme manzillaridan (MEDIUM-5) |
| `PAYME_FISCAL_IKPU` (17 raqam), `PAYME_FISCAL_PACKAGE_CODE`, `PAYME_FISCAL_VAT_PERCENT` (0–100) | Fiskal chek — O'zbekistonda onlayn to'lov uchun majburiy |

Kodda:

- `CheckPerformTransaction` javobida `detail`: `receipt_type: 0`, bitta qator — `title`
  (`PAYME_FISCAL_TITLE`), `price` = to'lov summasi (tiyin), `count: 1`, `code` (IKPU), `package_code`,
  `vat_percent`. Qatorlar yig'indisi summaga teng (Payme tekshiradi).
- `SetFiscalData` (`PERFORM` / `CANCEL`): Payme yaratgan chek `payme_fiscal_receipts` jadvaliga yoziladi
  (tranzaksiya+tur bo'yicha bitta qator, takror kelsa yangilanadi). Bajarilmagan tranzaksiya uchun -31008,
  noma'lum uchun -31003. `PERFORM` chekidagi `qr_code_url` faqat `https://` bo'lsa `payments.receipt_url` ga
  yoziladi va **faqat to'lovchiga** (va xodimga) "Fiskal chek" havolasi sifatida ko'rsatiladi.
- UI sandbox ogohlantirishini ("haqiqiy pul yechilmaydi") faqat `payments_sandbox=true` bo'lsa ko'rsatadi.
- Log: ishga tushishda `payments: Payme LIVE mode — real money`.

Testlar: `TestPaymentsLive` (konfiguratsiya shartlari), `TestPaymeLiveFiscalReceipt`, `TestPaymeSandboxFlags`,
frontend `rewards.test.tsx` ("live payments: no sandbox note…").

### Yoqish tartibi (runbook)

1. Payme production kabinetida callback URL: `https://<domen>/api/v1/payments/payme`, hisob maydoni
   `order_id` (yoki `PAYME_ACCOUNT_FIELD`), summa tiyinda.
2. Avval **shu production domenida** `PAYMENTS_MODE=sandbox` + sandbox kalitlari + fiskal qiymatlar bilan
   Payme sertifikatsiya testlarini (merchant sandbox test-keyslari) to'liq o'tkazing. Bu vaqtda haqiqiy
   foydalanuvchilarga to'lov ko'rsatmang.
3. Render'da: `PAYMENTS_MODE=live`, production `PAYME_MERCHANT_ID`/`PAYME_KEY`, `PAYME_ALLOWED_IPS`
   (Payme'dan rasman), `PAYME_FISCAL_*`. `PAYME_CHECKOUT_URL` ni o'chiring yoki live URL qo'ying.
4. Deploy log'ida `Payme LIVE mode` va `fiscal_receipt=true` ni tekshiring.
5. Kichik haqiqiy to'lov (masalan 1 000 so'm) → chek QR havolasi paydo bo'lishi → Payme kabinetidan refund →
   `refunded` holati va CANCEL cheki.
6. Orqaga qaytarish: pastdagi ogohlantirishga qarang.

**Diqqat:** `PAYMENTS_MODE=disabled` qilinsa callback endpoint o'chadi — ochiq tranzaksiyalar (Payme 12 soat
ichida Perform/Cancel yuboradi) yakunlanmay qoladi. O'chirishdan oldin 12 soat yangi to'lovlarni to'xtating
yoki live rejimni qoldiring.

## Hozirgi model (D4–D6)

- Provayder: Payme Merchant API (JSON-RPC, Basic auth): sandbox va live (D9).
- Egasi kelishilgan mukofotni to'laydi; 10% komissiya (D5, admin o'zgartiradi, audit qilinadi), topuvchi
  ulushi `pending_payout` holatida qoladi. **Payout yo'q**, pul harakati simulyatsiya qilinmaydi,
  soxta escrow yo'q (CLAUDE.md qoida 8).
- Pul — butun tiyin (`BIGINT`), valyuta faqat UZS.

## Tekshirilgan xavfsizlik xususiyatlari (kod + test)

| Talab | Qanday | Test |
|---|---|---|
| Muvaffaqiyat faqat provayderdan | `payments.paid` faqat `PerformTransaction` → `Ledger.Paid`; brauzer hech qanday "paid" endpoint'iga ega emas | `TestPaymePaymentFlow` ("Nothing the browser does marks it paid") |
| Callback autentifikatsiyasi | Basic auth, constant-time solishtirish; noto'g'ri/yo'q → -32504 | `TestPaymePaymentFlow` |
| Summa tekshiruvi | Callback summasi to'lov summasiga teng bo'lishi shart (-31001) | `TestPaymePaymentFlow` |
| Takroriy callback (idempotentlik) | Payme ID bo'yicha; Create/Perform/Cancel qayta kelsa bir xil javob | `TestPaymePaymentFlow` |
| **Bir vaqtdagi takroriy callback'lar** | `FOR UPDATE` qulf + bitta kutayotgan tranzaksiya uchun unique indeks | `TestPaymeConcurrentDuplicateCallbacks` (Phase 8) |
| Tartibsiz (out-of-order) callback'lar | Create'siz Perform → -31003; Cancel'dan keyin Perform → -31008; refund'dan keyin Perform → -31008; 12 soatlik timeout → cancel (reason 4) | `TestPaymeTimeoutAndCancellation`, `TestPaymeConcurrentDuplicateCallbacks` |
| Egasi bekor qilgandan keyin pul olinmaydi | Ega kelishuvni bekor qilsa, kutayotgan Perform rad etiladi | `TestPaymeTimeoutAndCancellation` |
| Refund | Payme kabinetidan refund → `CancelTransaction` (state -2) → `refunded`, payout bekor | `TestPaymePaymentFlow`, `TestRewardDisputesRefundsAndAdmin` |
| Nizo bilan bog'liqlik | Nizo ochilsa payout `on_hold`; moderator refund so'rovi audit qilinadi; moderator o'zi qatnashgan to'lovga tegolmaydi | `TestRewardDisputesRefundsAndAdmin`, `TestStaffCannotDecideOwnCase` |
| Audit | Har bir moliyaviy holat o'tishi audit yozuvi (`payment.paid`, `payment.refunded`, `payment.cancelled`, komissiya o'zgarishi) | yuqoridagi testlar |

### Phase 8 da topilgan va tuzatilgan xato

Bir vaqtda kelgan bir nechta `PerformTransaction` (Payme retry) **ulanish pool'ini bloklab qo'yardi**:
qulfni ushlab turgan so'rov ikkinchi ulanish kutardi, qolganlari esa qulfni kutib barcha ulanishlarni
egallardi. Natija: 30 soniya osilish va Payme'ga "System error". Tuzatildi (commit `99d976e`).
Production'da `DATABASE_MAX_CONNS=10` bo'lgani uchun 10 ta parallel retry yetarli edi.

## Haqiqiy pul yoqilishidan oldin kerak (bloklovchi)

| # | Shart | Kim | Holat |
|---|---|---|---|
| 1 | Payme bilan merchant shartnomasi, production merchant ID va kalit | PO / biznes | Yo'q |
| 2 | Payout modeli: Payme split/payout imkoniyati yoki litsenziyalangan to'lov agenti; platforma pulni ushlab turishi qonuniyligi bo'yicha yurist xulosasi (D6) | PO + yurist | Yo'q |
| 3 | Fiskalizatsiya: IKPU kodi, QQS, chek kim nomidan. Kod tayyor (bitta qator, D9); qiymatlar va bitta/ikki qator qarori | PO + buxgalter | Kod ✅ / qiymat kutilmoqda |
| 4 | Minimal komissiya / provayder xarajati qarori | PO | Kutilmoqda |
| 5 | Payme IP allowlist (audit MEDIUM-5) — kodda tayyor: `PAYME_ALLOWED_IPS`; production'da to'lov yoqilsa majburiy. Qolgani: Payme callback IP manzillarini shartnoma paytida **Payme'dan rasman olish** va Render'ga kiritish | Dev ✅ / PO | Kod bajarildi, qiymat kutilmoqda |
| 6 | Payme production test-keyslari (Payme'ning merchant sandbox sertifikatsiya testlari) to'liq o'tishi | Dev + Payme | Sandbox testlari kodda o'tadi, Payme sertifikatsiyasi qilinmagan |
| 7 | Sandbox → live almashtirish tartibi | Dev | ✅ Kod va runbook (yuqorida). Yoqish faqat 1–6 bajarilgach |
| 8 | Monitoring: to'lov xatolari va `pending_payout` yoshi bo'yicha ogohlantirish (MONITORING) | Dev | Hujjatlashtirilgan |

## Sandbox'ni production muhitda sinash (ixtiyoriy)

Faqat test kartalari bilan: `PAYMENTS_MODE=sandbox`, `PAYME_CHECKOUT_URL=https://checkout.test.paycom.uz`,
sandbox `PAYME_MERCHANT_ID`/`PAYME_KEY`. Payme kabinetida callback URL:
`https://topamiz.onrender.com/api/v1/payments/payme`. Haqiqiy foydalanuvchilar bo'lgan muhitda sandbox
yoqilmasin — ular test to'lovini haqiqiy deb o'ylashi mumkin.
