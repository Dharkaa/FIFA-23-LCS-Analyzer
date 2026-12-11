package benchmark

import (
	"fmt"
	"os"
	"testing"

	"fifa23-lcs-analyzer/internal/data"
	"fifa23-lcs-analyzer/internal/lcs"
	"fifa23-lcs-analyzer/internal/population"
	"fifa23-lcs-analyzer/internal/ranking"
)

func TestGeneratePairIsPermutation(t *testing.T) {
	for p := range Patterns {
		if p == PatternDataset {
			continue
		}
		x, y, err := GeneratePair(p, 237, 42)
		if err != nil {
			t.Fatal(err)
		}
		if err := ranking.CheckInvariants(x, y); err != nil {
			t.Errorf("pola %s bukan permutasi dari set yang sama: %v", p, err)
		}
		x2, y2, _ := GeneratePair(p, 237, 42)
		for i := range y {
			if y[i] != y2[i] || x[i] != x2[i] {
				t.Fatalf("pola %s tidak deterministik", p)
			}
		}
	}
}

func TestMeasure(t *testing.T) {
	x, y, _ := GeneratePair(PatternRandom, 200, 1)
	m, err := Measure(x, y, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Valid || m.IterativeNs <= 0 || m.RecursiveNs <= 0 || m.IterativeAllocBytes == 0 {
		t.Fatalf("pengukuran tidak lengkap: %+v", m)
	}
}

// Benchmark standar Go: go test ./internal/benchmark -bench=. -benchmem
var benchSizes = []int{100, 500, 1000}

func BenchmarkIterative(b *testing.B) {
	for _, n := range benchSizes {
		x, y, _ := GeneratePair(PatternRandom, n, 42)
		b.Run(fmt.Sprintf("random/n=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				lcs.Iterative(x, y)
			}
		})
	}
}

func BenchmarkRecursiveMemo(b *testing.B) {
	for _, n := range benchSizes {
		x, y, _ := GeneratePair(PatternRandom, n, 42)
		b.Run(fmt.Sprintf("random/n=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				lcs.Recursive(x, y)
			}
		})
	}
}

// BenchmarkDataset memakai populasi FIFA 23 yang sama (sampel deterministik, seed 42).
func BenchmarkDataset(b *testing.B) {
	path := "../../dataset/raw/FIFA23_official_data.csv"
	if _, err := os.Stat(path); err != nil {
		b.Skip("dataset tidak ditemukan")
	}
	ds, err := data.LoadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	for _, n := range benchSizes {
		pop, err := population.Build(ds.Players, population.Config{Mode: population.ModeSample, SampleSize: n, Seed: 42}, 0)
		if err != nil {
			b.Fatal(err)
		}
		pair, _ := ranking.Build(pop.Players)
		b.Run(fmt.Sprintf("iterative/n=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				lcs.Iterative(pair.X, pair.Y)
			}
		})
		b.Run(fmt.Sprintf("recursive/n=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				lcs.Recursive(pair.X, pair.Y)
			}
		})
	}
}
