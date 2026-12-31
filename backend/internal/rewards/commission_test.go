package rewards

import "testing"

func TestCommission(t *testing.T) {
	cases := []struct {
		amount     int64
		bps        int
		commission int64
	}{
		{10_000_000, 1000, 1_000_000}, // 100 000 so'm at 10% → 10 000 so'm
		{100_000, 1000, 10_000},       // the minimum reward
		{100_005, 1000, 10_001},       // 10 000.5 tiyin rounds half up
		{100_004, 1000, 10_000},       // 10 000.4 tiyin rounds down
		{5_000_000_000, 3000, 1_500_000_000},
		{12_345_600, 0, 0},
		{12_345_600, 1250, 1_543_200},
	}
	for _, c := range cases {
		got, finder := Commission(c.amount, c.bps)
		if got != c.commission || got+finder != c.amount || finder < 0 {
			t.Errorf("Commission(%d, %d) = %d, %d; want commission %d", c.amount, c.bps, got, finder, c.commission)
		}
	}
}
