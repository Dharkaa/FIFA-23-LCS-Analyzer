package ranking

import (
	"reflect"
	"testing"

	"fifa23-lcs-analyzer/internal/data"
)

// Contoh ilustrasi dari README bagian 7.4.
var example = []data.Player{
	{ID: 101, Name: "Player A", Overall: 91, Potential: 95},
	{ID: 102, Name: "Player B", Overall: 89, Potential: 90},
	{ID: 103, Name: "Player C", Overall: 87, Potential: 93},
	{ID: 104, Name: "Player D", Overall: 85, Potential: 88},
	{ID: 105, Name: "Player E", Overall: 83, Potential: 91},
}

func TestReadmeExample(t *testing.T) {
	p, err := Build(example)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{101, 102, 103, 104, 105}; !reflect.DeepEqual(p.X, want) {
		t.Errorf("ranking Overall = %v, want %v", p.X, want)
	}
	if want := []int{101, 103, 105, 102, 104}; !reflect.DeepEqual(p.Y, want) {
		t.Errorf("ranking Potential = %v, want %v", p.Y, want)
	}
}

func TestTieBreakIDAscending(t *testing.T) {
	pop := []data.Player{
		{ID: 30, Overall: 80, Potential: 70},
		{ID: 10, Overall: 80, Potential: 70},
		{ID: 20, Overall: 90, Potential: 70},
	}
	if got := IDs(ByOverall(pop)); !reflect.DeepEqual(got, []int{20, 10, 30}) {
		t.Errorf("tie-break Overall salah: %v", got)
	}
	if got := IDs(ByPotential(pop)); !reflect.DeepEqual(got, []int{10, 20, 30}) {
		t.Errorf("tie-break Potential salah: %v", got)
	}
}

func TestDescendingAndNoMutation(t *testing.T) {
	pop := append([]data.Player(nil), example...)
	o := ByOverall(pop)
	for i := 1; i < len(o); i++ {
		if o[i-1].Overall < o[i].Overall {
			t.Fatal("ranking Overall tidak descending")
		}
	}
	pt := ByPotential(pop)
	for i := 1; i < len(pt); i++ {
		if pt[i-1].Potential < pt[i].Potential {
			t.Fatal("ranking Potential tidak descending")
		}
	}
	if !reflect.DeepEqual(pop, example) {
		t.Fatal("sorting tidak boleh mengubah populasi asli")
	}
}

func TestCheckInvariants(t *testing.T) {
	if err := CheckInvariants([]int{1, 2, 3}, []int{3, 1, 2}); err != nil {
		t.Errorf("permutasi valid ditolak: %v", err)
	}
	bad := [][2][]int{
		{{1, 2}, {1, 2, 3}},
		{{1, 1, 2}, {1, 2, 2}},
		{{1, 2, 3}, {1, 2, 4}},
	}
	for _, b := range bad {
		if CheckInvariants(b[0], b[1]) == nil {
			t.Errorf("invariant harus gagal untuk %v", b)
		}
	}
}
