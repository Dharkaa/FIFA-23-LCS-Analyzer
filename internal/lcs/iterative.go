// Package lcs berisi dua implementasi Longest Common Subsequence:
//   - Iteratif (Bottom-Up Dynamic Programming)
//   - Rekursif (Top-Down Dynamic Programming dengan memoization)
//
// beserta rekonstruksi sequence dan validasi hasil.
package lcs

// Table adalah tabel DP berukuran (n+1) x (m+1) yang disimpan dalam satu slice
// kontigu. Nilai bertipe int32 (cukup untuk panjang sequence hingga 2^31-1)
// agar kebutuhan memori setengah dari int 64-bit.
type Table struct {
	Rows int // n + 1
	Cols int // m + 1
	Data []int32
}

func newTable(n, m int) Table {
	return Table{Rows: n + 1, Cols: m + 1, Data: make([]int32, (n+1)*(m+1))}
}

// At mengembalikan DP[i][j].
func (t Table) At(i, j int) int32 { return t.Data[i*t.Cols+j] }

// Result adalah hasil satu algoritma LCS.
type Result struct {
	Length   int   `json:"length"`
	Sequence []int `json:"lcs_ids"`
}

// IterativeTable mengisi tabel DP secara bottom-up.
//
//	DP[i][0] = DP[0][j] = 0
//	DP[i][j] = 1 + DP[i-1][j-1]               jika X[i-1] == Y[j-1]
//	DP[i][j] = max(DP[i-1][j], DP[i][j-1])    jika berbeda
//
// Waktu O(n×m), ruang O(n×m).
func IterativeTable(x, y []int) Table {
	n, m := len(x), len(y)
	t := newTable(n, m)
	cols := t.Cols
	for i := 1; i <= n; i++ {
		row := t.Data[i*cols : (i+1)*cols]
		prev := t.Data[(i-1)*cols : i*cols]
		xi := x[i-1]
		for j := 1; j <= m; j++ {
			if xi == y[j-1] {
				row[j] = prev[j-1] + 1
			} else if prev[j] >= row[j-1] {
				row[j] = prev[j]
			} else {
				row[j] = row[j-1]
			}
		}
	}
	return t
}

// Iterative menghitung LCS secara bottom-up lalu merekonstruksi salah satu LCS valid.
func Iterative(x, y []int) Result {
	t := IterativeTable(x, y)
	seq := Reconstruct(t.At, x, y)
	return Result{Length: int(t.At(len(x), len(y))), Sequence: seq}
}
