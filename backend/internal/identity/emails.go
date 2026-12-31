package identity

import (
	"strings"

	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
	"github.com/topamiz/topamiz/backend/internal/platform/mailer"
)

func trimName(s string) string { return strings.Join(strings.Fields(s), " ") }

func firstName(full string) string {
	if f := strings.Fields(full); len(f) > 0 {
		return f[0]
	}
	return ""
}

func lang(s string) i18n.Lang {
	if i18n.Valid(s) {
		return i18n.Lang(s)
	}
	return i18n.UZ
}

// pick returns the text for l from a uz/ru/en triple.
func pick(l i18n.Lang, uz, ru, en string) string {
	switch l {
	case i18n.RU:
		return ru
	case i18n.EN:
		return en
	}
	return uz
}

func hello(l i18n.Lang, name string) string {
	n := firstName(name)
	if n == "" {
		return pick(l, "Assalomu alaykum!", "Здравствуйте!", "Hello!")
	}
	return pick(l, "Assalomu alaykum, ", "Здравствуйте, ", "Hello, ") + n + "!"
}

func signature(l i18n.Lang, ignoreHint bool) string {
	s := pick(l, "\n\nHurmat bilan,\nTOPAMIZ jamoasi", "\n\nС уважением,\nкоманда TOPAMIZ", "\n\nBest regards,\nThe TOPAMIZ team")
	if ignoreHint {
		s += pick(l,
			"\n\nAgar bu so'rovni siz yubormagan bo'lsangiz, ushbu xatni e'tiborsiz qoldiring.",
			"\n\nЕсли вы не отправляли этот запрос, просто проигнорируйте письмо.",
			"\n\nIf you did not make this request, you can safely ignore this email.")
	}
	return s
}

func emailVerify(l i18n.Lang, to, name, link string) mailer.Message {
	return mailer.Message{
		To:      to,
		Subject: pick(l, "Emailingizni tasdiqlang — TOPAMIZ", "Подтвердите email — TOPAMIZ", "Confirm your email — TOPAMIZ"),
		Text: hello(l, name) + "\n\n" +
			pick(l,
				"TOPAMIZ'da ro'yxatdan o'tganingiz uchun rahmat. Email manzilingizni tasdiqlash uchun quyidagi havolani oching:",
				"Спасибо за регистрацию в TOPAMIZ. Чтобы подтвердить email, откройте ссылку:",
				"Thanks for signing up for TOPAMIZ. Open the link below to confirm your email address:") +
			"\n\n" + link + "\n\n" +
			pick(l, "Havola 24 soat amal qiladi.", "Ссылка действует 24 часа.", "The link is valid for 24 hours.") + signature(l, true),
	}
}

func emailAccountExists(l i18n.Lang, to, appURL string) mailer.Message {
	return mailer.Message{
		To:      to,
		Subject: pick(l, "Sizda allaqachon TOPAMIZ hisobi bor", "У вас уже есть аккаунт TOPAMIZ", "You already have a TOPAMIZ account"),
		Text: hello(l, "") + "\n\n" +
			pick(l,
				"Kimdir ushbu email bilan TOPAMIZ'da ro'yxatdan o'tishga urindi, lekin bu manzil bilan hisob allaqachon mavjud.",
				"Кто-то пытался зарегистрироваться в TOPAMIZ с этим email, но аккаунт с этим адресом уже существует.",
				"Someone tried to sign up for TOPAMIZ with this email, but an account with this address already exists.") +
			"\n\n" + pick(l, "Kirish: ", "Вход: ", "Sign in: ") + appURL + "/login\n" +
			pick(l, "Parolni unutgan bo'lsangiz: ", "Если вы забыли пароль: ", "Forgot your password? ") + appURL + "/forgot-password" + signature(l, true),
	}
}

func emailReset(l i18n.Lang, to, name, link string) mailer.Message {
	return mailer.Message{
		To:      to,
		Subject: pick(l, "Parolni tiklash — TOPAMIZ", "Сброс пароля — TOPAMIZ", "Reset your password — TOPAMIZ"),
		Text: hello(l, name) + "\n\n" +
			pick(l,
				"Parolni tiklash so'rovi olindi. Yangi parol o'rnatish uchun havolani oching:",
				"Мы получили запрос на сброс пароля. Чтобы задать новый пароль, откройте ссылку:",
				"We received a request to reset your password. Open the link to set a new one:") +
			"\n\n" + link + "\n\n" +
			pick(l, "Havola 1 soat amal qiladi va faqat bir marta ishlatiladi.", "Ссылка действует 1 час и работает только один раз.", "The link is valid for 1 hour and works only once.") +
			signature(l, true),
	}
}

func emailPasswordChanged(l i18n.Lang, to, name, appURL string) mailer.Message {
	return mailer.Message{
		To:      to,
		Subject: pick(l, "Parolingiz o'zgartirildi — TOPAMIZ", "Ваш пароль изменён — TOPAMIZ", "Your password was changed — TOPAMIZ"),
		Text: hello(l, name) + "\n\n" +
			pick(l,
				"TOPAMIZ hisobingiz paroli hozirgina o'zgartirildi va boshqa qurilmalardagi sessiyalar yopildi.",
				"Пароль вашего аккаунта TOPAMIZ только что изменён, сеансы на других устройствах завершены.",
				"The password for your TOPAMIZ account was just changed and sessions on other devices were signed out.") +
			"\n\n" +
			pick(l, "Agar buni siz qilmagan bo'lsangiz, darhol parolni tiklang: ", "Если это были не вы, немедленно сбросьте пароль: ", "If this wasn't you, reset your password now: ") +
			appURL + "/forgot-password" + signature(l, false),
	}
}
