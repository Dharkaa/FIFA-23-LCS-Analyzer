// Package population membentuk SATU populasi pemain yang dipakai bersama
// oleh ranking Overall dan ranking Potential (metode Same Population).
//
// Filter dan sampling di sini tidak pernah memakai nilai Overall atau Potential.
package population

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"

	"fifa23-lcs-analyzer/internal/data"
)

// Mode pembentukan populasi.
const (
	ModeAllValid = "all_valid" // semua pemain valid setelah filter
	ModeSample   = "sample"    // sampel deterministik berukuran N dengan seed
)

// Filters adalah filter metadata bersama. Nilai nil/kosong berarti tidak dipakai.
type Filters struct {
	Position *string `json:"position"`
	Club     *string `json:"club"`
	AgeMin   *int    `json:"age_min"`
	AgeMax   *int    `json:"age_max"`
}

// Config adalah permintaan pembentukan populasi.
type Config struct {
	Mode       string  `json:"mode"`
	SampleSize int     `json:"sample_size"`
	Seed       int64   `json:"seed"`
	Filters    Filters `json:"filters"`
}

// Population adalah hasil pembentukan populasi bersama.
type Population struct {
	Players      []data.Player `json:"-"` // diurutkan berdasarkan ID ascending
	Mode         string        `json:"mode"`
	Size         int           `json:"size"`
	FilteredSize int           `json:"filtered_size"` // ukuran setelah filter, sebelum sampling
	SampleSize   int           `json:"sample_size,omitempty"`
	Seed         int64         `json:"seed"`
	Filters      Filters       `json:"filters"`
	Criteria     string        `json:"criteria"`
}

// InputError menandai kesalahan input pengguna (dipetakan ke HTTP 400).
type InputError struct{ Msg string }

func (e *InputError) Error() string { return e.Msg }

func inputErr(format string, a ...any) error { return &InputError{Msg: fmt.Sprintf(format, a...)} }

// Build membentuk populasi bersama dari daftar pemain valid.
// maxSize adalah batas aman ukuran populasi (0 = tanpa batas).
func Build(players []data.Player, cfg Config, maxSize int) (*Population, error) {
	if cfg.Mode == "" {
		cfg.Mode = ModeAllValid
	}
	if cfg.Mode != ModeAllValid && cfg.Mode != ModeSample {
		return nil, inputErr("mode populasi %q tidak dikenal (gunakan %q atau %q)", cfg.Mode, ModeAllValid, ModeSample)
	}
	f := cleanFilters(cfg.Filters)
	if f.AgeMin != nil && f.AgeMax != nil && *f.AgeMin > *f.AgeMax {
		return nil, inputErr("age_min (%d) lebih besar dari age_max (%d)", *f.AgeMin, *f.AgeMax)
	}

	// 1) Filter bersama — diterapkan sekali, sebelum ranking apa pun dibuat.
	filtered := Filter(players, f)
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].ID < filtered[j].ID })
	if len(filtered) == 0 {
		return nil, inputErr("tidak ada pemain yang memenuhi filter")
	}

	pop := &Population{Mode: cfg.Mode, FilteredSize: len(filtered), Seed: cfg.Seed, Filters: f}

	// 2) Sampling deterministik opsional — tanpa melihat Overall/Potential.
	switch cfg.Mode {
	case ModeAllValid:
		if maxSize > 0 && len(filtered) > maxSize {
			return nil, inputErr("populasi berisi %d pemain, melebihi batas aman %d. Gunakan mode sampel atau filter yang lebih sempit", len(filtered), maxSize)
		}
		pop.Players = filtered
	case ModeSample:
		if cfg.SampleSize <= 0 {
			return nil, inputErr("ukuran sampel harus lebih dari 0")
		}
		if cfg.SampleSize > len(filtered) {
			return nil, inputErr("ukuran sampel %d melebihi jumlah pemain setelah filter (%d)", cfg.SampleSize, len(filtered))
		}
		if maxSize > 0 && cfg.SampleSize > maxSize {
			return nil, inputErr("ukuran sampel %d melebihi batas aman %d", cfg.SampleSize, maxSize)
		}
		pop.Players = Sample(filtered, cfg.SampleSize, cfg.Seed)
		pop.SampleSize = cfg.SampleSize
	}
	pop.Size = len(pop.Players)
	pop.Criteria = describe(pop)
	return pop, nil
}

