package lcs

import "fmt"

// Cell adalah koordinat (i, j) pada tabel DP.
type Cell struct {
	I int `json:"i"`
	J int `json:"j"`
}

// Reconstruct menelusuri tabel dari (n, m) ke (0, 0) dan mengembalikan salah satu LCS.
// at(i, j) mengembalikan DP[i][j]. Aturan tie-breaking sama untuk kedua algoritma:
// bila nilai atas dan kiri sama, pilih sel ATAS (i-1).
//
// Untuk tabel memo rekursif, semua sel yang dilalui jalur ini pasti sudah dihitung:
// pada sel yang tidak cocok, solve() memanggil kedua tetangga (atas dan kiri);
// pada sel yang cocok, solve() memanggil sel diagonal.
func Reconstruct(at func(i, j int) int32, x, y []int) []int {
	seq, _ := ReconstructPath(at, x, y)
	return seq
}

// ReconstructPath sama dengan Reconstruct, tetapi juga mengembalikan sel yang dilalui
// (dipakai untuk visualisasi tabel DP).
func ReconstructPath(at func(i, j int) int32, x, y []int) ([]int, []Cell) {
	i, j := len(x), len(y)
	rev := make([]int, 0, at(i, j))
	path := []Cell{{i, j}}
	for i > 0 && j > 0 {
		if x[i-1] == y[j-1] {
			rev = append(rev, x[i-1])
			i--
			j--
		} else if at(i-1, j) >= at(i, j-1) {
			i--
		} else {
			j--
		}
		path = append(path, Cell{i, j})
	}
	for l, r := 0, len(rev)-1; l < r; l, r = l+1, r-1 {
		rev[l], rev[r] = rev[r], rev[l]
	}
	return rev, path
}

// IsSubsequence memeriksa apakah sub adalah subsequence dari seq.
func IsSubsequence(sub, seq []int) bool {
	k := 0
	for _, v := range seq {
		if k < len(sub) && sub[k] == v {
			k++
		}
	}
	return k == len(sub)
}

// Validate memastikan res adalah LCS yang sah untuk x dan y:
// panjang sequence sama dengan Length dan merupakan subsequence dari x dan y.
func Validate(res Result, x, y []int) error {
	if len(res.Sequence) != res.Length {
		return fmt.Errorf("panjang sequence hasil (%d) ≠ panjang LCS (%d)", len(res.Sequence), res.Length)
	}
	if !IsSubsequence(res.Sequence, x) {
		return fmt.Errorf("hasil bukan subsequence dari X")
	}
	if !IsSubsequence(res.Sequence, y) {
		return fmt.Errorf("hasil bukan subsequence dari Y")
	}
	return nil
}
