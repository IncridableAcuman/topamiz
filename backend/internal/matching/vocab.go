package matching

import (
	"strings"

	"github.com/topamiz/topamiz/backend/internal/platform/textnorm"
)

// Vocabulary is folded (textnorm.Fold): lower-case Uzbek Latin, Cyrillic
// transliterated, apostrophes removed.

var stopwords = set(
	// uz
	"va", "bilan", "bir", "ta", "dona", "eski", "yangi", "yoqotdim", "yoqotildi", "yoqoldi", "yoqolgan",
	"topildi", "topdim", "topilgan", "topib", "oldim", "ichida", "yonida", "uchun", "bor", "edi", "ham",
	"men", "mening", "meni", "iltimos", "rangli", "rang", "kim", "joyda", "joyi", "atrofida", "kuni",
	// ru (folded)
	"i", "v", "na", "s", "u", "po", "iz", "dlya", "ne", "poteryal", "poteryala", "poteryan", "poteryana",
	"nashel", "nashla", "nayden", "naydena", "naydeno", "moy", "moya", "moe", "ryadom", "okolo", "tsveta",
	// en
	"the", "a", "an", "and", "with", "of", "in", "on", "at", "lost", "found", "my", "near", "color", "colour",
)

func coloursSimilar(a, b string) bool { return textnorm.ColoursSimilar(a, b) }

// brands maps product names and aliases to a canonical brand.
var brands = func() map[string]string {
	m := map[string]string{}
	add := func(b string, words ...string) {
		m[b] = b
		for _, w := range words {
			m[w] = b
		}
	}
	add("apple", "iphone", "ipad", "macbook", "airpods", "imac", "aypfon", "ayfon")
	add("samsung", "galaxy", "samsunk")
	add("xiaomi", "redmi", "poco", "shaomi", "syaomi")
	add("huawei", "xuavey", "huavey")
	for _, b := range []string{"honor", "oppo", "vivo", "realme", "nokia", "tecno", "infinix", "oneplus", "google", "pixel",
		"lenovo", "hp", "dell", "asus", "acer", "msi", "sony", "jbl", "casio", "rolex", "nike", "adidas", "puma",
		"zara", "artel", "canon", "nikon", "logitech", "garmin", "fitbit", "amazfit", "anker", "toshiba", "lg"} {
		add(b)
	}
	m["pixel"] = "google"
	return m
}()

// Model qualifiers that matter when comparing models ("15" vs "15 pro").
var modelWords = set("pro", "max", "plus", "mini", "ultra", "lite", "air", "note", "fold", "flip")

// Related categories score half: people file a card holder under wallets
// or cards, a smartwatch under phones or electronics.
var relatedCategories = map[string][]string{
	"phones":      {"electronics"},
	"electronics": {"phones"},
	"wallets":     {"bank-cards", "documents", "bags"},
	"bank-cards":  {"wallets", "documents"},
	"documents":   {"wallets", "bank-cards", "bags"},
	"bags":        {"wallets", "documents"},
	"clothing":    {"kids"},
	"kids":        {"clothing", "transport"},
	"transport":   {"kids"},
}

const otherCategory = "other"

func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

// Light Uzbek/Russian stemming: drop frequent endings so "telefonim",
// "telefonni", "telefonlar" all become "telefon".
var suffixes = []string{"larimiz", "laringiz", "larini", "larim", "lari", "lar", "ingiz", "ning", "imiz", "dagi", "dan", "ni", "im", "ga", "da", "si", "i"}

func stem(w string) string {
	for _, s := range suffixes {
		if len(w)-len(s) >= 4 && strings.HasSuffix(w, s) {
			return w[:len(w)-len(s)]
		}
	}
	return w
}