// ===================== FILTER BERSAMA =====================

// lolosFilter memeriksa apakah satu pemain memenuhi semua filter metadata.
// Filter usia hanya meloloskan pemain dengan usia yang diketahui (Age ≠ 0).
func lolosFilter(p data.Player, f Filters) bool {
	if f.Position != nil && !strings.EqualFold(p.Position, *f.Position) {
		return false
	}
	if f.Club != nil && !strings.EqualFold(p.Club, *f.Club) {
		return false
	}
	if f.AgeMin != nil && (p.Age == 0 || p.Age < *f.AgeMin) {
		return false
	}
	if f.AgeMax != nil && (p.Age == 0 || p.Age > *f.AgeMax) {
		return false
	}
	return true
}

// Filter mengembalikan salinan pemain yang memenuhi filter metadata.
// Filter dijalankan SEKALI sebelum ranking dibuat, sehingga ranking Overall dan
// ranking Potential selalu berasal dari himpunan pemain yang sama. O(P) untuk P pemain.
func Filter(players []data.Player, f Filters) []data.Player {
	hasil := make([]data.Player, 0, len(players))
	i := 0
	for i < len(players) {
		if lolosFilter(players[i], f) {
			hasil = append(hasil, players[i])
		}
		i += 1
	}
	return hasil
}

// ===================== SAMPLING DETERMINISTIK =====================

// Sample mengambil k pemain secara deterministik dari players (yang sudah diurutkan
// berdasarkan ID) memakai partial Fisher–Yates dengan seed. Hasil diurutkan ID ascending.
// Seed dan parameter yang sama selalu menghasilkan anggota yang sama.
// Sampling tidak melihat Overall/Potential, sehingga tidak bias terhadap rating.
func Sample(players []data.Player, k int, seed int64) []data.Player {
	kumpulan := append([]data.Player(nil), players...)
	acak := rand.New(rand.NewSource(seed))
	i := 0
	for i < k {
		// pilih satu indeks acak dari bagian yang belum terpilih [i, len)
		j := i + acak.Intn(len(kumpulan)-i)
		kumpulan[i], kumpulan[j] = kumpulan[j], kumpulan[i]
		i += 1
	}
	sampel := kumpulan[:k:k]
	sort.Slice(sampel, func(a, b int) bool { return sampel[a].ID < sampel[b].ID })
	return sampel
}

func cleanFilters(f Filters) Filters {
	if f.Position != nil {
		v := strings.TrimSpace(*f.Position)
		if v == "" {
			f.Position = nil
		} else {
			f.Position = &v
		}
	}
	if f.Club != nil {
		v := strings.TrimSpace(*f.Club)
		if v == "" {
			f.Club = nil
		} else {
			f.Club = &v
		}
	}
	return f
}

func describe(p *Population) string {
	var parts []string
	if p.Filters.Position != nil {
		parts = append(parts, "posisi = "+*p.Filters.Position)
	}
	if p.Filters.Club != nil {
		parts = append(parts, "klub = "+*p.Filters.Club)
	}
	if p.Filters.AgeMin != nil {
		parts = append(parts, fmt.Sprintf("usia ≥ %d", *p.Filters.AgeMin))
	}
	if p.Filters.AgeMax != nil {
		parts = append(parts, fmt.Sprintf("usia ≤ %d", *p.Filters.AgeMax))
	}
	filter := "tanpa filter"
	if len(parts) > 0 {
		filter = "filter: " + strings.Join(parts, ", ")
	}
	if p.Mode == ModeSample {
		return fmt.Sprintf("Sampel deterministik %d dari %d pemain valid (%s), seed %d", p.Size, p.FilteredSize, filter, p.Seed)
	}
	return fmt.Sprintf("Seluruh %d pemain valid (%s)", p.Size, filter)
}
