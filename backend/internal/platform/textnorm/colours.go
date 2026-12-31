package textnorm

import "sort"

// colours maps every folded spelling (uz/ru/en) to a canonical colour.
var colours = func() map[string]string {
	m := map[string]string{}
	add := func(c string, words ...string) {
		for _, w := range words {
			m[w] = c
		}
	}
	add("black", "qora", "chyorniy", "cherniy", "chernaya", "chyornaya", "black")
	add("white", "oq", "beliy", "belaya", "white")
	add("red", "qizil", "krasniy", "krasnaya", "red")
	add("blue", "kok", "moviy", "havorang", "siniy", "sinyaya", "goluboy", "golubaya", "blue")
	add("green", "yashil", "zelyoniy", "zeleniy", "zelenaya", "green")
	add("yellow", "sariq", "jyoltiy", "jeltiy", "jyoltaya", "yellow")
	add("orange", "apelsinrang", "oranjeviy", "orange")
	add("brown", "jigarrang", "qongir", "korichneviy", "korichnevaya", "brown")
	add("grey", "kulrang", "seriy", "seraya", "grey", "gray")
	add("silver", "kumush", "kumushrang", "serebristiy", "serebryaniy", "silver")
	add("gold", "oltin", "oltinrang", "tilla", "tillarang", "zolotoy", "zolotistiy", "gold", "golden")
	add("pink", "pushti", "pushtirang", "rozoviy", "rozovaya", "pink")
	add("purple", "binafsha", "binafsharang", "fioletoviy", "purple", "violet")
	add("beige", "bej", "bejeviy", "beige")
	return m
}()

// Colour pairs that people often describe interchangeably.
var similarColours = map[[2]string]bool{
	{"silver", "grey"}: true, {"gold", "yellow"}: true, {"beige", "brown"}: true, {"black", "grey"}: true,
	{"orange", "red"}: true, {"pink", "red"}: true, {"purple", "blue"}: true, {"beige", "white"}: true,
}

// ColoursSimilar reports colour pairs people describe interchangeably.
func ColoursSimilar(a, b string) bool {
	return similarColours[[2]string{a, b}] || similarColours[[2]string{b, a}]
}

// Colour returns the canonical colour of a folded word ("qora", "chyorniy",
// "black" → "black").
func Colour(word string) (string, bool) {
	c, ok := colours[word]
	return c, ok
}

// ColourWords lists every folded spelling of a canonical colour.
func ColourWords(canonical string) []string {
	var out []string
	for w, c := range colours {
		if c == canonical {
			out = append(out, w)
		}
	}
	sort.Strings(out)
	return out
}
