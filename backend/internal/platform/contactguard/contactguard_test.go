package contactguard

import "testing"

func TestFind(t *testing.T) {
	cases := map[string]string{
		"Kartamga tashlang: 8600 1234 5678 9012":      Card, // Luhn-valid
		"9860-1201-0000-0005 humo":                    Card,
		"4111111111111111":                            Card,
		"raqamim +998 90 123 45 67 qo'ng'iroq qiling": Phone,
		"998901234567":                                Phone,
		"(93) 555-12-34 ga yozing":                    Phone,
		"90 123 45 67":                                Phone,
		"IMEI 356938035643809":                        "", // 15 digits: an answer, not a card
		"8600 1234 5678 9013":                         "", // not Luhn-valid
		"Qora Samsung S23, 128 GB, 2023-yil":          "",
		"Mukofot 100 000 so'm":                        "",
		"Seriya raqami 12345678":                      "",
		"Qora Samsung 17987022851257498":              "", // Luhn-valid 17 digits, no card prefix (an E2E run id)
		"":                                            "",
	}
	for in, want := range cases {
		if got := Find(in); got != want {
			t.Errorf("Find(%q) = %q, want %q", in, got, want)
		}
	}
	if !FindCard("8600123456789012") || FindCard("+998 90 123 45 67") {
		t.Error("FindCard: cards only")
	}
}
