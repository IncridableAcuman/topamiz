# Product Owner qarorlari

| # | Sana | Mavzu | Qaror | Ta'siri |
|---|------|-------|-------|---------|
| D1 | 2026-12-31 | Geografiya | **Faqat O'zbekiston.** | Valyuta UZS, summalar tiyinda (integer). Telefon +998. 14 ta viloyat. Interfeys o'zbekcha, keyin ruscha. |
| D2 | 2026-12-31 | Mukofot | **Ikki tomon kelishadi.** Egasi taklif qiladi, topgan inson qabul qiladi yoki qarshi taklif beradi. | Phase 5: reward negotiation (offer → counter → accept) holat mashinasi. |
| D3 | 2026-12-31 | To'lov | **Ixtiyoriy.** Mukofot bo'lsa platforma orqali to'lanadi; mukofotsiz bepul qaytarish ham mumkin. | MVP to'lovsiz ishlaydi. Phase 5 da `PaymentProvider` adapteri. Chat/topshirish to'lovga majburan bog'lanmaydi (bepul holatda). |
| D4 | 2026-12-31 | To'lov provayderi | **Payme birinchi, faqat sandbox.** Click va Uzum keyin adapter sifatida. | `PaymentProvider` abstraksiyasi + Payme Merchant API (JSON-RPC, Basic auth) sandbox adapteri. Haqiqiy pul faqat Payme bilan shartnoma, merchant imkoniyatlari va yuridik tasdiqdan keyin konfiguratsiya orqali yoqiladi. To'lov muvaffaqiyati faqat provayder callback'idan, idempotent. |
| D5 | 2026-12-31 | Komissiya | **10%, mukofotdan ushlanadi.** Admin boshqaradi. | Egasi kelishilgan summani to'laydi, topuvchi 90% oladi (100 000 → 10 000 komissiya, 90 000 topuvchiga). Butun tiyin, yaxlitlash qoidasi kodda aniq va testlangan. Kelishuv paytida topuvchiga aniq ko'rsatiladi. Bepul qaytarishda komissiya 0. Stavka o'zgarishi audit qilinadi; kelishuvga o'sha paytdagi stavka yoziladi. |
| D6 | 2026-12-31 | Payout | **Hozircha yoqilmaydi.** | Phase 5: to'lov, komissiya, refund, nizo bilan bog'lash, tranzaksiya tarixi. Topuvchi ulushi `pending_payout` holatida turadi — pul harakati simulyatsiya qilinmaydi, soxta escrow yo'q. Payout provayder imkoniyati va yurist tasdig'idan keyin. |
| D7 | 2026-12-31 | Platformadan tashqari to'lov | **Topuvchi mukofot uchun karta raqamini platformadan tashqarida yubormaydi.** | Matn maydonlarida (ariza, keyin chat) karta raqami / telefon naqshlari aniqlanadi va bloklanadi yoki yashiriladi; foydalanuvchiga platforma qoidasi tushuntiriladi. To'lovsiz aloqa faqat platforma ichidagi xavfsiz chat orqali (Phase 6). |
| D8 | 2026-12-31 | Xarita | **Leaflet + OpenStreetMap.** | Tile URL konfiguratsiyada (keyin o'z tile serveri yoki pullik provayderga o'tish oson), OSM atributsiyasi majburiy. Aniq nuqta ixtiyoriy va ommaviy ko'rinishda yaxlitlanadi (xavfsizlik). |

## Kutilayotgan qarorlar

