package lcs

// ===================== LCS REKURSIF (TOP-DOWN + MEMOIZATION) =====================

// belumDihitung adalah sentinel untuk state memo yang belum dihitung.
// Nilai 0 adalah panjang LCS yang sah, jadi TIDAK boleh dipakai sebagai penanda.
const belumDihitung int32 = -1

// pemecahRekursif menyimpan input dan tabel memo selama rekursi berjalan.
type pemecahRekursif struct {
	x, y []int
	memo Table
}

// solve adalah LCS_RECURSIVE(i, j): panjang LCS dari X[0..i-1] dan Y[0..j-1].
//
// Urutan kerja satu state (i, j):
//  1. Jika i == 0 atau j == 0 → kasus dasar, kembalikan 0.
//  2. Jika memo[i][j] sudah dihitung → kembalikan nilai memo (tidak dihitung ulang).
//  3. Jika X[i-1] == Y[j-1] → 1 + solve(i-1, j-1).
//  4. Jika berbeda → max(solve(i-1, j), solve(i, j-1)).
//  5. Simpan hasil ke memo[i][j].
//
// Karena langkah 2, setiap state (i, j) dihitung PALING BANYAK satu kali.
// Jumlah state yang mungkin ≤ (n+1)(m+1), sehingga waktu terburuk O(n × m).
// Tanpa memoization, submasalah yang sama dihitung berulang kali dan waktunya
// dapat tumbuh eksponensial.
func (p *pemecahRekursif) solve(i, j int) int32 {
	if i == 0 || j == 0 {
		return 0
	}
	indeks := i*p.memo.Cols + j
	nilaiMemo := p.memo.Data[indeks]
	if nilaiMemo != belumDihitung {
		return nilaiMemo
	}

	var hasil int32
	if p.x[i-1] == p.y[j-1] {
		hasil = 1 + p.solve(i-1, j-1)
	} else {
		atas := p.solve(i-1, j)
		kiri := p.solve(i, j-1)
		if atas >= kiri {
			hasil = atas
		} else {
			hasil = kiri
		}
	}
	p.memo.Data[indeks] = hasil
	return hasil
}

// RecursiveMemo menjalankan LCS top-down dengan memoization dan mengembalikan
// tabel memo. Baris 0 dan kolom 0 berisi 0 (kasus dasar); state lain yang tidak
// pernah dikunjungi rekursi tetap bernilai -1.
//
// Waktu terburuk O(n × m). Ruang O(n × m) untuk memo ditambah call stack
// rekursi yang kedalamannya paling banyak n + m (setiap pemanggilan mengurangi
// i atau j minimal satu).
func RecursiveMemo(x, y []int) Table {
	n := len(x)
	m := len(y)
	memo := buatTabel(n, m)

	// Tandai semua state non-basis sebagai "belum dihitung".
	i := 1
	for i <= n {
		baris := memo.Data[i*memo.Cols : (i+1)*memo.Cols]
		j := 1
		for j <= m {
			baris[j] = belumDihitung
			j += 1
		}
		i += 1
	}

	pemecah := &pemecahRekursif{x: x, y: y, memo: memo}
	pemecah.solve(n, m)
	return memo
}

// Recursive menghitung LCS top-down lalu merekonstruksi salah satu LCS valid dari memo.
func Recursive(x, y []int) Result {
	memo := RecursiveMemo(x, y)
	sequence := Reconstruct(memo.At, x, y)
	return Result{Length: int(memo.At(len(x), len(y))), Sequence: sequence}
}

// ComputedCells menghitung jumlah state memo (selain baris/kolom 0) yang benar-benar
// dihitung oleh rekursi. Nilainya ≤ n × m; rasionya terhadap n × m ditampilkan
// sebagai "state memo dihitung" di halaman Performa.
func ComputedCells(memo Table) int {
	jumlah := 0
	i := 1
	for i < memo.Rows {
		j := 1
		for j < memo.Cols {
			if memo.At(i, j) != belumDihitung {
				jumlah += 1
			}
			j += 1
		}
		i += 1
	}
	return jumlah
}
