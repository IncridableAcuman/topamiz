// Package textnorm folds free text for search and matching: lower case,
// Cyrillic (Uzbek and Russian) transliterated to Uzbek Latin, apostrophe
// variants dropped, punctuation turned into spaces. "Телефон", "TELEFON"
// and "telefon" all fold to "telefon"; "Ko‘k", "ko'k" and "кўк" to "kok".
package textnorm

import (
	"strings"
	"unicode"
)

var cyr = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "yo", 'ж': "j", 'з': "z",
	'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r",
	'с': "s", 'т': "t", 'у': "u", 'ф': "f", 'х': "x", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sh",
	'ъ': "", 'ы': "i", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
	// Uzbek Cyrillic
	'ў': "o", 'қ': "q", 'ғ': "g", 'ҳ': "h",
}

// Apostrophe-like marks used in Uzbek Latin (o‘, g‘, ma’no). Dropped so that
// every spelling of o‘/g‘ compares equal.
var apostrophes = map[rune]bool{'\'': true, '‘': true, '’': true, 'ʻ': true, 'ʼ': true, '`': true, '´': true}

// Fold returns the normalized text: lower-case Latin words separated by
// single spaces.
func Fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	space := true
	for _, r := range strings.ToLower(s) {
		switch {
		case apostrophes[r]:
			continue
		case r >= 'а' && r <= 'я' || r == 'ё' || r == 'ў' || r == 'қ' || r == 'ғ' || r == 'ҳ':
			b.WriteString(cyr[r])
			space = false
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			space = false
		default:
			if !space {
				b.WriteByte(' ')
				space = true
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// Tokens folds s and splits it into words.
func Tokens(s string) []string { return strings.Fields(Fold(s)) }
