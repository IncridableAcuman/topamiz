package i18n

type entry struct{ ru, en string }

// catalog maps Uzbek source messages to Russian and English.
var catalog = map[string]entry{
	// platform / httpx
	"Topilmadi":                                               {"Не найдено", "Not found"},
	"Bu usul qo'llab-quvvatlanmaydi":                          {"Метод не поддерживается", "Method not allowed"},
	"Nimadir xato ketdi. Keyinroq urinib ko'ring":             {"Что-то пошло не так. Попробуйте позже", "Something went wrong. Please try again later"},
	"So'rov tanasi noto'g'ri formatda":                        {"Неверный формат тела запроса", "Malformed request body"},
	"So'rov hajmi juda katta":                                 {"Слишком большой запрос", "Request is too large"},
	"Content-Type application/json bo'lishi kerak":            {"Content-Type должен быть application/json", "Content-Type must be application/json"},
	"So'rov manbasi ishonchli emas":                           {"Недоверенный источник запроса", "Untrusted request origin"},
	"Ma'lumotlar noto'g'ri kiritilgan":                        {"Проверьте введённые данные", "Please check the highlighted fields"},
	"Juda ko'p urinish. Birozdan keyin qayta urinib ko'ring.": {"Слишком много попыток. Повторите чуть позже.", "Too many attempts. Please try again shortly."},

	// auth
	"Tizimga kiring":                  {"Войдите в систему", "Please sign in"},
	"Bu amal uchun ruxsat yo'q":       {"Недостаточно прав для этого действия", "You are not allowed to do this"},
	"Hisobingiz vaqtincha cheklangan": {"Ваш аккаунт временно ограничен", "Your account is temporarily restricted"},
	"Email yoki parol noto'g'ri":      {"Неверный email или пароль", "Incorrect email or password"},
	"Juda ko'p muvaffaqiyatsiz urinish. 15 daqiqadan keyin qayta urinib ko'ring.": {"Слишком много неудачных попыток. Повторите через 15 минут.", "Too many failed attempts. Try again in 15 minutes."},
	"Hisobingiz cheklangan. Qo'llab-quvvatlash xizmatiga murojaat qiling.":        {"Ваш аккаунт ограничен. Обратитесь в службу поддержки.", "Your account is restricted. Please contact support."},
	"Sessiya muddati tugagan. Qaytadan kiring.":                                   {"Сессия истекла. Войдите снова.", "Your session has expired. Please sign in again."},
	"Sessiya yangilanmoqda, qayta urinib ko'ring":                                 {"Сессия обновляется, повторите попытку", "Session is being refreshed, please retry"},
	"Havola yaroqsiz yoki muddati tugagan":                                        {"Ссылка недействительна или устарела", "The link is invalid or has expired"},
	"Juda ko'p so'rov. Birozdan keyin qayta urinib ko'ring.":                      {"Слишком много запросов. Повторите чуть позже.", "Too many requests. Please try again shortly."},
	"Sessiya topilmadi":                                                          {"Сессия не найдена", "Session not found"},
	"Joriy parol noto'g'ri":                                                      {"Неверный текущий пароль", "Current password is incorrect"},
	"Yangi parol eskisidan farq qilishi kerak":                                   {"Новый пароль должен отличаться от старого", "The new password must differ from the old one"},
	"Ushbu email bo'yicha ko'rsatmalarni emailingizga yubordik":                  {"Мы отправили инструкции на этот email", "We have sent instructions to this email"},
	"Tasdiqlash havolasi qayta yuborildi":                                        {"Ссылка для подтверждения отправлена повторно", "The verification link has been resent"},
	"Agar bu email ro'yxatdan o'tgan bo'lsa, parolni tiklash havolasi yuborildi": {"Если этот email зарегистрирован, мы отправили ссылку для сброса пароля", "If this email is registered, a password reset link has been sent"},
	"Avval emailingizni tasdiqlang":                                              {"Сначала подтвердите email", "Please verify your email first"},

	// validation
	"Majburiy maydon":         {"Обязательное поле", "This field is required"},
	"Juda qisqa":              {"Слишком коротко", "Too short"},
	"Juda uzun":               {"Слишком длинно", "Too long"},
	"Email manzili noto'g'ri": {"Неверный адрес email", "Invalid email address"},
	"Parol kamida 8 ta belgidan iborat bo'lishi kerak": {"Пароль должен содержать не менее 8 символов", "Password must be at least 8 characters"},
	"Parol juda uzun": {"Пароль слишком длинный", "Password is too long"},
	"Parolda kamida bitta harf va bitta raqam bo'lishi kerak":  {"Пароль должен содержать хотя бы одну букву и одну цифру", "Password must contain at least one letter and one digit"},
	"Telefon raqami +998XXXXXXXXX ko'rinishida bo'lishi kerak": {"Номер телефона должен быть в формате +998XXXXXXXXX", "Phone number must look like +998XXXXXXXXX"},
	"Noto'g'ri qiymat":                    {"Недопустимое значение", "Invalid value"},
	"Noto'g'ri sana":                      {"Неверная дата", "Invalid date"},
	"Sana kelajakda bo'lishi mumkin emas": {"Дата не может быть в будущем", "The date cannot be in the future"},

	// users
	"Foydalanuvchi topilmadi": {"Пользователь не найден", "User not found"},
	"Rasm topilmadi":          {"Изображение не найдено", "Image not found"},
	"O'z hisobingiz rolini yoki holatini o'zgartira olmaysiz":                                   {"Нельзя менять роль или статус собственного аккаунта", "You cannot change your own role or status"},
	"Bu raqamni ishlatib bo'lmaydi":                                                             {"Этот номер нельзя использовать", "This number cannot be used"},
	"Rasm JPEG, PNG yoki WebP formatida, kamida 64×64 piksel va 5 MB dan kichik bo'lishi kerak": {"Изображение должно быть в формате JPEG, PNG или WebP, не меньше 64×64 пикселей и не больше 5 МБ", "The image must be JPEG, PNG or WebP, at least 64×64 pixels and under 5 MB"},
	"Noma'lum rol":   {"Неизвестная роль", "Unknown role"},
	"Noma'lum holat": {"Неизвестный статус", "Unknown status"},
	"Noma'lum til":   {"Неизвестный язык", "Unknown language"},

	// listings
	"E'lon topilmadi":              {"Объявление не найдено", "Listing not found"},
	"Moslik topilmadi":             {"Совпадение не найдено", "Match not found"},
	"Juda ko'p qiymat":             {"Слишком много значений", "Too many values"},
	"Bu e'lon sizga tegishli emas": {"Это объявление вам не принадлежит", "This listing does not belong to you"},
	"Bugun juda ko'p e'lon joyladingiz. Ertaga qayta urinib ko'ring.": {"Сегодня вы разместили слишком много объявлений. Попробуйте завтра.", "You have posted too many listings today. Please try again tomorrow."},
	"Bu e'lonni o'zgartirib bo'lmaydi":                                {"Это объявление нельзя изменить", "This listing cannot be changed"},
	"E'lon faol emas":                                                 {"Объявление неактивно", "The listing is not active"},
	"Ko'pi bilan 6 ta rasm yuklash mumkin":                            {"Можно загрузить не более 6 фотографий", "You can upload up to 6 photos"},
	"Rasm JPEG, PNG yoki WebP formatida, kamida 200×200 piksel va 10 MB dan kichik bo'lishi kerak": {"Фото должно быть в формате JPEG, PNG или WebP, не меньше 200×200 пикселей и не больше 10 МБ", "The photo must be JPEG, PNG or WebP, at least 200×200 pixels and under 10 MB"},
}
