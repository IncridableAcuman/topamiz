package identity

import (
	"strings"

	"github.com/topamiz/topamiz/backend/internal/platform/mailer"
)

const signature = "\n\nHurmat bilan,\nTOPAMIZ jamoasi\n\nAgar bu so'rovni siz yubormagan bo'lsangiz, ushbu xatni e'tiborsiz qoldiring."

func trimName(s string) string { return strings.Join(strings.Fields(s), " ") }

func firstName(full string) string {
	if f := strings.Fields(full); len(f) > 0 {
		return f[0]
	}
	return ""
}

func emailVerify(to, name, link string) mailer.Message {
	return mailer.Message{
		To:      to,
		Subject: "Emailingizni tasdiqlang — TOPAMIZ",
		Text: "Assalomu alaykum, " + firstName(name) + "!\n\n" +
			"TOPAMIZ'da ro'yxatdan o'tganingiz uchun rahmat. Email manzilingizni tasdiqlash uchun quyidagi havolani oching:\n\n" +
			link + "\n\nHavola 24 soat amal qiladi." + signature,
	}
}

func emailAccountExists(to, appURL string) mailer.Message {
	return mailer.Message{
		To:      to,
		Subject: "Sizda allaqachon TOPAMIZ hisobi bor",
		Text: "Assalomu alaykum!\n\n" +
			"Kimdir ushbu email bilan TOPAMIZ'da ro'yxatdan o'tishga urindi, lekin bu manzil bilan hisob allaqachon mavjud.\n\n" +
			"Kirish: " + appURL + "/login\nParolni unutgan bo'lsangiz: " + appURL + "/forgot-password" + signature,
	}
}

func emailReset(to, name, link string) mailer.Message {
	return mailer.Message{
		To:      to,
		Subject: "Parolni tiklash — TOPAMIZ",
		Text: "Assalomu alaykum, " + firstName(name) + "!\n\n" +
			"Parolni tiklash so'rovi olindi. Yangi parol o'rnatish uchun havolani oching:\n\n" +
			link + "\n\nHavola 1 soat amal qiladi va faqat bir marta ishlatiladi." + signature,
	}
}

func emailPasswordChanged(to, name, appURL string) mailer.Message {
	return mailer.Message{
		To:      to,
		Subject: "Parolingiz o'zgartirildi — TOPAMIZ",
		Text: "Assalomu alaykum, " + firstName(name) + "!\n\n" +
			"TOPAMIZ hisobingiz paroli hozirgina o'zgartirildi va boshqa qurilmalardagi sessiyalar yopildi.\n\n" +
			"Agar buni siz qilmagan bo'lsangiz, darhol parolni tiklang: " + appURL + "/forgot-password\n\nHurmat bilan,\nTOPAMIZ jamoasi",
	}
}
