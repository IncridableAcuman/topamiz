package listings

import "testing"

func TestProhibitedMatch(t *testing.T) {
	flag := []string{"Ov miltig'i va patron qutisi", "Продаю пистолет", "Nasha sotiladi", "found a handgun", "Qurol topildi"}
	pass := []string{"Pasport yo'qoldi", "Mushugim yo'qoldi", "Dori qutisi (vitamin)", "Avtomobil kaliti", "Patronus brelok", "Kokos yong'og'i"}
	for _, s := range flag {
		if ProhibitedMatch(s) == "" {
			t.Errorf("not flagged: %q", s)
		}
	}
	for _, s := range pass {
		if w := ProhibitedMatch(s); w != "" {
			t.Errorf("false flag %q on %q", w, s)
		}
	}
}
