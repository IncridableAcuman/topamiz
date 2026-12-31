package listings

import (
	"regexp"
	"strings"
	"unicode"
)

// PolicyCategory is one class of prohibited listing (shown on the rules
// page and given as a removal reason). Documents and pets are NOT
// prohibited: returning them is the point of the platform.
type PolicyCategory struct {
	Code string `json:"code"`
}

// Prohibited lists the codes; their texts live in the frontend catalogue.
var Prohibited = []PolicyCategory{
	{"weapons"},       // firearms, ammunition, explosives
	{"drugs"},         // narcotics, psychotropics, prescription drugs for sale
	{"sale"},          // selling goods or services: this is not a marketplace
	{"stolen"},        // items offered for ransom, "found" items with a demanded payment off-platform
	{"personal_data"}, // full document numbers, other people's data in public text
	{"adult"},         // sexual content
	{"hate"},          // threats, hate, harassment
	{"counterfeit"},   // counterfeit money, documents or goods
}

// prohibitedWords flag a listing for review (never remove it). Latin words
// match whole (with common Uzbek suffixes) so "patronus" is not "patron";
// Cyrillic entries are stems (оружие, оружия...).
var prohibitedWords = regexp.MustCompile(`(?i)(?:^|[^\p{L}'ʻʼ])((?:` + strings.Join([]string{
	`qurol`, `to'pponcha`, `toʻpponcha`, `pistolet`, `avtomat`, `o'q-dori`, `patron`, `granata`, `portlovchi`,
	`narkotik`, `giyohvand`, `nasha`, `geroin`, `kokain`, `marixuana`, `soxta pul`,
	`firearm`, `handgun`, `ammunition`, `cocaine`, `heroin`, `cannabis`, `counterfeit`,
}, "|") + `)(?:lar|ni|i|si|ga|da|dan|s)?(?:$|[^\p{L}])|(?:` + strings.Join([]string{
	`оружи`, `пистолет`, `патрон`, `граната`, `взрывчат`, `қурол`, `тўппонча`,
	`наркот`, `героин`, `кокаин`, `гашиш`, `спайс`, `фальшив`,
}, "|") + `))`)

// ProhibitedMatch returns the first flagged word in the listing's public text.
func ProhibitedMatch(texts ...string) string {
	for _, t := range texts {
		if m := prohibitedWords.FindStringSubmatch(t); m != nil {
			return strings.ToLower(strings.TrimFunc(m[1], func(r rune) bool { return !unicode.IsLetter(r) }))
		}
	}
	return ""
}
