// Package benchmark mengukur performa LCS iteratif dan rekursif pada input identik.
//
// Prosedur (README bagian 12.5): sequence disiapkan sebelum timer dimulai
// (filter, sampling, dan sorting O(N log N) TIDAK ikut diukur); waktu yang diukur
// adalah pemanggilan algoritma utuh: alokasi tabel DP/memo, pengisian state, dan
// rekonstruksi O(n+m). Kedua algoritma dijalankan terpisah dan hasilnya diverifikasi.
//
// Alokasi heap per eksekusi diambil dari selisih runtime.MemStats.TotalAlloc dibagi
// jumlah eksekusi. Angka ini BUKAN puncak pemakaian RAM proses dan tidak menghitung
// stack goroutine (stack rekursi tidak dialokasikan sebagai heap).
package benchmark

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"fifa23-lcs-analyzer/internal/lcs"
)

// Pola pasangan sequence untuk eksperimen ukuran input.
const (
	PatternDataset       = "dataset"        // sampel FIFA 23 → ranking Overall vs Potential
	PatternNearIdentical = "near_identical" // ranking hampir sama (sedikit pertukaran)
	PatternRandom        = "random"         // permutasi acak (banyak perubahan urutan)
	PatternBlockMoves    = "block_moves"    // beberapa blok elemen berpindah posisi
)

// Patterns adalah daftar pola yang didukung beserta deskripsinya.
var Patterns = map[string]string{
	PatternDataset:       "Studi kasus: sampel pemain FIFA 23, ranking Overall vs Potential",
	PatternNearIdentical: "Sintetis: ranking hampir sama (±2% pasangan bertukar)",
	PatternRandom:        "Sintetis: permutasi acak (banyak perubahan urutan)",
	PatternBlockMoves:    "Sintetis: 10 blok elemen diacak posisinya",
}

// GeneratePair membuat pasangan permutasi ID 1..n yang deterministik untuk seed tertentu.
// Kedua sequence selalu berisi himpunan ID yang sama tanpa duplikat.
func GeneratePair(pattern string, n int, seed int64) (x, y []int, err error) {
	if n <= 0 {
		return nil, nil, fmt.Errorf("ukuran harus > 0")
	}
	rng := rand.New(rand.NewSource(seed))
	x = make([]int, n)
	for i := range x {
		x[i] = i + 1
	}
	y = append([]int(nil), x...)
	switch pattern {
	case PatternNearIdentical:
		swaps := n / 50
		if swaps < 1 {
			swaps = 1
		}
		for k := 0; k < swaps; k++ {
			i, j := rng.Intn(n), rng.Intn(n)
			y[i], y[j] = y[j], y[i]
		}
	case PatternRandom:
		rng.Shuffle(n, func(i, j int) { y[i], y[j] = y[j], y[i] })
	case PatternBlockMoves:
		blocks := 10
		if n < blocks {
			blocks = n
		}
		size := (n + blocks - 1) / blocks
		var parts [][]int
		for s := 0; s < n; s += size {
			e := s + size
			if e > n {
				e = n
			}
			parts = append(parts, x[s:e])
		}
		rng.Shuffle(len(parts), func(i, j int) { parts[i], parts[j] = parts[j], parts[i] })
		y = y[:0]
		for _, p := range parts {
			y = append(y, p...)
		}
	default:
		return nil, nil, fmt.Errorf("pola %q tidak dikenal", pattern)
	}
	return x, y, nil
}

// Measurement adalah hasil pengukuran untuk satu ukuran input.
type Measurement struct {
	N                   int     `json:"n"`
	M                   int     `json:"m"`
	Repetitions         int     `json:"repetitions"`
	LCSLength           int     `json:"lcs_length"`
	IterativeNs         int64   `json:"iterative_ns"` // median
	RecursiveNs         int64   `json:"recursive_memo_ns"`
	IterativeMinNs      int64   `json:"iterative_min_ns"`
	RecursiveMinNs      int64   `json:"recursive_memo_min_ns"`
	IterativeAllocBytes uint64  `json:"iterative_alloc_bytes"` // alokasi heap (TotalAlloc) per eksekusi
	RecursiveAllocBytes uint64  `json:"recursive_memo_alloc_bytes"`
	RecursiveCellsRatio float64 `json:"recursive_cells_ratio"` // state memo yang dihitung / n×m
	// Jumlah eksekusi di dalam satu sampel (≥ 1); waktu di atas sudah dibagi angka ini.
	IterativeRunsPerSample int  `json:"iterative_runs_per_sample"`
	RecursiveRunsPerSample int  `json:"recursive_memo_runs_per_sample"`
	ResultsMatch           bool `json:"results_match"`
	Valid                  bool `json:"valid"`
}

