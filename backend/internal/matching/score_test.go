package matching

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/catalog"
)

var (
	cats = map[string]catalog.Category{
		"phones": {ID: 1, Slug: "phones"}, "electronics": {ID: 2, Slug: "electronics"},
		"documents": {ID: 3, Slug: "documents", Sensitive: true}, "bank-cards": {ID: 4, Slug: "bank-cards", Sensitive: true},
		"wallets": {ID: 5, Slug: "wallets"}, "bags": {ID: 6, Slug: "bags"}, "keys": {ID: 7, Slug: "keys"},
		"jewelry": {ID: 8, Slug: "jewelry"}, "pets": {ID: 10, Slug: "pets"}, "transport": {ID: 12, Slug: "transport"},
		"other": {ID: 13, Slug: "other"},
	}
	regs = map[string]catalog.Region{
		"tashkent-city": {ID: 1, Slug: "tashkent-city", Lat: 41.2995, Lng: 69.2401},
		"tashkent":      {ID: 2, Slug: "tashkent", Lat: 41.04, Lng: 69.36},
		"samarkand":     {ID: 11, Slug: "samarkand", Lat: 39.6542, Lng: 66.9597},
		"fergana":       {ID: 5, Slug: "fergana", Lat: 40.3864, Lng: 71.7864},
		"khorezm":       {ID: 8, Slug: "khorezm", Lat: 41.55, Lng: 60.6333},
	}
	day0 = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
)

func item(kind, title, desc, cat, reg string, day int, color, brand string) Item {
	return Item{ID: uuid.New(), OwnerID: uuid.New(), Kind: kind, Title: title, Description: desc, Category: cats[cat], Region: regs[reg],
		OccurredOn: day0.AddDate(0, 0, day), Color: color, Brand: brand}
}

func factor(r Result, key string) Factor {
	for _, f := range r.Factors {
		if f.Key == key {
			return f
		}
	}
	return Factor{}
}

const minScore = 50

