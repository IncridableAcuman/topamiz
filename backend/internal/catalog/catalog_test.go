package catalog

import "testing"

func TestDistanceKm(t *testing.T) {
	tashkent := Region{Lat: 41.2995, Lng: 69.2401}
	samarkand := Region{Lat: 39.6542, Lng: 66.9597}
	if d := DistanceKm(tashkent, samarkand); d < 255 || d > 275 {
		t.Fatalf("Tashkent–Samarkand = %.0f km, want ~265", d)
	}
	if d := DistanceKm(tashkent, tashkent); d != 0 {
		t.Fatalf("same point = %v", d)
	}
}
