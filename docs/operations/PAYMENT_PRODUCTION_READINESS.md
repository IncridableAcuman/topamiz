# To'lovlarning production'ga tayyorligi

**Xulosa: haqiqiy pul yoqilmaydi.** Kod sandbox'da to'liq ishlaydi va testlangan, lekin real pul uchun
quyidagi tashqi shartlar bajarilmagan. `PAYMENTS_MODE=live` konfiguratsiyada **rad etiladi** (API ishga
tushmaydi), `render.yaml` da `PAYMENTS_MODE=disabled`.

## Hozirgi model (D4–D6)

- Provayder: Payme Merchant API (JSON-RPC, Basic auth), faqat sandbox.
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
| 3 | Fiskalizatsiya: IKPU kodi, QQS, chek kim nomidan (Payme `receipt` maydonlari) | PO + buxgalter | Yo'q |
| 4 | Minimal komissiya / provayder xarajati qarori | PO | Kutilmoqda |
| 5 | Payme IP allowlist (audit MEDIUM-5) — kodda tayyor: `PAYME_ALLOWED_IPS`; production'da to'lov yoqilsa majburiy. Qolgani: Payme callback IP manzillarini shartnoma paytida **Payme'dan rasman olish** va Render'ga kiritish | Dev ✅ / PO | Kod bajarildi, qiymat kutilmoqda |
| 6 | Payme production test-keyslari (Payme'ning merchant sandbox sertifikatsiya testlari) to'liq o'tishi | Dev + Payme | Sandbox testlari kodda o'tadi, Payme sertifikatsiyasi qilinmagan |
| 7 | Sandbox → live almashtirish tartibi: alohida deploy, `PAYMENTS_MODE=live` ni kodda faqat 1–6 bajarilgach ochish (PR + review) | Dev | — |
| 8 | Monitoring: to'lov xatolari va `pending_payout` yoshi bo'yicha ogohlantirish (MONITORING) | Dev | Hujjatlashtirilgan |

## Sandbox'ni production muhitda sinash (ixtiyoriy)

Faqat test kartalari bilan: `PAYMENTS_MODE=sandbox`, `PAYME_CHECKOUT_URL=https://checkout.test.paycom.uz`,
sandbox `PAYME_MERCHANT_ID`/`PAYME_KEY`. Payme kabinetida callback URL:
`https://topamiz.onrender.com/api/v1/payments/payme`. Haqiqiy foydalanuvchilar bo'lgan muhitda sandbox
yoqilmasin — ular test to'lovini haqiqiy deb o'ylashi mumkin.
