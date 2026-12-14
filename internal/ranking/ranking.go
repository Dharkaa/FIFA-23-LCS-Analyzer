// Package ranking mengurutkan populasi yang SAMA berdasarkan Overall dan Potential,
// lalu membentuk sequence Player ID untuk dibandingkan dengan LCS.
//
// Sorting adalah tahap persiapan data: O(N log N) untuk masing-masing ranking
// (sort berbasis perbandingan) dan TIDAK termasuk timer benchmark LCS.
//
// Keterbatasan tie-breaker: nilai Overall/Potential banyak yang sama (berupa
// bilangan bulat 1–99), sehingga urutan di dalam kelompok nilai yang seri
// ditentukan oleh aturan tie-breaker. Aturan utama proyek adalah Player ID
// ascending; pengaruhnya terhadap panjang LCS dapat diperiksa dengan uji
// sensitivitas (lihat TieBreakAlternatif) yang dilaporkan TERPISAH dari hasil utama.
package ranking

import (
	"fmt"
	"sort"

	"fifa23-lcs-analyzer/internal/data"
)

// ===================== TIPE DATA =====================

// Pair berisi dua ranking dari populasi yang sama beserta sequence ID-nya.
type Pair struct {
	Overall   []data.Player // Overall desc, lalu tie-breaker
	Potential []data.Player // Potential desc, lalu tie-breaker
	X         []int         // sequence ID ranking Overall
	Y         []int         // sequence ID ranking Potential
}

// TieBreak adalah aturan pengurutan pemain yang nilai rating-nya sama.
type TieBreak int

const (
	// TieBreakUtama: Player ID ascending. Aturan utama seluruh hasil proyek.
	TieBreakUtama TieBreak = iota
	// TieBreakAlternatif: Player ID descending. Hanya untuk uji sensitivitas.
	TieBreakAlternatif
)

// String menjelaskan aturan tie-breaker dalam Bahasa Indonesia.
func (t TieBreak) String() string {
	if t == TieBreakAlternatif {
		return "rating descending, lalu Player ID descending jika nilai sama (alternatif uji sensitivitas)"
	}
	return "rating descending, lalu Player ID ascending jika nilai sama"
}

// ===================== PENGURUTAN =====================

// urutkan mengembalikan SALINAN populasi yang diurutkan berdasarkan rating(p)
// descending, lalu tie-breaker. Populasi asli tidak diubah.
func urutkan(pop []data.Player, rating func(data.Player) int, aturan TieBreak) []data.Player {
	salinan := append([]data.Player(nil), pop...)
	sort.Slice(salinan, func(a, b int) bool {
		ratingA := rating(salinan[a])
		ratingB := rating(salinan[b])
		if ratingA != ratingB {
			return ratingA > ratingB
		}
		if aturan == TieBreakAlternatif {
			return salinan[a].ID > salinan[b].ID
		}
		return salinan[a].ID < salinan[b].ID
	})
	return salinan
}

func ratingOverall(p data.Player) int   { return p.Overall }
func ratingPotential(p data.Player) int { return p.Potential }

// ByOverall mengembalikan SALINAN populasi yang diurutkan Overall descending,
// lalu Player ID ascending bila Overall sama.
func ByOverall(pop []data.Player) []data.Player {
	return urutkan(pop, ratingOverall, TieBreakUtama)
}

// ByPotential mengembalikan SALINAN populasi yang diurutkan Potential descending,
// lalu Player ID ascending bila Potential sama.
func ByPotential(pop []data.Player) []data.Player {
	return urutkan(pop, ratingPotential, TieBreakUtama)
}

// IDs mengubah ranking menjadi sequence Player ID (Name tidak dipakai karena bisa berulang).
func IDs(rank []data.Player) []int {
	sequence := make([]int, len(rank))
	i := 0
	for i < len(rank) {
		sequence[i] = rank[i].ID
		i += 1
	}
	return sequence
}

// ===================== PEMBENTUKAN PASANGAN RANKING =====================

// Build membentuk dua ranking dari populasi yang sama dengan aturan utama
// (Player ID ascending) dan memeriksa invariant.
func Build(pop []data.Player) (Pair, error) {
	return BuildWith(pop, TieBreakUtama)
}

// BuildWith sama dengan Build, tetapi dengan aturan tie-breaker yang dipilih.
func BuildWith(pop []data.Player, aturan TieBreak) (Pair, error) {
	var pasangan Pair
	pasangan.Overall = urutkan(pop, ratingOverall, aturan)
	pasangan.Potential = urutkan(pop, ratingPotential, aturan)
	pasangan.X = IDs(pasangan.Overall)
	pasangan.Y = IDs(pasangan.Potential)
	if err := CheckInvariants(pasangan.X, pasangan.Y); err != nil {
		return pasangan, err
	}
	return pasangan, nil
}

// TiedPlayers menghitung jumlah pemain yang berada dalam kelompok rating seri
// (kelompok berisi ≥ 2 pemain dengan nilai rating yang sama). Pada pemain ini,
// posisi relatifnya ditentukan oleh tie-breaker.
func TiedPlayers(pop []data.Player, overall bool) int {
	jumlahPerNilai := map[int]int{}
	i := 0
	for i < len(pop) {
		if overall {
			jumlahPerNilai[pop[i].Overall] += 1
		} else {
			jumlahPerNilai[pop[i].Potential] += 1
		}
		i += 1
	}
	seri := 0
	for _, jumlah := range jumlahPerNilai {
		if jumlah >= 2 {
			seri += jumlah
		}
	}
	return seri
}

// ===================== INVARIANT SAME POPULATION =====================

// CheckInvariants memastikan X dan Y adalah permutasi dari himpunan ID yang sama:
// panjang sama, tidak ada duplikat, dan set ID identik.
func CheckInvariants(x, y []int) error {
	if len(x) != len(y) {
		return fmt.Errorf("panjang sequence berbeda: %d vs %d", len(x), len(y))
	}

	idOverall := make(map[int]bool, len(x))
	i := 0
	for i < len(x) {
		if idOverall[x[i]] {
			return fmt.Errorf("ID %d duplikat pada ranking Overall", x[i])
		}
		idOverall[x[i]] = true
		i += 1
	}

	idPotential := make(map[int]bool, len(y))
	j := 0
	for j < len(y) {
		if idPotential[y[j]] {
			return fmt.Errorf("ID %d duplikat pada ranking Potential", y[j])
		}
		idPotential[y[j]] = true
		if !idOverall[y[j]] {
			return fmt.Errorf("ID %d ada di ranking Potential tetapi tidak di ranking Overall", y[j])
		}
		j += 1
	}
	return nil
}
