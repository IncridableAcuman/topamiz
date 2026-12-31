// Package matching pairs lost and found listings with an explainable score.
//
// Every factor compares public fields only (never private verification
// details) and reports what it saw, so the UI can explain the number. The
// score is a hint for people, not proof of ownership (business rule 3).
package matching

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/catalog"
	"github.com/topamiz/topamiz/backend/internal/platform/textnorm"
)

// Algorithm identifies the scoring rules stored with each match.
const Algorithm = "v1"

// Item is what the matcher knows about a listing: public attributes only.
type Item struct {
	ID, OwnerID uuid.UUID
	Kind        string
	Title       string
	Description string
	Place       string
	Category    catalog.Category
	Region      catalog.Region
	OccurredOn  time.Time
	Color       string
	Brand       string
}

// Factor keys, in display order.
const (
	FCategory    = "category"
	FTitle       = "title"
	FDescription = "description"
	FColor       = "color"
	FBrand       = "brand"
	FModel       = "model"
	FLocation    = "location"
	FDate        = "date"
)

var factorOrder = []string{FCategory, FTitle, FDescription, FColor, FBrand, FModel, FLocation, FDate}

// Verdicts.
const (
	Match    = "match"
	Partial  = "partial"
	Mismatch = "mismatch"
	Unknown  = "unknown" // one side did not say; scored neutral
)

// conflictSim applies when both sides state a distinguishing attribute
// (colour, brand, model) and they disagree: evidence against, not just
// absence of evidence, so it costs half the factor's weight.
const conflictSim = -0.5

// unknownSim is the neutral similarity for a factor one side left blank:
// below a coin flip, so vague listings do not outrank detailed ones.
const unknownSim = 0.3

// Weights are the points each factor can contribute. They are scaled to
// sum to 100. Colour, brand and model can also subtract (conflictSim).
type Weights map[string]float64

var DefaultWeights = Weights{
	FCategory: 15, FTitle: 20, FDescription: 10, FColor: 12, FBrand: 13, FModel: 10, FLocation: 12, FDate: 8,
}

// ParseWeights reads "category=20,title=20,…"; missing factors keep their
// default. Empty input means DefaultWeights.
func ParseWeights(s string) (Weights, error) {
	w := Weights{}
	for k, v := range DefaultWeights {
		w[k] = v
	}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		k = strings.TrimSpace(k)
		if _, known := DefaultWeights[k]; !ok || !known {
			return nil, fmt.Errorf("MATCH_WEIGHTS: unknown entry %q", part)
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil || f < 0 {
			return nil, fmt.Errorf("MATCH_WEIGHTS: bad weight %q", part)
		}
		w[k] = f
	}
	return w.normalized()
}

func (w Weights) normalized() (Weights, error) {
	var sum float64
	for _, v := range w {
		sum += v
	}
	if sum <= 0 {
		return nil, fmt.Errorf("MATCH_WEIGHTS: weights must not all be zero")
	}
	out := Weights{}
	for k, v := range w {
		out[k] = v * 100 / sum
	}
	return out, nil
}

// Factor explains one part of the score. Values are public listing data.
type Factor struct {
	Key     string   `json:"key"`
	Weight  float64  `json:"weight"`
	Points  float64  `json:"points"`
	Verdict string   `json:"verdict"`
	Lost    string   `json:"lost,omitempty"`
	Found   string   `json:"found,omitempty"`
	Shared  []string `json:"shared,omitempty"`
	Km      *int     `json:"km,omitempty"`
	Days    *int     `json:"days,omitempty"`
}

type Result struct {
	Score   int      `json:"score"`
	Factors []Factor `json:"factors"`
}

// Score compares a lost and a found listing.
func Score(lost, found Item, w Weights) Result { return score(lost, found, w, false) }

// Similarity compares two listings of the same kind ("similar items"):
// the date factor uses the absolute difference.
func Similarity(a, b Item, w Weights) Result { return score(a, b, w, true) }

func score(a, b Item, w Weights, symmetric bool) Result {
	pa, pb := profileOf(a), profileOf(b)
	sims := map[string]Factor{
		FCategory:    categoryFactor(a.Category, b.Category),
		FTitle:       titleFactor(pa, pb),
		FDescription: descriptionFactor(a, b, pa, pb),
		FColor:       colourFactor(pa, pb),
		FBrand:       brandFactor(pa, pb),
		FModel:       modelFactor(pa, pb),
		FLocation:    locationFactor(a, b),
		FDate:        dateFactor(a.OccurredOn, b.OccurredOn, symmetric),
	}
	res := Result{Factors: make([]Factor, 0, len(factorOrder))}
	var total float64
	for _, k := range factorOrder {
		f := sims[k]
		f.Key, f.Weight = k, round1(w[k])
		f.Points = round1(w[k] * f.Points) // Points held the similarity 0..1 until now
		total += f.Points
		res.Factors = append(res.Factors, f)
	}
	res.Score = int(math.Round(math.Min(100, math.Max(0, total))))
	return res
}

// ---------------------------------------------------------------- profile

