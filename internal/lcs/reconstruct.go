package lcs

import "fmt"

// ===================== REKONSTRUKSI (BACKTRACKING) =====================

// Cell adalah koordinat (i, j) pada tabel DP.
type Cell struct {
	I int `json:"i"`
	J int `json:"j"`
}

// Reconstruct menelusuri tabel dari (n, m) menuju baris/kolom 0 dan mengembalikan
// salah satu LCS. at(i, j) mengembalikan DP[i][j].
//
// Aturan tie-breaking SAMA untuk kedua algoritma: bila nilai sel atas dan kiri sama,
// pilih sel ATAS (i-1). Karena itu Iteratif dan Rekursif menghasilkan sequence yang
// identik. Jika ada lebih dari satu LCS yang valid, implementasi lain bisa memilih
// sequence berbeda, tetapi panjangnya tetap sama.
//
// Untuk tabel memo rekursif, semua sel yang dilalui jalur ini pasti sudah dihitung:
// pada sel yang tidak cocok, solve() memanggil kedua tetangga (atas dan kiri);
// pada sel yang cocok, solve() memanggil sel diagonal.
//
// Biaya: setiap langkah mengurangi i atau j, jadi paling banyak n + m langkah,
// O(n + m). Biaya ini tidak mengubah kompleksitas dominan O(n × m).
func Reconstruct(at func(i, j int) int32, x, y []int) []int {
	sequence, _ := ReconstructPath(at, x, y)
	return sequence
}

// ReconstructPath sama dengan Reconstruct, tetapi juga mengembalikan sel yang dilalui
// (dipakai untuk visualisasi jalur backtracking di halaman Tabel DP).
func ReconstructPath(at func(i, j int) int32, x, y []int) ([]int, []Cell) {
	i := len(x)
	j := len(y)
	terbalik := make([]int, 0, at(i, j)) // LCS terkumpul dari belakang
	jalur := []Cell{{i, j}}

	for i > 0 && j > 0 {
		if x[i-1] == y[j-1] {
			// ID cocok: ID ini bagian dari LCS, lanjut ke diagonal.
			terbalik = append(terbalik, x[i-1])
			i -= 1
			j -= 1
		} else if at(i-1, j) >= at(i, j-1) {
			i -= 1 // atas (dipilih juga bila atas = kiri)
		} else {
			j -= 1 // kiri
		}
		jalur = append(jalur, Cell{i, j})
	}

	// Balik urutan agar LCS tersusun dari depan ke belakang.
	kiri := 0
	kanan := len(terbalik) - 1
	for kiri < kanan {
		terbalik[kiri], terbalik[kanan] = terbalik[kanan], terbalik[kiri]
		kiri += 1
		kanan -= 1
	}
	return terbalik, jalur
}

// ===================== VALIDASI =====================

// IsSubsequence memeriksa apakah sub adalah subsequence dari seq
// (semua elemen sub muncul di seq dengan urutan yang sama).
func IsSubsequence(sub, seq []int) bool {
	ketemu := 0
	indeks := 0
	for indeks < len(seq) {
		if ketemu < len(sub) && sub[ketemu] == seq[indeks] {
			ketemu += 1
		}
		indeks += 1
	}
	return ketemu == len(sub)
}

// Validate memastikan res adalah common subsequence yang sah untuk x dan y:
// panjang sequence sama dengan Length dan merupakan subsequence dari x dan y.
//
// Catatan: pemeriksaan ini membuktikan hasilnya SAH, tetapi belum membuktikan
// panjangnya MAKSIMUM. Optimalitas didukung oleh relasi DP, kesamaan panjang
// dua implementasi, dan fixture test dengan panjang LCS yang sudah diketahui.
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
