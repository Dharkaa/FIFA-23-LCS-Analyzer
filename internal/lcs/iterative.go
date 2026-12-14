// Package lcs berisi dua implementasi Longest Common Subsequence:
//   - Iteratif (Bottom-Up Dynamic Programming)
//   - Rekursif (Top-Down Dynamic Programming dengan memoization)
//
// beserta rekonstruksi sequence, validasi hasil, dan pembanding acak.
//
// Notasi yang dipakai di seluruh paket:
//
//	X = sequence Player ID ranking Overall,   n = len(X)
//	Y = sequence Player ID ranking Potential, m = len(Y)
//	Pada metode Same Population, n = m = N (ukuran populasi).
package lcs

// ===================== TIPE DATA =====================

// Table adalah tabel DP berukuran (n+1) × (m+1) yang disimpan dalam SATU slice
// kontigu (baris demi baris). Nilai bertipe int32 (cukup untuk panjang sequence
// hingga 2^31-1) agar kebutuhan memori setengah dari int 64-bit:
// 4(n+1)(m+1) byte, mis. ±4 MB untuk n = m = 1.000.
type Table struct {
	Rows int // n + 1
	Cols int // m + 1
	Data []int32
}

// Result adalah hasil satu algoritma LCS.
type Result struct {
	Length   int   `json:"length"`
	Sequence []int `json:"lcs_ids"`
}

// buatTabel menyiapkan tabel (n+1) × (m+1) berisi nol.
// Baris 0 dan kolom 0 otomatis menjadi kasus dasar DP[i][0] = DP[0][j] = 0.
func buatTabel(n, m int) Table {
	return Table{Rows: n + 1, Cols: m + 1, Data: make([]int32, (n+1)*(m+1))}
}

// At mengembalikan DP[i][j].
func (t Table) At(i, j int) int32 { return t.Data[i*t.Cols+j] }

// ===================== LCS ITERATIF (BOTTOM-UP) =====================

// IterativeTable mengisi tabel DP secara bottom-up, dari indeks kecil ke indeks besar:
//
//	DP[i][0] = DP[0][j] = 0
//	DP[i][j] = 1 + DP[i-1][j-1]               jika X[i-1] == Y[j-1]
//	DP[i][j] = max(DP[i-1][j], DP[i][j-1])    jika berbeda
//
// Analisis:
//   - Ukuran input: n dan m.
//   - Operasi dasar: satu perbandingan ID X[i-1] == Y[j-1] beserta pengisian satu sel.
//   - Setiap sel non-basis (i ≥ 1, j ≥ 1) diproses tepat satu kali → n × m kali.
//   - Waktu O(n × m), ruang O(n × m) untuk tabel.
func IterativeTable(x, y []int) Table {
	n := len(x)
	m := len(y)
	tabel := buatTabel(n, m)
	lebar := tabel.Cols

	i := 1
	for i <= n {
		barisIni := tabel.Data[i*lebar : (i+1)*lebar]  // DP[i][*]
		barisAtas := tabel.Data[(i-1)*lebar : i*lebar] // DP[i-1][*]
		idX := x[i-1]

		j := 1
		for j <= m {
			if idX == y[j-1] {
				// ID cocok: perpanjang LCS dari sel diagonal.
				barisIni[j] = barisAtas[j-1] + 1
			} else if barisAtas[j] >= barisIni[j-1] {
				// Tidak cocok: ambil maksimum atas/kiri (atas dipilih bila sama).
				barisIni[j] = barisAtas[j]
			} else {
				barisIni[j] = barisIni[j-1]
			}
			j += 1
		}
		i += 1
	}
	return tabel
}

// Iterative menghitung LCS secara bottom-up lalu merekonstruksi salah satu LCS valid.
// Panjang LCS berada di sel terakhir DP[n][m].
func Iterative(x, y []int) Result {
	tabel := IterativeTable(x, y)
	sequence := Reconstruct(tabel.At, x, y)
	return Result{Length: int(tabel.At(len(x), len(y))), Sequence: sequence}
}
