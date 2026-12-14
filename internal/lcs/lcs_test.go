package lcs

import (
	"math/rand"
	"reflect"
	"testing"
)

type tc struct {
	name string
	x, y []int
	want int
}

var cases = []tc{
	{"kosong", nil, nil, 0},
	{"satu kosong", []int{1, 2}, nil, 0},
	{"identik", []int{1, 2, 3, 4}, []int{1, 2, 3, 4}, 4},
	{"tidak ada yang sama", []int{1, 2, 3}, []int{4, 5, 6}, 0},
	{"terbalik", []int{1, 2, 3, 4}, []int{4, 3, 2, 1}, 1},
	{"satu elemen sama", []int{7}, []int{7}, 1},
	{"satu elemen beda", []int{7}, []int{8}, 0},
	{"contoh README", []int{101, 102, 103, 104, 105}, []int{101, 103, 105, 102, 104}, 3},
	{"beberapa LCS", []int{1, 2, 3, 4}, []int{2, 1, 4, 3}, 2},
	{"elemen berulang", []int{1, 3, 4, 1, 2, 1, 3}, []int{3, 4, 1, 2, 1, 3}, 6},
	{"klasik ABCBDAB/BDCABA", []int{'A', 'B', 'C', 'B', 'D', 'A', 'B'}, []int{'B', 'D', 'C', 'A', 'B', 'A'}, 4},
}

// Fixture wajib (README perbaikan bagian 13.2): panjang LCS yang sudah diketahui
// membuktikan hasilnya MAKSIMUM, bukan sekadar subsequence yang sah.
var fixtureWajib = []tc{
	{"identik [1,2,3]", []int{1, 2, 3}, []int{1, 2, 3}, 3},
	{"terbalik [1,2,3]/[3,2,1]", []int{1, 2, 3}, []int{3, 2, 1}, 1},
	{"[1,2,3,4]/[1,3,4]", []int{1, 2, 3, 4}, []int{1, 3, 4}, 3},
	{"[1,2,4,3]/[1,3,4]", []int{1, 2, 4, 3}, []int{1, 3, 4}, 2},
	{"X kosong", []int{}, []int{1, 2}, 0},
	{"Y kosong", []int{1, 2}, []int{}, 0},
	{"keduanya kosong", []int{}, []int{}, 0},
}

func TestFixtureWajib(t *testing.T) {
	for _, c := range fixtureWajib {
		check(t, c.name, c.x, c.y, c.want)
	}
}

