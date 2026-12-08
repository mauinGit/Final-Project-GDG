package models

import "testing"

func TestGuessCategoryIcon(t *testing.T) {
	cases := map[string]string{
		"Ayam":         IconMakanan,
		"Kwetiau":      IconMakanan,
		"Minuman":      IconMinuman,
		"Es Teh":       IconMinuman,
		"Kopi":         IconMinuman,
		"Snack":        IconSnack,
		"Camilan Sore": IconSnack,
		"Kentang":      IconSnack,
		"Nasi Goreng":  IconMakanan,
		"Bebek Bakar":  IconMakanan,
	}
	for name, want := range cases {
		if got := GuessCategoryIcon(name); got != want {
			t.Errorf("%q: mau %s, dapat %s", name, want, got)
		}
	}
}
