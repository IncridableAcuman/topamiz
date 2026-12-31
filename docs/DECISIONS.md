# Product Owner qarorlari

| # | Sana | Mavzu | Qaror | Ta'siri |
|---|------|-------|-------|---------|
| D1 | 2026-12-31 | Geografiya | **Faqat O'zbekiston.** | Valyuta UZS, summalar tiyinda (integer). Telefon +998. 14 ta viloyat. Interfeys o'zbekcha, keyin ruscha. |
| D2 | 2026-12-31 | Mukofot | **Ikki tomon kelishadi.** Egasi taklif qiladi, topgan inson qabul qiladi yoki qarshi taklif beradi. | Phase 5: reward negotiation (offer → counter → accept) holat mashinasi. |
| D3 | 2026-12-31 | To'lov | **Ixtiyoriy.** Mukofot bo'lsa platforma orqali to'lanadi; mukofotsiz bepul qaytarish ham mumkin. | MVP to'lovsiz ishlaydi. Phase 5 da `PaymentProvider` adapteri. Chat/topshirish to'lovga majburan bog'lanmaydi (bepul holatda). |

## Kutilayotgan qarorlar

| Mavzu | Nima kerak | Bosqich |
|-------|-----------|---------|
| To'lov provayderi | Marketplace / split-payment yoki qonuniy escrow qo'llab-quvvatlaydigan provayder (masalan, Click, Payme, Uzum — rasmiy hujjat va shartlar tekshiriladi). | Phase 5 |
| Komissiya stavkasi | Boshlang'ich foiz va minimal summa. Admin sozlaydi, lekin default kerak. | Phase 5 |
| Shaxsiy ma'lumotlar | O'zbekiston "Shaxsga doir ma'lumotlar to'g'risida"gi qonuniga muvofiqlik, ma'lumotlarni lokal saqlash talabi (hosting joyi). | Phase 8 dan oldin |
| SMS/Email provayderi | Tasdiqlash xabarlari uchun (Eskiz, Play Mobile, SMTP...). | Phase 1 |
