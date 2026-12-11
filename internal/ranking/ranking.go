// Package ranking mengurutkan populasi yang SAMA berdasarkan Overall dan Potential,
// lalu membentuk sequence Player ID untuk dibandingkan dengan LCS.
package ranking

import (
	"fmt"
	"sort"

	"fifa23-lcs-analyzer/internal/data"
)

// Pair berisi dua ranking dari populasi yang sama beserta sequence ID-nya.
type Pair struct {
	Overall   []data.Player // Overall desc, ID asc
	Potential []data.Player // Potential desc, ID asc
	X         []int         // sequence ID ranking Overall
	Y         []int         // sequence ID ranking Potential
}

// ByOverall mengembalikan SALINAN populasi yang diurutkan Overall descending,
// lalu ID ascending bila Overall sama.
func ByOverall(pop []data.Player) []data.Player {
	out := append([]data.Player(nil), pop...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Overall != out[j].Overall {
			return out[i].Overall > out[j].Overall
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// ByPotential mengembalikan SALINAN populasi yang diurutkan Potential descending,
// lalu ID ascending bila Potential sama.
func ByPotential(pop []data.Player) []data.Player {
	out := append([]data.Player(nil), pop...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Potential != out[j].Potential {
			return out[i].Potential > out[j].Potential
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// IDs mengubah ranking menjadi sequence Player ID.
func IDs(rank []data.Player) []int {
	out := make([]int, len(rank))
	for i, p := range rank {
		out[i] = p.ID
	}
	return out
}

// Build membentuk dua ranking dari populasi yang sama dan memeriksa invariant.
func Build(pop []data.Player) (Pair, error) {
	var p Pair
	p.Overall = ByOverall(pop)
	p.Potential = ByPotential(pop)
	p.X = IDs(p.Overall)
	p.Y = IDs(p.Potential)
	if err := CheckInvariants(p.X, p.Y); err != nil {
		return p, err
	}
	return p, nil
}

// CheckInvariants memastikan X dan Y adalah permutasi dari himpunan ID yang sama:
// panjang sama, tidak ada duplikat, dan set ID identik.
func CheckInvariants(x, y []int) error {
	if len(x) != len(y) {
		return fmt.Errorf("panjang sequence berbeda: %d vs %d", len(x), len(y))
	}
	set := make(map[int]struct{}, len(x))
	for _, id := range x {
		if _, dup := set[id]; dup {
			return fmt.Errorf("ID %d duplikat pada ranking Overall", id)
		}
		set[id] = struct{}{}
	}
	seen := make(map[int]struct{}, len(y))
	for _, id := range y {
		if _, dup := seen[id]; dup {
			return fmt.Errorf("ID %d duplikat pada ranking Potential", id)
		}
		seen[id] = struct{}{}
		if _, ok := set[id]; !ok {
			return fmt.Errorf("ID %d ada di ranking Potential tetapi tidak di ranking Overall", id)
		}
	}
	return nil
}
