package matching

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

// matchEmail tells a listing owner about a new suggestion. It names public
// titles only and says plainly that a score is not proof of ownership.
func matchEmail(l i18n.Lang, to, fullName, side, mine, other string, score int, link string) mailer.Message {
	name := ""
	if f := strings.Fields(fullName); len(f) > 0 {
		name = f[0]
	}
	hello := pick(l, "Assalomu alaykum", "Здравствуйте", "Hello")
	if name != "" {
		hello += ", " + name
	}
	var subject, lead string
	if side == "lost" {
		subject = pick(l, "Yo'qolgan buyumingizga o'xshash topilma bor — TOPAMIZ", "Похоже, вашу вещь нашли — TOPAMIZ", "Someone may have found your item — TOPAMIZ")
		lead = pick(l,
			"«%s» e'loningizga mos kelishi mumkin bo'lgan topilma e'lon qilindi: «%s» (moslik %d%%).",
			"Появилось объявление о находке, которая может совпадать с вашим «%s»: «%s» (совпадение %d%%).",
			"A found item may match your listing “%s”: “%s” (%d%% match).")
	} else {
		subject = pick(l, "Topgan buyumingiz egasi topilgan bo'lishi mumkin — TOPAMIZ", "Возможно, нашёлся владелец вашей находки — TOPAMIZ", "The owner of your find may be here — TOPAMIZ")
		lead = pick(l,
			"«%s» topilmangizga mos kelishi mumkin bo'lgan yo'qotish e'loni bor: «%s» (moslik %d%%).",
			"Есть объявление о потере, которое может совпадать с вашей находкой «%s»: «%s» (совпадение %d%%).",
			"A lost-item listing may match your find “%s”: “%s” (%d%% match).")
	}
	body := hello + "!\n\n" + fmt.Sprintf(lead, mine, other, score) + "\n\n" +
		pick(l, "Batafsil ko'rish: ", "Подробнее: ", "See why: ") + link + "\n\n" +
		pick(l,
			"Bu algoritm taklifi, egalikning isboti emas. Buyum egasi tasdiqlash savollari orqali aniqlanadi. Telefon raqamingizni hech kimga bermang.",
			"Это подсказка алгоритма, а не доказательство владения. Владелец подтверждается проверочными вопросами. Не сообщайте никому свой номер телефона.",
			"This is an automatic suggestion, not proof of ownership. Ownership is confirmed through verification questions. Never share your phone number.") +
		pick(l, "\n\nHurmat bilan,\nTOPAMIZ jamoasi", "\n\nС уважением,\nкоманда TOPAMIZ", "\n\nBest regards,\nThe TOPAMIZ team")
	return mailer.Message{To: to, Subject: subject, Text: body}
}