// Labelled cases: each lost item has exactly one true found item in the pool.
func TestRankingAccuracy(t *testing.T) {
	type pair struct{ lost, found Item }
	truth := []pair{
		{item("lost", "Qora Samsung Galaxy S23", "Ko'k g'ilofda, ekrani yorilgan", "phones", "tashkent-city", 0, "qora", "Samsung"),
			item("found", "Samsung telefon topildi", "Chilonzor metrosida, ko'k g'ilof, ekranida yoriq bor", "phones", "tashkent-city", 1, "black", "")},
		{item("lost", "iPhone 15 Pro Max oltinrang", "", "phones", "samarkand", 3, "", "Apple"),
			item("found", "Айфон 15 Pro Max", "Регистан yaqinida topdim", "phones", "samarkand", 4, "золотой", "iPhone")},
		{item("lost", "Jigarrang charm hamyon", "Ichida haydovchilik guvohnomasi va kartalar", "wallets", "tashkent-city", 5, "jigarrang", ""),
			item("found", "Коричневый кошелёк", "kozhaniy, vnutri karty", "wallets", "tashkent", 6, "коричневый", "")},
		{item("lost", "Kalitlar to'plami, 3 ta, Chevrolet brelok", "", "keys", "fergana", 10, "", ""),
			item("found", "Kalitlar topildi, brelokli", "Mustaqillik ko'chasida", "keys", "fergana", 10, "", "")},
		{item("lost", "Oq mushuk, ko'zlari ko'k", "Ismi Momiq, bo'ynida qizil bog'ich", "pets", "tashkent-city", 2, "oq", ""),
			item("found", "Oq mushuk topildi", "Ko'k ko'zli, qizil bo'yinbog'i bor", "pets", "tashkent-city", 3, "white", "")},
		{item("lost", "Xiaomi Redmi Note 12 ko'k", "", "phones", "tashkent-city", 8, "ko'k", "Xiaomi"),
			item("found", "Redmi Note 12 telefon", "Avtobusda qolib ketgan", "phones", "tashkent-city", 9, "синий", "Redmi")},
	}
	// Distractors: same categories, wrong details.
	distractors := []Item{
		item("found", "Oq iPhone 11", "", "phones", "khorezm", 40, "oq", "Apple"),
		item("found", "Qizil Nokia telefon", "", "phones", "fergana", 2, "qizil", "Nokia"),
		item("found", "Qora sumka", "Ichida kitoblar", "bags", "tashkent-city", 6, "qora", ""),
		item("found", "Kumush uzuk", "", "jewelry", "samarkand", 4, "kumush", ""),
		item("found", "Bolalar velosipedi", "", "transport", "tashkent-city", 3, "qizil", ""),
		item("found", "Samsung Galaxy A52 oq", "", "phones", "samarkand", 70, "oq", "Samsung"),
		item("found", "Qora hamyon", "", "wallets", "khorezm", 45, "qora", ""),
		item("found", "Kalit", "", "keys", "khorezm", 80, "", ""),
	}
	pool := append([]Item{}, distractors...)
	for _, p := range truth {
		pool = append(pool, p.found)
	}
	for _, p := range truth {
		type scored struct {
			it Item
			r  Result
		}
		var ranked []scored
		for _, f := range pool {
			ranked = append(ranked, scored{f, Score(p.lost, f, DefaultWeights)})
		}
		sort.Slice(ranked, func(i, j int) bool { return ranked[i].r.Score > ranked[j].r.Score })
		top := ranked[0]
		if top.it.ID != p.found.ID {
			t.Errorf("%q: top match %q (%d), want %q (%d)", p.lost.Title, top.it.Title, top.r.Score, p.found.Title, Score(p.lost, p.found, DefaultWeights).Score)
			continue
		}
		if top.r.Score < minScore {
			t.Errorf("%q: true match scored %d, below threshold %d", p.lost.Title, top.r.Score, minScore)
		}
		if gap := top.r.Score - ranked[1].r.Score; gap < 5 {
			t.Errorf("%q: true match only %d points above the runner-up %q", p.lost.Title, gap, ranked[1].it.Title)
		}
	}
	// No distractor should pass the threshold for an unrelated lost item.
	falsePositives := 0
	for _, p := range truth {
		for _, d := range distractors {
			if Score(p.lost, d, DefaultWeights).Score >= minScore {
				falsePositives++
				t.Logf("false positive: %q ~ %q = %d", p.lost.Title, d.Title, Score(p.lost, d, DefaultWeights).Score)
			}
		}
	}
	if rate := float64(falsePositives) / float64(len(truth)*len(distractors)); rate > 0.1 {
		t.Errorf("false positive rate %.0f%% > 10%%", rate*100)
	}
}

func TestExplanation(t *testing.T) {
	lost := item("lost", "Qora Samsung Galaxy S23", "", "phones", "tashkent-city", 0, "qora", "Samsung")
	found := item("found", "Чёрный Samsung S23", "", "phones", "samarkand", 2, "чёрный", "")
	r := Score(lost, found, DefaultWeights)
	var sum float64
	for _, f := range r.Factors {
		sum += f.Points
		if f.Points > f.Weight+0.01 {
			t.Errorf("%s: %v points of %v", f.Key, f.Points, f.Weight)
		}
	}
	if int(sum+0.5) != r.Score && int(sum) != r.Score {
		t.Errorf("score %d != sum of points %.1f", r.Score, sum)
	}
	if f := factor(r, FColor); f.Verdict != Match || f.Lost != "qora" {
		t.Errorf("colour: %+v", f)
	}
	if f := factor(r, FBrand); f.Verdict != Match {
		t.Errorf("brand: %+v", f)
	}
	if f := factor(r, FModel); f.Verdict != Match || strings.Join(f.Shared, ",") != "s23" {
		t.Errorf("model: %+v", f)
	}
	if f := factor(r, FLocation); f.Verdict != Partial || f.Km == nil || *f.Km < 250 {
		t.Errorf("location: %+v", f)
	}
	if f := factor(r, FDescription); f.Verdict != Unknown {
		t.Errorf("empty descriptions should be unknown: %+v", f)
	}
	if f := factor(r, FTitle); f.Points < 0 {
		t.Errorf("only colour, brand and model can subtract: %+v", f)
	}
	if len(r.Factors) != len(factorOrder) {
		t.Fatalf("%d factors", len(r.Factors))
	}
}

