package lcs

import (
	"math"
	"math/rand"
)

// Length menghitung panjang LCS dengan DP bottom-up dua baris (ruang O(m)).
// Fungsi ini hanya dipakai untuk pembanding acak; dua implementasi utama yang
// dibandingkan tetap Iterative (tabel penuh) dan Recursive (memoization).
func Length(x, y []int) int {
	m := len(y)
	prev := make([]int32, m+1)
	cur := make([]int32, m+1)
	for i := 1; i <= len(x); i++ {
		xi := x[i-1]
		for j := 1; j <= m; j++ {
			switch {
			case xi == y[j-1]:
				cur[j] = prev[j-1] + 1
			case prev[j] >= cur[j-1]:
				cur[j] = prev[j]
			default:
				cur[j] = cur[j-1]
			}
		}
		prev, cur = cur, prev
	}
	return int(prev[m])
}

// Baseline adalah panjang LCS antara sequence X dan beberapa permutasi acak dari X.
// Gunanya memberi patokan: berapa panjang LCS yang muncul "secara kebetulan" untuk
// ukuran populasi yang sama, sehingga LCS Overall vs Potential bisa ditafsirkan.
type Baseline struct {
	Trials                int     `json:"trials"`
	Seed                  int64   `json:"seed"`
	Lengths               []int   `json:"lengths"`
	MeanLength            float64 `json:"mean_length"`
	MinLength             int     `json:"min_length"`
	MaxLength             int     `json:"max_length"`
	MeanSimilarityPercent float64 `json:"mean_similarity_percent"`
	Theoretical           float64 `json:"theoretical_2sqrt_n"` // perkiraan asimtotik 2√n
}

// RandomBaseline mengacak X sebanyak trials kali (Fisher–Yates ber-seed, deterministik)
// dan menghitung panjang LCS X terhadap setiap hasil acakan.
func RandomBaseline(x []int, trials int, seed int64) Baseline {
	n := len(x)
	b := Baseline{Trials: trials, Seed: seed, Lengths: make([]int, 0, trials)}
	if n == 0 || trials <= 0 {
		return b
	}
	rng := rand.New(rand.NewSource(seed))
	y := make([]int, n)
	sum := 0
	for t := 0; t < trials; t++ {
		copy(y, x)
		for i := n - 1; i > 0; i-- {
			j := rng.Intn(i + 1)
			y[i], y[j] = y[j], y[i]
		}
		l := Length(x, y)
		b.Lengths = append(b.Lengths, l)
		sum += l
		if t == 0 || l < b.MinLength {
			b.MinLength = l
		}
		if l > b.MaxLength {
			b.MaxLength = l
		}
	}
	b.MeanLength = float64(sum) / float64(trials)
	b.MeanSimilarityPercent = 100 * b.MeanLength / float64(n)
	b.Theoretical = 2 * math.Sqrt(float64(n))
	return b
}