type profile struct {
	titleTokens []string // stemmed, no stopwords
	allTokens   map[string]bool
	colour      string
	colourRaw   string
	brand       string
	brandRaw    string
	models      map[string]bool
}

func profileOf(it Item) profile {
	p := profile{allTokens: map[string]bool{}, models: map[string]bool{}}
	p.titleTokens = content(textnorm.Tokens(it.Title))
	for _, t := range content(textnorm.Tokens(it.Title + " " + it.Description)) {
		p.allTokens[t] = true
	}
	// Colour: the colour field first, else a colour word in the title.
	p.colourRaw = strings.TrimSpace(it.Color)
	for _, t := range textnorm.Tokens(it.Color) {
		if c, ok := textnorm.Colour(t); ok {
			p.colour = c
			break
		}
	}
	if p.colour == "" {
		for _, t := range textnorm.Tokens(it.Title) {
			if c, ok := textnorm.Colour(t); ok {
				p.colour, p.colourRaw = c, t
				break
			}
		}
	}
	// Brand: the brand field (known alias or as written), else a known
	// brand in the title.
	p.brandRaw = strings.TrimSpace(it.Brand)
	for _, t := range textnorm.Tokens(it.Brand) {
		if b, ok := brands[t]; ok {
			p.brand = b
			break
		}
	}
	if p.brand == "" && p.brandRaw != "" {
		p.brand = textnorm.Fold(p.brandRaw)
	}
	if p.brand == "" {
		for _, t := range textnorm.Tokens(it.Title + " " + it.Description) {
			if b, ok := brands[t]; ok {
				p.brand, p.brandRaw = b, t
				break
			}
		}
	}
	// Model: tokens with digits (s23, 15, a52, 128gb) plus qualifiers.
	hasDigits := false
	for _, t := range textnorm.Tokens(it.Title + " " + it.Brand) {
		if isModelToken(t) {
			p.models[t] = true
			hasDigits = true
		}
	}
	if hasDigits {
		for _, t := range textnorm.Tokens(it.Title) {
			if modelWords[t] {
				p.models[t] = true
			}
		}
	}
	return p
}