func TestFoundBeforeLostIsImpossible(t *testing.T) {
	lost := item("lost", "Telefon", "", "phones", "tashkent-city", 10, "", "")
	found := item("found", "Telefon", "", "phones", "tashkent-city", 2, "", "")
	if f := factor(Score(lost, found, DefaultWeights), FDate); f.Verdict != Mismatch || f.Points != 0 {
		t.Fatalf("date: %+v", f)
	}
	// Similar items compare dates both ways.
	if f := factor(Similarity(lost, found, DefaultWeights), FDate); f.Verdict == Mismatch && *f.Days != -8 {
		t.Fatalf("similar date: %+v", f)
	}
}

func TestVagueAndConflictingListingsStayBelowThreshold(t *testing.T) {
	lost := item("lost", "Qora Samsung Galaxy S23", "Ko'k g'ilofda, ekrani yorilgan", "phones", "tashkent-city", 0, "qora", "Samsung")
	for _, f := range []Item{
		item("found", "Telefon", "", "phones", "tashkent-city", 1, "", ""),                     // vague
		item("found", "Samsung Galaxy A52 oq", "", "phones", "samarkand", 70, "oq", "Samsung"), // other model/colour/place/time
	} {
		if s := Score(lost, f, DefaultWeights).Score; s >= minScore {
			t.Errorf("%q scored %d", f.Title, s)
		}
	}
	r := Score(lost, item("found", "Oq iPhone", "", "phones", "tashkent-city", 0, "oq", "Apple"), DefaultWeights)
	if f := factor(r, FColor); f.Points >= 0 || f.Verdict != Mismatch {
		t.Errorf("conflicting colour should subtract: %+v", f)
	}
}

func TestDifferentBrandsAndColoursCount(t *testing.T) {
	lost := item("lost", "Qora Samsung telefon", "", "phones", "tashkent-city", 0, "qora", "Samsung")
	same := item("found", "Qora Samsung telefon", "", "phones", "tashkent-city", 0, "qora", "Samsung")
	other := item("found", "Oq Apple telefon", "", "phones", "tashkent-city", 0, "oq", "Apple")
	if a, b := Score(lost, same, DefaultWeights).Score, Score(lost, other, DefaultWeights).Score; a-b < 20 {
		t.Fatalf("same=%d other=%d: brand+colour mismatch should cost at least 20", a, b)
	}
}

func TestBreakdownNeverMentionsPrivateDetails(t *testing.T) {
	// The Item type has no private field at all; this guards the JSON shape.
	r := Score(item("lost", "Telefon", "", "phones", "tashkent-city", 0, "", ""), item("found", "Telefon", "", "phones", "tashkent-city", 0, "", ""), DefaultWeights)
	b, _ := json.Marshal(r)
	if strings.Contains(string(b), "private") {
		t.Fatal(string(b))
	}
}

func TestParseWeights(t *testing.T) {
	w, err := ParseWeights("")
	if err != nil || int(w[FCategory]+0.5) != 15 {
		t.Fatalf("default: %v %v", w, err)
	}
	w, err = ParseWeights("color=0, brand=24")
	if err != nil || w[FColor] != 0 {
		t.Fatalf("%v %v", w, err)
	}
	var sum float64
	for _, v := range w {
		sum += v
	}
	if sum < 99.99 || sum > 100.01 {
		t.Fatalf("sum %v", sum)
	}
	for _, bad := range []string{"colour=5", "title=-1", "title=x", "category=0,title=0,description=0,color=0,brand=0,model=0,location=0,date=0"} {
		if _, err := ParseWeights(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestCandidateCategories(t *testing.T) {
	all := []catalog.Category{cats["phones"], cats["electronics"], cats["wallets"], cats["bank-cards"], cats["other"]}
	got := CandidateCategories(cats["phones"], all)
	if len(got) != 3 { // phones, electronics, other
		t.Fatalf("phones → %v", got)
	}
	if len(CandidateCategories(cats["other"], all)) != len(all) {
		t.Fatal("other should compare with everything")
	}
}
