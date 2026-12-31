// Package contactguard finds payment card numbers and phone numbers in free
// text. Rewards are paid only through the platform and people talk only via
// the platform (D7), so such text is refused before it is stored.
package contactguard

import (
	"regexp"
	"strconv"
	"strings"
)

// Kind of contact detail found.
const (
	Card  = "card"
	Phone = "phone"
)

var (
	// Digit runs with optional single spaces, dashes or dots between digits.
	digitRun   = regexp.MustCompile(`\d(?:[ \-.]?\d){12,40}`)
	separators = regexp.MustCompile(`[ \-.]`)
	// +998 90 123 45 67, 998901234567, (90) 123-45-67, 90 123 45 67.
	phoneIntl  = regexp.MustCompile(`(?:\+|\b)998[ \-]?\(?\d{2}\)?[ \-]?\d{3}[ \-]?\d{2}[ \-]?\d{2}\b`)
	phoneLocal = regexp.MustCompile(`(?:^|[^\d])\(?(20|33|50|55|77|88|90|91|93|94|95|97|98|99)\)?[ \-]\d{3}[ \-]?\d{2}[ \-]?\d{2}(?:$|[^\d])`)
)

// Find reports the first kind of contact detail in s, or "".
// Card numbers are 16–19 digit Luhn-valid runs (Uzcard, Humo, Visa,
// Mastercard); a 15-digit IMEI is not a card and is allowed, because it is a
// legitimate answer to a verification question.
func Find(s string) string {
	if FindCard(s) {
		return Card
	}
	if phoneIntl.MatchString(s) || phoneLocal.MatchString(s) {
		return Phone
	}
	return ""
}

// FindCard reports only card numbers: for private fields where a phone-like
// serial number may be a genuine answer.
func FindCard(s string) bool {
	for _, m := range digitRun.FindAllString(s, -1) {
		// Groups as written ("8600 1234 5678 9012"); a card is a run of
		// consecutive whole groups, so digits of a longer serial number are
		// never sliced into a false match.
		groups := separators.Split(m, -1)
		for i := range groups {
			d := ""
			for j := i; j < len(groups) && len(d) < 19; j++ {
				if d += groups[j]; len(d) >= 16 && len(d) <= 19 && cardPrefix(d) && luhn(d) {
					return true
				}
			}
		}
	}
	return false
}

// cardPrefix reports whether d starts like a payment card issued in or
// accepted in Uzbekistan (IIN ranges), so long serial numbers that happen
// to pass the Luhn check are not mistaken for cards.
func cardPrefix(d string) bool {
	p2, _ := strconv.Atoi(d[:2])
	p4, _ := strconv.Atoi(d[:4])
	switch {
	case p4 == 8600 || p4 == 5614: // Uzcard
		return true
	case p4 == 9860: // Humo
		return true
	case d[0] == '4': // Visa
		return true
	case p2 >= 51 && p2 <= 55, p4 >= 2221 && p4 <= 2720: // Mastercard
		return true
	case p4 >= 2200 && p4 <= 2204: // Mir
		return true
	case p2 == 62: // UnionPay
		return true
	case p4 >= 3528 && p4 <= 3589: // JCB
		return true
	}
	return false
}

func digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func luhn(d string) bool {
	sum, double := 0, false
	for i := len(d) - 1; i >= 0; i-- {
		n := int(d[i] - '0')
		if double {
			if n *= 2; n > 9 {
				n -= 9
			}
		}
		sum += n
		double = !double
	}
	return sum%10 == 0
}