func content(tokens []string) []string {
	out := tokens[:0:0]
	seen := map[string]bool{}
	for _, t := range tokens {
		if len(t) < 2 || stopwords[t] {
			continue
		}
		t = stem(t)
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

func isModelToken(t string) bool {
	if len(t) < 2 || len(t) > 12 {
		return false
	}
	digits := 0
	for _, r := range t {
		if unicode.IsDigit(r) {
			digits++
		}
	}
	if digits == 0 {
		return false
	}
	if digits == len(t) { // a bare number: 15, 128 — but not a year or a count like 2026
		n, _ := strconv.Atoi(t)
		return len(t) <= 4 && !(n >= 1990 && n <= 2035)
	}
	return true
}

// ---------------------------------------------------------------- factors

func categoryFactor(a, b catalog.Category) Factor {
	f := Factor{Lost: a.Slug, Found: b.Slug}
	switch {
	case a.ID == b.ID:
		f.Verdict, f.Points = Match, 1
	case a.Slug == otherCategory || b.Slug == otherCategory || related(a.Slug, b.Slug):
		f.Verdict, f.Points = Partial, 0.5
	default:
		f.Verdict = Mismatch
	}
	return f
}

func related(a, b string) bool {
	for _, r := range relatedCategories[a] {
		if r == b {
			return true
		}
	}
	return false
}

// tokenSim is 1 for equal tokens, 0.85 when one is a prefix of the other
// (telefon / telefoni), else character-trigram similarity when high.
func tokenSim(a, b string) float64 {
	if a == b {
		return 1
	}
	if len(a) >= 4 && len(b) >= 4 && (strings.HasPrefix(a, b) || strings.HasPrefix(b, a)) {
		return 0.85
	}
	if s := trigramSim(a, b); s >= 0.5 {
		return s
	}
	return 0
}

func trigramSim(a, b string) float64 {
	ta, tb := trigrams(a), trigrams(b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	inter := 0
	for g := range ta {
		if tb[g] {
			inter++
		}
	}
	return float64(inter) / float64(len(ta)+len(tb)-inter)
}

func trigrams(s string) map[string]bool {
	r := []rune("  " + s + " ")
	out := map[string]bool{}
	for i := 0; i+3 <= len(r); i++ {
		out[string(r[i:i+3])] = true
	}
	return out
}

// fuzzyDice is the Dice coefficient with fuzzy token matching; it also
// returns the words both sides share.
func fuzzyDice(a, b []string) (float64, []string) {
	if len(a) == 0 || len(b) == 0 {
		return 0, nil
	}
	used := make([]bool, len(b))
	var matched float64
	var shared []string
	for _, x := range a {
		best, bi := 0.0, -1
		for j, y := range b {
			if used[j] {
				continue
			}
			if s := tokenSim(x, y); s > best {
				best, bi = s, j
			}
		}
		if bi >= 0 {
			used[bi] = true
			matched += best
			shared = append(shared, x)
		}
	}
	return 2 * matched / float64(len(a)+len(b)), shared
}

func titleFactor(a, b profile) Factor {
	s, shared := fuzzyDice(a.titleTokens, b.titleTokens)
	f := Factor{Points: s, Shared: shared}
	f.Verdict = verdict(s, 0.75, 0.25)
	return f
}

func descriptionFactor(ia, ib Item, a, b profile) Factor {
	if strings.TrimSpace(ia.Description) == "" || strings.TrimSpace(ib.Description) == "" {
		return Factor{Verdict: Unknown, Points: unknownSim}
	}
	ka, kb := keys(a.allTokens), keys(b.allTokens)
	s, shared := fuzzyDice(ka, kb)
	// Descriptions are long and wordy: a third of the words in common is
	// already a strong signal.
	s = math.Min(1, s*2)
	if len(shared) > 6 {
		shared = shared[:6]
	}
	return Factor{Points: s, Verdict: verdict(s, 0.7, 0.25), Shared: shared}
}

func colourFactor(a, b profile) Factor {
	f := Factor{Lost: a.colourRaw, Found: b.colourRaw}
	switch {
	case a.colour == "" || b.colour == "":
		f.Verdict, f.Points = Unknown, unknownSim
	case a.colour == b.colour:
		f.Verdict, f.Points = Match, 1
	case coloursSimilar(a.colour, b.colour):
		f.Verdict, f.Points = Partial, 0.5
	default:
		f.Verdict, f.Points = Mismatch, conflictSim
	}
	return f
}

func brandFactor(a, b profile) Factor {
	f := Factor{Lost: a.brandRaw, Found: b.brandRaw}
	switch {
	case a.brand == "" || b.brand == "":
		f.Verdict, f.Points = Unknown, unknownSim
	case a.brand == b.brand:
		f.Verdict, f.Points = Match, 1
	case trigramSim(a.brand, b.brand) >= 0.5: // typos: "samsng"
		f.Verdict, f.Points = Partial, 0.7
	default:
		f.Verdict, f.Points = Mismatch, conflictSim
	}
	return f
}

func modelFactor(a, b profile) Factor {
	f := Factor{Lost: strings.Join(keys(a.models), " "), Found: strings.Join(keys(b.models), " ")}
	if len(a.models) == 0 || len(b.models) == 0 {
		f.Verdict, f.Points = Unknown, unknownSim
		return f
	}
	inter := 0
	for m := range a.models {
		if b.models[m] {
			inter++
			f.Shared = append(f.Shared, m)
		}
	}
	sort.Strings(f.Shared)
	j := float64(inter) / float64(len(a.models)+len(b.models)-inter)
	switch {
	case j >= 0.999:
		f.Verdict, f.Points = Match, 1
	case inter > 0:
		f.Verdict, f.Points = Partial, 0.4+0.6*j
	default:
		f.Verdict, f.Points = Mismatch, conflictSim
	}
	return f
}

func locationFactor(a, b Item) Factor {
	km := int(math.Round(catalog.DistanceKm(a.Region, b.Region)))
	f := Factor{Lost: a.Region.Slug, Found: b.Region.Slug, Km: &km}
	switch {
	case a.Region.ID == b.Region.ID:
		f.Verdict, f.Points = Match, 1
		if _, shared := fuzzyDice(content(textnorm.Tokens(a.Place)), content(textnorm.Tokens(b.Place))); len(shared) > 0 {
			f.Shared = shared
		}
	case km <= 120:
		f.Verdict, f.Points = Partial, 0.7
	case km <= 300:
		f.Verdict, f.Points = Partial, 0.35
	default:
		f.Verdict, f.Points = Mismatch, 0.1
	}
	return f
}

// dateFactor: an item is found on or after the day it was lost (one day of
// slack for time zones and memory).
func dateFactor(lost, found time.Time, symmetric bool) Factor {
	days := int(math.Round(found.Sub(lost).Hours() / 24))
	f := Factor{Lost: lost.Format(time.DateOnly), Found: found.Format(time.DateOnly), Days: &days}
	d := days
	if symmetric && d < 0 {
		d = -d
	}
	switch {
	case d < -1:
		f.Verdict = Mismatch
	case d <= 3:
		f.Verdict, f.Points = Match, 1
	case d <= 7:
		f.Verdict, f.Points = Partial, 0.8
	case d <= 30:
		f.Verdict, f.Points = Partial, 0.5
	case d <= 90:
		f.Verdict, f.Points = Partial, 0.25
	default:
		f.Verdict, f.Points = Mismatch, 0.1
	}
	return f
}

func verdict(s, hi, lo float64) string {
	switch {
	case s >= hi:
		return Match
	case s >= lo:
		return Partial
	}
	return Mismatch
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }

// CandidateCategories lists the categories worth comparing with c: itself,
// related ones and "other" (or every category when c is "other").
func CandidateCategories(c catalog.Category, all []catalog.Category) []int16 {
	var out []int16
	for _, x := range all {
		if x.ID == c.ID || c.Slug == otherCategory || x.Slug == otherCategory || related(c.Slug, x.Slug) {
			out = append(out, x.ID)
		}
	}
	return out
}
