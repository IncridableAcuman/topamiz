package claims

import (
	"fmt"
	"strings"

	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
	"github.com/topamiz/topamiz/backend/internal/platform/mailer"
)

func pick(l i18n.Lang, uz, ru, en string) string {
	switch l {
	case i18n.RU:
		return ru
	case i18n.EN:
		return en
	}
	return uz
}

// claimEmail is a short, localized notice about a claim event. It names the
// public listing title only — never answers, proof or contact details.
func claimEmail(l i18n.Lang, to, fullName, kind, title, link string) (mailer.Message, bool) {
	name := ""
	if f := strings.Fields(fullName); len(f) > 0 {
		name = f[0]
	}
	hello := pick(l, "Assalomu alaykum", "Здравствуйте", "Hello")
	if name != "" {
		hello += ", " + name
	}
	var subject, lead string
	switch kind {
	case KindNew:
		subject = pick(l, "Topilmangizga egalik arizasi keldi — TOPAMIZ", "Заявка на владение вашей находкой — TOPAMIZ", "New ownership claim on your find — TOPAMIZ")
		lead = pick(l, "Kimdir «%s» buyumi o'ziniki ekanini aytmoqda. Javoblarini maxfiy belgilaringiz bilan solishtirib, tasdiqlang yoki rad eting.",
			"Кто-то утверждает, что «%s» принадлежит ему. Сравните ответы с секретными приметами и подтвердите или отклоните заявку.",
			"Someone says “%s” is theirs. Compare their answers with the secret details and approve or reject the claim.")
	case KindInfoRequested:
		subject = pick(l, "Topgan inson qo'shimcha savol berdi — TOPAMIZ", "Нашедший задал дополнительные вопросы — TOPAMIZ", "The finder has more questions — TOPAMIZ")
		lead = pick(l, "«%s» bo'yicha arizangizga qo'shimcha savollar bor. Muddat tugashidan oldin javob bering.",
			"По вашей заявке на «%s» есть дополнительные вопросы. Ответьте до истечения срока.",
			"There are follow-up questions on your claim for “%s”. Please answer before it expires.")
	case KindApproved:
		subject = pick(l, "Arizangiz tasdiqlandi — TOPAMIZ", "Ваша заявка подтверждена — TOPAMIZ", "Your claim was approved — TOPAMIZ")
		lead = pick(l, "Topgan inson «%s» sizniki ekanini tasdiqladi. Keyingi qadam — platforma ichida xavfsiz kelishish va topshirish.",
			"Нашедший подтвердил, что «%s» ваша. Дальше — безопасная договорённость и передача внутри платформы.",
			"The finder confirmed that “%s” is yours. Next: arrange a safe handover on the platform.")
	case KindRejected:
		subject = pick(l, "Arizangiz rad etildi — TOPAMIZ", "Ваша заявка отклонена — TOPAMIZ", "Your claim was rejected — TOPAMIZ")
		lead = pick(l, "«%s» bo'yicha arizangiz rad etildi. Qaror noto'g'ri deb hisoblasangiz, ariza sahifasida nizo ochishingiz mumkin.",
			"Ваша заявка на «%s» отклонена. Если считаете решение ошибочным, откройте спор на странице заявки.",
			"Your claim for “%s” was rejected. If you think this is wrong, you can open a dispute on the claim page.")
	default:
		return mailer.Message{}, false
	}
	body := hello + "!\n\n" + fmt.Sprintf(lead, title) + "\n\n" + pick(l, "Ariza: ", "Заявка: ", "Claim: ") + link + "\n\n" +
		pick(l, "Telefon raqamingiz yoki maxfiy ma'lumotlarni hech kimga bermang — barcha muloqot platforma orqali.",
			"Не сообщайте никому номер телефона и секретные данные — всё общение через платформу.",
			"Never share your phone number or secret details — all communication stays on the platform.") +
		pick(l, "\n\nHurmat bilan,\nTOPAMIZ jamoasi", "\n\nС уважением,\nкоманда TOPAMIZ", "\n\nBest regards,\nThe TOPAMIZ team")
	return mailer.Message{To: to, Subject: subject, Text: body}, true
}
