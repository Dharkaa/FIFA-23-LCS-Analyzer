package lcs

import (
	"math"
	"math/rand"
)

// ===================== PANJANG LCS HEMAT MEMORI =====================

// Length menghitung panjang LCS dengan DP bottom-up dua baris (ruang O(m)).
// Fungsi ini hanya dipakai untuk eksperimen pendukung (pembanding acak dan uji
// sensitivitas tie-breaker); dua implementasi utama yang dibandingkan tetap
// Iterative (tabel penuh) dan Recursive (memoization).
func Length(x, y []int) int {
	m := len(y)
	barisAtas := make([]int32, m+1)
	barisIni := make([]int32, m+1)

	i := 1
	for i <= len(x) {
		idX := x[i-1]
		j := 1
		for j <= m {
			if idX == y[j-1] {
				barisIni[j] = barisAtas[j-1] + 1
			} else if barisAtas[j] >= barisIni[j-1] {
				barisIni[j] = barisAtas[j]
			} else {
				barisIni[j] = barisIni[j-1]
			}
			j += 1
		}
		barisAtas, barisIni = barisIni, barisAtas
		i += 1
	}
	return int(barisAtas[m])
}

// ===================== PEMBANDING URUTAN ACAK =====================

// Baseline adalah panjang LCS antara sequence X dan beberapa permutasi acak dari X.
// Gunanya memberi patokan: berapa panjang LCS yang muncul "secara kebetulan" untuk
// ukuran populasi yang sama, sehingga LCS Overall vs Potential bisa ditafsirkan.
// Baseline adalah konteks interpretasi, bukan algoritma yang dibandingkan.
type Baseline struct {
	Trials                int     `json:"trials"`           // jumlah trial yang benar-benar dijalankan
	RequestedTrials       int     `json:"requested_trials"` // jumlah trial yang dikonfigurasi
	Seed                  int64   `json:"seed"`
	Lengths               []int   `json:"lengths"`
	MeanLength            float64 `json:"mean_length"`
	MinLength             int     `json:"min_length"`
	MaxLength             int     `json:"max_length"`
	MeanSimilarityPercent float64 `json:"mean_similarity_percent"`
	// Theoretical adalah PERKIRAAN TEORITIS asimtotik 2√n untuk LCS dua permutasi
	// acak berukuran n, bukan hasil pengukuran.
	Theoretical float64 `json:"theoretical_2sqrt_n"`
}

// BaselineTrials menentukan jumlah trial yang dijalankan untuk populasi berukuran n.
// Setiap trial memerlukan DP O(n²), jadi jumlah trial dikurangi bila total sel
// melebihi anggaran maxCells, tetapi tidak pernah kurang dari minTrials.
// maxCells ≤ 0 berarti tanpa anggaran.
func BaselineTrials(n, requested, minTrials int, maxCells int64) int {
	trials := requested
	if maxCells > 0 && n > 0 {
		sel := int64(n) * int64(n)
		muat := int(maxCells / sel)
		if muat < trials {
			trials = muat
		}
	}
	if trials < minTrials {
		trials = minTrials
	}
	if trials > requested {
		trials = requested
	}
	return trials
}

// RandomBaseline mengacak X sebanyak trials kali (Fisher–Yates ber-seed, deterministik)
// dan menghitung panjang LCS X terhadap setiap hasil acakan.
func RandomBaseline(x []int, trials int, seed int64) Baseline {
	n := len(x)
	hasil := Baseline{Trials: trials, RequestedTrials: trials, Seed: seed, Lengths: make([]int, 0, trials)}
	if n == 0 || trials <= 0 {
		return hasil
	}
	rng := rand.New(rand.NewSource(seed))
	acak := make([]int, n)
	total := 0

	trial := 0
	for trial < trials {
		copy(acak, x)
		// Fisher–Yates: tukar elemen ke-i dengan elemen acak di [0, i].
		i := n - 1
		for i > 0 {
			j := rng.Intn(i + 1)
			acak[i], acak[j] = acak[j], acak[i]
			i -= 1
		}

		panjang := Length(x, acak)
		hasil.Lengths = append(hasil.Lengths, panjang)
		total += panjang
		if trial == 0 || panjang < hasil.MinLength {
			hasil.MinLength = panjang
		}
		if panjang > hasil.MaxLength {
			hasil.MaxLength = panjang
		}
		trial += 1
	}
	hasil.MeanLength = float64(total) / float64(trials)
	hasil.MeanSimilarityPercent = 100 * hasil.MeanLength / float64(n)
	hasil.Theoretical = 2 * math.Sqrt(float64(n))
	return hasil
}
