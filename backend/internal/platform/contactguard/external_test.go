package contactguard

import "testing"

func TestFindExternal(t *testing.T) {
	cases := map[string]string{
		"telegramdan yozing t.me/alijon_uz":        Telegram,
		"menga @alijon_uz ga yozing":               Telegram,
		"https://telegram.me/joinchat/abc":         Telegram,
		"instagram.com/ali.valiyev da bor":         Instagram,
		"wa.me/998901234567":                       WhatsApp,
		"pochta: ali.valiyev@gmail.com":            Email,
		"rasmlar https://example.com/photo.jpg da": Link,
		"www.olx.uz dagi e'lonim":                  Link,
		// Ordinary messages pass.
		"Ertaga soat 15:00 da metro yonida uchrashamiz": "",
		"Telefon qora rangda, orqasida @ belgisi bor":   "",
		"Narxi 50.000 so'm, kelishamiz":                 "",
		"Rahmat! Juda xursandman :)":                    "",
		"Telegram ishlatmayman, shu yerda yozing":       "",
		"Chorsu bozori, 3-qator":                        "",
	}
	for in, want := range cases {
		if got := FindExternal(in); got != want {
			t.Errorf("FindExternal(%q) = %q, want %q", in, got, want)
		}
	}
}