| Mavzu | Nima kerak | Bosqich |
|-------|-----------|---------|
| Payout / qonuniy model | Topuvchiga pul o'tkazish: Payme'da payout/split imkoniyati bormi, platforma pulni ushlab turishi yuridik jihatdan mumkinmi (D6). Shartnoma va yurist xulosasi kerak. | Haqiqiy pul yoqilishidan oldin |
| Minimal komissiya | 10% (D5) dan tashqari minimal summa kerakmi (kichik mukofotlarda provayder xarajati). Hozir minimal mukofot 1 000 so'm. | Haqiqiy pul yoqilishidan oldin |
| Fiskalizatsiya | Payme cheki uchun IKPU kodi, QQS stavkasi va kim nomidan chek beriladi (platforma xizmati yoki mukofot). | Haqiqiy pul yoqilishidan oldin |
| Shaxsiy ma'lumotlar | O'zbekiston "Shaxsga doir ma'lumotlar to'g'risida"gi qonuniga muvofiqlik, ma'lumotlarni lokal saqlash talabi (hosting joyi). | Phase 8 dan oldin |
| Chatda boshqa kontaktlar | D7 karta va telefonni bloklaydi. Telegram/Instagram havolalari va `@username`, email manzillarini ham bloklash kerakmi? Variantlar: (a) faqat D7 — hozirgi holat; (b) havola va email'larni ham rad etish (noto'g'ri bloklash xavfi o'rtacha); (c) bloklamasdan ogohlantirish + moderatorga belgi. Tavsiya: (c), keyin statistikaga qarab (b). | Phase 7 dan oldin |
| Chat tarixini saqlash muddati | Xabarlar hozir cheksiz saqlanadi (nizo uchun dalil). Topshirishdan N oy keyin o'chirish yoki anonimlashtirish kerakmi (shaxsiy ma'lumotlar qonuni bilan birga)? | Phase 8 dan oldin |
| SMS provayderi | Telefonni tasdiqlash va SMS xabarnomalar (Eskiz, Play Mobile...). Telefon hozir ixtiyoriy va tasdiqlanmagan. | Phase 1 → kutilmoqda |
| Production email | SMTP provayderi va `topamiz.uz` domeni uchun SPF/DKIM. Kod SMTP orqali ishlaydi; dev'da Mailpit. | Phase 8 dan oldin |

## Texnik qarorlar (PO tasdig'i shart emas)

