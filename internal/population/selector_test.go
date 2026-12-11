package population

import (
	"errors"
	"testing"

	"fifa23-lcs-analyzer/internal/data"
)

func samplePlayers(n int) []data.Player {
	ps := make([]data.Player, n)
	for i := range ps {
		pos := "ST"
		if i%2 == 0 {
			pos = "GK"
		}
		ps[i] = data.Player{ID: i + 1, Name: "P", Overall: 50 + i%40, Potential: 60 + i%35, Position: pos, Club: "Club", Age: 18 + i%20}
	}
	return ps
}

func ptr[T any](v T) *T { return &v }

func TestAllValid(t *testing.T) {
	pop, err := Build(samplePlayers(10), Config{Mode: ModeAllValid}, 0)
	if err != nil || pop.Size != 10 {
		t.Fatalf("size=%v err=%v", pop, err)
	}
}

func TestFilterAppliedBeforeRanking(t *testing.T) {
	pop, err := Build(samplePlayers(10), Config{Mode: ModeAllValid, Filters: Filters{Position: ptr("gk")}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if pop.Size != 5 {
		t.Fatalf("filter posisi GK harus menghasilkan 5 pemain, dapat %d", pop.Size)
	}
	for _, p := range pop.Players {
		if p.Position != "GK" {
			t.Fatalf("pemain non-GK lolos filter: %+v", p)
		}
	}
}

func TestAgeFilter(t *testing.T) {
	ps := samplePlayers(40)
	ps[0].Age = 0 // usia tidak diketahui
	pop, err := Build(ps, Config{Filters: Filters{AgeMin: ptr(18), AgeMax: ptr(20)}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pop.Players {
		if p.Age < 18 || p.Age > 20 {
			t.Fatalf("usia di luar filter: %+v", p)
		}
	}
}

func TestSamplingDeterministic(t *testing.T) {
	ps := samplePlayers(500)
	a, err := Build(ps, Config{Mode: ModeSample, SampleSize: 50, Seed: 42}, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Build(ps, Config{Mode: ModeSample, SampleSize: 50, Seed: 42}, 0)
	c, _ := Build(ps, Config{Mode: ModeSample, SampleSize: 50, Seed: 7}, 0)
	same := func(x, y []data.Player) bool {
		for i := range x {
			if x[i].ID != y[i].ID {
				return false
			}
		}
		return true
	}
	if !same(a.Players, b.Players) {
		t.Fatal("seed sama harus menghasilkan anggota sampel yang sama")
	}
	if same(a.Players, c.Players) {
		t.Fatal("seed berbeda seharusnya menghasilkan sampel berbeda")
	}
	seen := map[int]bool{}
	for i, p := range a.Players {
		if seen[p.ID] {
			t.Fatal("ID duplikat dalam sampel")
		}
		seen[p.ID] = true
		if i > 0 && a.Players[i-1].ID >= p.ID {
			t.Fatal("sampel harus diurutkan berdasarkan ID")
		}
	}
}

func TestValidation(t *testing.T) {
	ps := samplePlayers(20)
	cases := []Config{
		{Mode: "top_n"},
		{Mode: ModeSample, SampleSize: 0},
		{Mode: ModeSample, SampleSize: -5},
		{Mode: ModeSample, SampleSize: 21},
		{Mode: ModeSample, SampleSize: 15}, // melebihi batas aman 10
		{Mode: ModeAllValid},               // 20 > batas aman 10
		{Filters: Filters{Club: ptr("Tidak Ada")}},
		{Filters: Filters{AgeMin: ptr(30), AgeMax: ptr(20)}},
	}
	for i, c := range cases {
		_, err := Build(ps, c, 10)
		var ie *InputError
		if !errors.As(err, &ie) {
			t.Errorf("kasus %d (%+v) harus InputError, dapat %v", i, c, err)
		}
	}
}
