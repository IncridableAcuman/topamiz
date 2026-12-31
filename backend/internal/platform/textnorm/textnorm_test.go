package textnorm

import (
	"reflect"
	"testing"
)

func TestFold(t *testing.T) {
	cases := map[string]string{
		"Телефон":                "telefon",
		"TELEFON!!":              "telefon",
		"Ko‘k g‘ilof":            "kok gilof",
		"ko'k  g`ilof":           "kok gilof",
		"кўк ғилоф":              "kok gilof",
		"Чёрный Samsung, S23":    "chyorniy samsung s23",
		"Щётка — 2 шт.":          "shyotka 2 sht",
		"  ":                     "",
		"Qo'ng'iroq (iPhone 15)": "qongiroq iphone 15",
	}
	for in, want := range cases {
		if got := Fold(in); got != want {
			t.Errorf("Fold(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTokens(t *testing.T) {
	if got := Tokens("Qora, iPhone-15"); !reflect.DeepEqual(got, []string{"qora", "iphone", "15"}) {
		t.Fatalf("got %v", got)
	}
}

func TestColours(t *testing.T) {
	for _, w := range []string{"qora", Fold("Чёрный"), "black"} {
		if c, ok := Colour(w); !ok || c != "black" {
			t.Errorf("Colour(%q) = %q", w, c)
		}
	}
	if !ColoursSimilar("grey", "silver") || ColoursSimilar("red", "green") {
		t.Fatal("similar colours")
	}
	if ws := ColourWords("white"); len(ws) < 3 {
		t.Fatalf("white → %v", ws)
	}
}
