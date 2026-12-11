package lcs

// notComputed adalah sentinel untuk sel memo yang belum dihitung.
// Nilai 0 adalah hasil LCS yang sah, jadi tidak boleh dipakai sebagai penanda.
const notComputed int32 = -1

type recursiveSolver struct {
	x, y []int
	memo Table
}

// solve adalah LCS_RECURSIVE(i, j) dari README bagian 8.3.
func (s *recursiveSolver) solve(i, j int) int32 {
	if i == 0 || j == 0 {
		return 0
	}
	k := i*s.memo.Cols + j
	if v := s.memo.Data[k]; v != notComputed {
		return v
	}
	var v int32
	if s.x[i-1] == s.y[j-1] {
		v = 1 + s.solve(i-1, j-1)
	} else {
		up := s.solve(i-1, j)
		left := s.solve(i, j-1)
		if up >= left {
			v = up
		} else {
			v = left
		}
	}
	s.memo.Data[k] = v
	return v
}

// RecursiveMemo menjalankan LCS top-down dengan memoization dan mengembalikan
// tabel memo. Baris 0 dan kolom 0 diisi 0 (kasus dasar); sel lain yang tidak
// pernah dikunjungi tetap bernilai -1.
//
// Waktu terburuk O(n×m), ruang O(n×m) ditambah stack rekursi sedalam ≤ n+m.
func RecursiveMemo(x, y []int) Table {
	n, m := len(x), len(y)
	t := newTable(n, m)
	for i := 1; i <= n; i++ {
		row := t.Data[i*t.Cols : (i+1)*t.Cols]
		for j := 1; j <= m; j++ {
			row[j] = notComputed
		}
	}
	s := &recursiveSolver{x: x, y: y, memo: t}
	s.solve(n, m)
	return t
}

// Recursive menghitung LCS top-down lalu merekonstruksi salah satu LCS valid dari memo.
func Recursive(x, y []int) Result {
	t := RecursiveMemo(x, y)
	seq := Reconstruct(t.At, x, y)
	return Result{Length: int(t.At(len(x), len(y))), Sequence: seq}
}

// ComputedCells menghitung jumlah sel memo (selain baris/kolom 0) yang benar-benar dihitung.
func ComputedCells(memo Table) int {
	c := 0
	for i := 1; i < memo.Rows; i++ {
		for j := 1; j < memo.Cols; j++ {
			if memo.At(i, j) != notComputed {
				c++
			}
		}
	}
	return c
}