| # | Sana | Qaror | Sabab |
|---|------|-------|-------|
| T1 | 2026-12-31 | Dev S3: SeaweedFS (MinIO o'rniga) | MinIO ochiq Docker image'larni tarqatishni to'xtatgan. Kod S3 API'ga yozilgan, production'da istalgan S3-compatible xizmat ishlaydi. |
| T2 | 2026-12-31 | Access token faqat brauzer xotirasida, refresh — HttpOnly cookie | XSS orqali tokenni o'g'irlab, uzoq saqlash imkoni bo'lmaydi. |
| T3 | 2026-12-31 | Ommaviy profilda "Ali V." ko'rinishi | To'liq familiya va kontaktlar ommaga chiqmaydi. |
| T4 | 2026-12-31 | Ro'yxatdan o'tish darhol tizimga kiritadi (email keyin tasdiqlanadi) | Foydalanuvchi so'rovi: ro'yxatdan o'tgach login sahifasiga qaytmaslik. Narxi: band email uchun javob farq qiladi (201 / 202), ya'ni email mavjudligi bilinadi. Yumshatish: IP bo'yicha limit (15 daqiqada 10), band email egasiga xabar boradi, sessiya hech qachon berilmaydi. Tasdiqlanmagan hisob e'lon bera olmaydi. |
| T5 | 2026-12-31 | Hujjat va bank kartasi toifasidagi *topilgan* buyum rasmlari faqat topgan insonga ko'rinadi | Pasport/karta rasmi firibgarga egasi bo'lib ko'rinish uchun kerakli ma'lumotni beradi. Egalik Phase 4 da tasdiqlangach ko'rsatish mumkin. |
| T6 | 2026-12-31 | `lostitems`/`founditems` o'rniga bitta `listings` moduli (`kind` maydoni) | Maydonlar, holatlar va qidiruv bir xil; matching (Phase 3) ikkala turni bitta jadvaldan solishtiradi. |
| T7 | 2026-12-31 | Tillar: o'zbek (lotin, asosiy), rus, ingliz | O'zbekistonda eng keng ishlatiladigan tillar; kirill o'zbekcha keyinroq qo'shilishi mumkin. |
| T8 | 2026-12-31 | E'lon muddati 60 kun, egasi bir bosishda uzaytiradi | Eskirgan e'lonlar qidiruvni ifloslantirmaydi. |
| T9 | 2026-12-31 | Matching: qoidaga asoslangan, tushuntiriladigan ball (AI/rasmga tayanmaydi) | 8 omil: toifa 15, nom 20, tavsif 10, rang 12, brend 13, model 10, joy 12, sana 8 (jami 100, `MATCH_WEIGHTS` bilan o'zgaradi). Har omil ball, hukm va solishtirilgan ommaviy qiymatlarni qaytaradi. Maxfiy belgilar hech qachon o'qilmaydi. |
| T10 | 2026-12-31 | Ziddiyat jarimasi: rang/brend/model aniq farq qilsa ball ayriladi | Faqat toifa va sana mos kelgan "qora Samsung" ↔ "oq iPhone" kabi juftlar chegaradan o'tib ketmasligi uchun. Labelled testlar: to'g'ri juft birinchi o'rinda, noaniq/zid e'lonlar 50 dan past. |
| T11 | 2026-12-31 | Chegaralar: taklif ≥ 50 (`MATCH_MIN_SCORE`), email ≥ 70 (`MATCH_EMAIL_SCORE`) | Ilova ichidagi bildirishnoma har yangi taklifga; email faqat kuchli moslikka va bitta e'lon uchun 12 soatda ko'pi bilan bitta — spam bo'lmasligi uchun. |
| T12 | 2026-12-31 | Matching fon worker'da, outbox jadvali (`match_queue`) orqali | E'lon tranzaksiyasi bilan birga yoziladi — e'lon saqlansa, matching ham albatta ishlaydi; `SKIP LOCKED` bilan bir nechta API nusxasi xavfsiz. Xato bo'lsa backoff bilan 5 marta qayta urinadi. |
| T13 | 2026-12-31 | "Noto'g'ri moslik" shikoyati ball bilan saqlanadi va faqat shikoyatchi uchun yashiriladi | Ikkinchi tomon o'z qarorini o'zi qiladi; saqlangan ball og'irliklarni sozlash uchun ma'lumot beradi. Amal qilingan juftlar o'chirilmaydi (`outdated`). |
| T14 | 2026-12-31 | Ariza javoblari va dalil AES-256-GCM bilan shifrlanadi (`DATA_ENCRYPTION_KEY`) | Baza zaxira nusxasi yoki SQL kirish orqali maxfiy javoblar o'qilmasligi uchun. Production'da kalit majburiy; dev'da `JWT_SECRET` dan HKDF bilan hosil qilinadi (API ogohlantiradi). Kalitni yo'qotish = javoblarni yo'qotish, shuning uchun secret manager'da saqlanadi. |
| T15 | 2026-12-31 | Xavf belgilari faqat ogohlantirish; limitlar: 2 urinish / e'lon, 5 ariza / 7 kun, 5 rad / 30 kun → blok | Yangi foydalanuvchini avtomatik rad etish adolatsiz bo'lardi; qarorni topuvchi qiladi, moderator `flagged` ro'yxatni ko'radi. Limitlar takroriy firibgarlik va savollarni "terib ko'rish"ni to'xtatadi. |
| T16 | 2026-12-31 | E'lonning `private_details` hozircha shifrlanmagan (faqat API'da yashirin) | Mavjud ma'lumotlarni ko'chirish va qidiruvga ta'sirini alohida rejalashtirish kerak; Phase 8 dan oldin bajariladi. |
| T17 | 2026-12-31 | Ariza muddatlari: ko'rib chiqish 14 kun, javob 7 kun; moderator ko'rishi audit qilinadi | Arizalar cheksiz osilib qolmasligi uchun; muddat o'tsa `expired` va ikki tomon xabardor. Moderator javoblarni faqat nizo yoki flagged sabab bilan ochadi va har ochish jurnalga yoziladi. |
| T18 | 2026-12-31 | `RATE_LIMIT_MULTIPLIER` faqat E2E uchun (production'da 1 dan boshqasi rad etiladi) | To'liq E2E bitta IP dan ko'p akkaunt ochadi; limitlarni kodda o'chirish o'rniga sinovda kengaytiriladi. |
| T19 | 2026-12-31 | Payme adapteri `payments.Provider` + `payments.Ledger` orqali; callback har chaqiriqni bitta DB tranzaksiyada, Payme ID bo'yicha idempotent bajaradi | Click/Uzum keyin shu interfeys bilan qo'shiladi; qayta yuborilgan callback ikki marta pul hisoblamaydi. Faqat `PerformTransaction` to'lovni `paid` qiladi. |
| T20 | 2026-12-31 | Refund: platforma `refund_requested` belgilaydi, pulni xodim Payme kabinetida qaytaradi, `refunded` faqat Payme callback'idan | Merchant API'da platforma tomonidan refund boshlash metodi yo'q; holat provayder tasdig'isiz o'zgarmaydi. |
| T21 | 2026-12-31 | Komissiya `(amount × bps + 5000) / 10000` (half-up, butun tiyin), kelishuvda qotiriladi; limitlar 1 000 – 50 000 000 so'm, butun so'm, ≤10 taklif, komissiya ≤30% | Tiyin aniqligi saqlanadi, topuvchi kelishuv paytida aniq summani ko'radi; stavka o'zgarishi eski kelishuvlarga ta'sir qilmaydi. |
| T22 | 2026-12-31 | Karta raqami: Luhn + ma'lum IIN prefiksi (Uzcard, Humo, Visa, Mastercard, Mir, UnionPay, JCB) va butun raqam guruhlari; maxfiy javoblarda faqat karta tekshiriladi | Noto'g'ri bloklashni kamaytiradi (IMEI, seriya raqamlari). D7 ni amalga oshiradi. |
| T23 | 2026-12-31 | Real vaqt: Postgres `LISTEN/NOTIFY` + WebSocket (`coder/websocket`), Redis pub/sub emas | `pg_notify` tranzaksiya bilan birga commit bo'ladi — bekor qilingan amal hodisa yubormaydi; bir nechta API nusxasi qo'shimcha infratuzilmasiz ishlaydi. Hodisa faqat ishora, ma'lumot REST orqali olinadi (8000 bayt chegarasi muammo emas). |
| T24 | 2026-12-31 | WebSocket'ga 30 soniyalik HMAC ticket bilan ulanish | Brauzer WebSocket'ga Authorization header qo'ya olmaydi; access token URL'da proxy loglariga tushishi mumkin. Ticket sessiyani nomlaydi va sessiya ulanishda hamda har 2 daqiqada qayta tekshiriladi. |
| T25 | 2026-12-31 | Chat faqat tasdiqlangan arizada; tasdiq bekor qilinsa faqat o'qish uchun qoladi | Egalik tasdig'idan oldin aloqa firibgarlikka yo'l ochadi (qoida 3). Yopilgan chat tarixi moderator uchun dalil. |
| T26 | 2026-12-31 | Topshirish: kodni ega ko'radi, topuvchi kiritadi, so'ng ega alohida tasdiqlaydi; avtomatik yakunlash yo'q | Kod buyumni olayotgan odam tasdiqlangan ega ekanini isbotlaydi; ikki tomon aniq tasdiqlaydi (qoida 10). Kod shifrlangan, 72 soat, 5 xato → blok. Ega tasdiqlamasa holat `handed_over` da qoladi (nizo/moderator — Phase 7). |
| T27 | 2026-12-31 | Kelishilgan-u to'lanmagan mukofot topshirishni bloklaydi | Aks holda ega buyumni olib, to'lamasligi mumkin. Topuvchi bepul qaytarishni tanlashi yoki ega taklifni bekor qilishi bilan blok yechiladi (D3). |