// Measure menjalankan kedua algoritma sebanyak reps kali pada pasangan (x, y) yang identik.
// Iteratif diukur seluruhnya terlebih dahulu, kemudian GC, lalu rekursif, sehingga dua
// tabel besar tidak tersimpan bersamaan.
func Measure(x, y []int, reps int) (Measurement, error) {
	if reps < 1 {
		reps = 1
	}
	m := Measurement{N: len(x), M: len(y), Repetitions: reps}

	itTimes, itAlloc, itInner, itRes := run(reps, func() lcs.Result { return lcs.Iterative(x, y) })
	recTimes, recAlloc, recInner, recRes := run(reps, func() lcs.Result { return lcs.Recursive(x, y) })
	m.IterativeRunsPerSample, m.RecursiveRunsPerSample = itInner, recInner

	m.IterativeNs, m.IterativeMinNs = median(itTimes), itTimes[0]
	m.RecursiveNs, m.RecursiveMinNs = median(recTimes), recTimes[0]
	m.IterativeAllocBytes, m.RecursiveAllocBytes = itAlloc, recAlloc
	m.LCSLength = itRes.Length

	// Verifikasi sebelum hasil waktu diterima.
	m.ResultsMatch = itRes.Length == recRes.Length
	errIt, errRec := lcs.Validate(itRes, x, y), lcs.Validate(recRes, x, y)
	m.Valid = m.ResultsMatch && errIt == nil && errRec == nil
	if !m.Valid {
		return m, fmt.Errorf("verifikasi gagal untuk n=%d: match=%v iteratif=%v rekursif=%v", len(x), m.ResultsMatch, errIt, errRec)
	}

	if len(x) > 0 && len(y) > 0 {
		memo := lcs.RecursiveMemo(x, y) // di luar timer, hanya untuk statistik
		m.RecursiveCellsRatio = float64(lcs.ComputedCells(memo)) / float64(len(x)*len(y))
	}
	runtime.GC()
	return m, nil
}

// minSampleNs adalah durasi minimum satu sampel. Eksekusi yang lebih singkat diulang
// beberapa kali di dalam satu sampel lalu dirata-rata, agar tidak tenggelam di bawah
// resolusi timer (terutama di browser/WebAssembly dan Windows).
const (
	minSampleNs = int64(time.Millisecond)
	maxInner    = 1 << 20
)

// run mengukur fn sebanyak reps sampel dan mengembalikan durasi per eksekusi (terurut),
// rata-rata byte yang dialokasikan per eksekusi, jumlah eksekusi per sampel, dan hasil terakhir.
func run(reps int, fn func() lcs.Result) ([]int64, uint64, int, lcs.Result) {
	var res lcs.Result
	// Kalibrasi (juga berfungsi sebagai pemanasan): gandakan jumlah eksekusi per sampel
	// sampai satu sampel berlangsung ≥ minSampleNs.
	inner := 1
	for {
		t0 := nowNs()
		for i := 0; i < inner; i++ {
			res = fn()
		}
		if nowNs()-t0 >= minSampleNs || inner >= maxInner {
			break
		}
		inner *= 2
	}

	runtime.GC()
	var before, after runtime.MemStats
	times := make([]int64, reps)
	runtime.ReadMemStats(&before)
	for r := 0; r < reps; r++ {
		t0 := nowNs()
		for i := 0; i < inner; i++ {
			res = fn()
		}
		times[r] = (nowNs() - t0) / int64(inner)
	}
	runtime.ReadMemStats(&after)
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	return times, (after.TotalAlloc - before.TotalAlloc) / uint64(reps*inner), inner, res
}

// NowNs mengembalikan waktu monotonic resolusi tinggi dalam nanodetik (titik nol bebas):
// QueryPerformanceCounter di Windows, time.Now di platform lain. Dipakai juga oleh
// handler untuk mencatat waktu satu kali analisis.
func NowNs() int64 { return nowNs() }

func median(sorted []int64) int64 {
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}

// Environment mencatat kondisi eksperimen.
type Environment struct {
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	NumCPU    int    `json:"num_cpu"`
	CPUModel  string `json:"cpu_model,omitempty"`
	Timer     string `json:"timer"`
	Statistic string `json:"statistic"`
}

// Env mengembalikan informasi lingkungan eksekusi saat ini.
func Env() Environment {
	return Environment{
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		NumCPU:    runtime.NumCPU(),
		CPUModel:  cpuModel(),
		Timer: clockName() + " di sekitar pemanggilan algoritma (termasuk alokasi tabel DP/memo dan rekonstruksi); " +
			"satu sampel ≥ 1 ms, eksekusi singkat diulang di dalam sampel lalu dirata-rata",
		Statistic: "median dari beberapa pengulangan; alokasi heap = selisih runtime.MemStats.TotalAlloc per eksekusi (bukan puncak RAM, stack rekursi tidak termasuk)",
	}
}

func cpuModel() string {
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		// Windows tidak punya /proc/cpuinfo; pakai identitas prosesor dari environment.
		return strings.TrimSpace(os.Getenv("PROCESSOR_IDENTIFIER"))
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "model name") {
			if i := strings.Index(line, ":"); i >= 0 {
				return strings.TrimSpace(line[i+1:])
			}
		}
	}
	return ""
}