func TestBaselineTrials(t *testing.T) {
	cases := []struct {
		n, requested, min int
		budget            int64
		want              int
	}{
		{500, 30, 5, 1e9, 30},   // 30 × 250.000 sel masih dalam anggaran
		{5000, 30, 5, 1e9, 30},  // 30 × 25 juta = 7,5e8 ≤ 1e9
		{10000, 30, 5, 1e9, 10}, // 1e9 / 1e8 = 10
		{17660, 30, 5, 1e9, 5},  // anggaran hanya cukup 3 → minimum 5
		{100, 30, 5, 0, 30},     // tanpa anggaran
		{100, 3, 5, 1e9, 3},     // tidak pernah melebihi yang diminta
	}
	for _, c := range cases {
		if got := BaselineTrials(c.n, c.requested, c.min, c.budget); got != c.want {
			t.Errorf("BaselineTrials(n=%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

// bruteForce menghitung panjang LCS secara rekursif murni (tanpa memo) untuk input kecil.
func bruteForce(x, y []int) int {
	if len(x) == 0 || len(y) == 0 {
		return 0
	}
	if x[len(x)-1] == y[len(y)-1] {
		return 1 + bruteForce(x[:len(x)-1], y[:len(y)-1])
	}
	a, b := bruteForce(x[:len(x)-1], y), bruteForce(x, y[:len(y)-1])
	if a > b {
		return a
	}
	return b
}

func check(t *testing.T, name string, x, y []int, want int) {
	t.Helper()
	it, rec := Iterative(x, y), Recursive(x, y)
	if it.Length != want || rec.Length != want {
		t.Errorf("%s: panjang iteratif=%d rekursif=%d, want %d", name, it.Length, rec.Length, want)
	}
	if err := Validate(it, x, y); err != nil {
		t.Errorf("%s: hasil iteratif tidak valid: %v", name, err)
	}
	if err := Validate(rec, x, y); err != nil {
		t.Errorf("%s: hasil rekursif tidak valid: %v", name, err)
	}
	// Aturan tie-breaking yang sama → sequence hasil identik.
	if !reflect.DeepEqual(it.Sequence, rec.Sequence) {
		t.Errorf("%s: sequence berbeda: iteratif=%v rekursif=%v", name, it.Sequence, rec.Sequence)
	}
}

func TestCases(t *testing.T) {
	for _, c := range cases {
		check(t, c.name, c.x, c.y, c.want)
	}
}

// Permutasi ID unik (bentuk input sebenarnya dari dua ranking) dibandingkan dengan brute force.
func TestRandomPermutations(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for trial := 0; trial < 200; trial++ {
		n := rng.Intn(9) + 1
		x := rng.Perm(n)
		y := rng.Perm(n)
		check(t, "permutasi", x, y, bruteForce(x, y))
	}
}

// Sequence dengan elemen berulang sebagai pengujian umum tambahan.
func TestRandomWithRepeats(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	for trial := 0; trial < 200; trial++ {
		x := make([]int, rng.Intn(9))
		y := make([]int, rng.Intn(9))
		for i := range x {
			x[i] = rng.Intn(4)
		}
		for i := range y {
			y[i] = rng.Intn(4)
		}
		check(t, "berulang", x, y, bruteForce(x, y))
	}
}

func TestLargeRankingPermutation(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	n := 1500
	x := rng.Perm(n)
	y := append([]int(nil), x...)
	for k := 0; k < 100; k++ { // beberapa pertukaran → ranking hampir sama
		i, j := rng.Intn(n), rng.Intn(n)
		y[i], y[j] = y[j], y[i]
	}
	it, rec := Iterative(x, y), Recursive(x, y)
	if it.Length != rec.Length {
		t.Fatalf("panjang berbeda: %d vs %d", it.Length, rec.Length)
	}
	if err := Validate(rec, x, y); err != nil {
		t.Fatal(err)
	}
}

func TestMemoSentinel(t *testing.T) {
	x, y := []int{1, 2, 3}, []int{4, 5, 6} // semua LCS = 0
	memo := RecursiveMemo(x, y)
	if memo.At(3, 3) != 0 {
		t.Fatalf("nilai 0 yang sah harus tersimpan, dapat %d", memo.At(3, 3))
	}
	if ComputedCells(memo) == 0 {
		t.Fatal("sel memo yang dihitung harus tercatat")
	}
}

func TestIsSubsequence(t *testing.T) {
	if !IsSubsequence([]int{1, 3}, []int{1, 2, 3}) || IsSubsequence([]int{3, 1}, []int{1, 2, 3}) {
		t.Fatal("IsSubsequence salah")
	}
	if !IsSubsequence(nil, []int{1}) {
		t.Fatal("sequence kosong adalah subsequence dari apa pun")
	}
}

func TestLengthMatchesIterative(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	for trial := 0; trial < 200; trial++ {
		x := make([]int, rng.Intn(12))
		y := make([]int, rng.Intn(12))
		for i := range x {
			x[i] = rng.Intn(5)
		}
		for i := range y {
			y[i] = rng.Intn(5)
		}
		if got, want := Length(x, y), Iterative(x, y).Length; got != want {
			t.Fatalf("Length(%v,%v) = %d, want %d", x, y, got, want)
		}
	}
}

func TestRandomBaseline(t *testing.T) {
	x := rand.New(rand.NewSource(1)).Perm(400)
	a, b := RandomBaseline(x, 5, 42), RandomBaseline(x, 5, 42)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("pembanding acak harus deterministik untuk seed yang sama")
	}
	if a.Trials != 5 || len(a.Lengths) != 5 || a.MinLength < 1 || a.MaxLength > 400 || a.MinLength > a.MaxLength {
		t.Fatalf("pembanding tidak wajar: %+v", a)
	}
	// LCS dua permutasi acak berukuran n berada di sekitar 2√n (≈ 40 untuk n = 400).
	if a.MeanLength < 20 || a.MeanLength > 60 {
		t.Errorf("rata-rata LCS acak %.1f jauh dari 2√n = %.1f", a.MeanLength, a.Theoretical)
	}
	if e := RandomBaseline(nil, 5, 1); e.MeanLength != 0 || len(e.Lengths) != 0 {
		t.Errorf("sequence kosong: %+v", e)
	}
}
