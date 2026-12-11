package data

import (
	"os"
	"strings"
	"testing"
)

const header = "ID,Name,Age,Overall,Potential,Club,Position\n"

func TestLoadValid(t *testing.T) {
	csv := header +
		`2,Player B,25,80,85,Club X,"<span class=""pos pos28"">SUB"` + "\n" +
		`1,Player A,30,90,90,nan,nan` + "\n"
	ds, err := Load(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(ds.Players) != 2 || ds.RowsRead != 2 || len(ds.Rejected) != 0 {
		t.Fatalf("hasil tidak sesuai: players=%d rows=%d rejected=%v", len(ds.Players), ds.RowsRead, ds.Rejected)
	}
	if ds.Players[0].ID != 1 {
		t.Errorf("pemain harus diurutkan berdasarkan ID, dapat %d", ds.Players[0].ID)
	}
	if ds.Players[1].Position != "SUB" {
		t.Errorf("posisi tidak dinormalisasi: %q", ds.Players[1].Position)
	}
	if ds.Players[0].Club != "" || ds.Players[0].Position != "" {
		t.Errorf("nilai 'nan' harus menjadi kosong: %+v", ds.Players[0])
	}
	if s := ds.Summary(); !s.Valid || s.UniqueIDs != 2 || s.OverallMax != 90 {
		t.Errorf("summary salah: %+v", s)
	}
}

func TestLoadBOM(t *testing.T) {
	csv := "\ufeffID,Name,Overall,Potential\n1,A,70,75\n"
	ds, err := Load(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if !ds.HasBOM || len(ds.Players) != 1 {
		t.Fatalf("BOM tidak ditangani: bom=%v players=%d", ds.HasBOM, len(ds.Players))
	}
}

func TestLoadMissingColumn(t *testing.T) {
	_, err := Load(strings.NewReader("ID,Name,Overall\n1,A,70\n"))
	if err == nil || !strings.Contains(err.Error(), "Potential") {
		t.Fatalf("harus gagal karena kolom Potential hilang, err=%v", err)
	}
}

func TestLoadEmptyFile(t *testing.T) {
	if _, err := Load(strings.NewReader("")); err == nil {
		t.Fatal("file kosong harus error")
	}
}

func TestLoadDuplicateID(t *testing.T) {
	csv := "ID,Name,Overall,Potential\n1,A,70,75\n1,B,71,76\n2,C,60,60\n"
	ds, err := Load(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(ds.Players) != 1 || ds.Players[0].ID != 2 {
		t.Fatalf("ID duplikat tidak boleh dipilih diam-diam: %+v", ds.Players)
	}
	if len(ds.Rejected) != 2 || len(ds.DuplicateIDs) != 1 || ds.DuplicateIDs[0] != 1 {
		t.Fatalf("duplikasi tidak dilaporkan: rejected=%v dup=%v", ds.Rejected, ds.DuplicateIDs)
	}
	if ds.Summary().Valid {
		t.Error("dataset dengan baris ditolak tidak boleh berstatus valid penuh")
	}
}

func TestLoadInvalidRows(t *testing.T) {
	csv := "ID,Name,Overall,Potential\n" +
		",A,70,75\n" + // ID kosong
		"x,B,70,75\n" + // ID bukan angka
		"3,,70,75\n" + // Name kosong
		"4,D,abc,75\n" + // Overall bukan angka
		"5,E,70,150\n" + // Potential di luar rentang
		"6,F,70\n" + // jumlah kolom salah
		"7,G,70,75\n"
	ds, err := Load(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(ds.Players) != 1 || len(ds.Rejected) != 6 || ds.RowsRead != 7 {
		t.Fatalf("players=%d rejected=%d rows=%d: %v", len(ds.Players), len(ds.Rejected), ds.RowsRead, ds.Rejected)
	}
	for _, r := range ds.Rejected {
		if r.Line < 2 || r.Reason == "" {
			t.Errorf("baris ditolak harus punya nomor baris dan alasan: %+v", r)
		}
	}
	if ds.Rejected[0].Line != 2 {
		t.Errorf("nomor baris pertama seharusnya 2, dapat %d", ds.Rejected[0].Line)
	}
}

func TestNormalizePosition(t *testing.T) {
	cases := map[string]string{
		`<span class="pos pos28">SUB`: "SUB",
		"ST":                          "ST",
		" nan ":                       "",
		"lcb":                         "LCB",
	}
	for in, want := range cases {
		if got := NormalizePosition(in); got != want {
			t.Errorf("NormalizePosition(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestLoadRealDataset memvalidasi file FIFA 23 yang ada di repository (dilewati bila tidak ada).
func TestLoadRealDataset(t *testing.T) {
	path := "../../dataset/raw/FIFA23_official_data.csv"
	if _, err := os.Stat(path); err != nil {
		t.Skip("dataset tidak ditemukan:", path)
	}
	ds, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := ds.Summary()
	t.Logf("rows=%d valid=%d unique=%d rejected=%d warnings=%d overall=%d–%d potential=%d–%d",
		s.RowsRead, s.PlayerCount, s.UniqueIDs, s.RejectedCount, s.WarningCount,
		s.OverallMin, s.OverallMax, s.PotentialMin, s.PotentialMax)
	if s.PlayerCount == 0 || s.UniqueIDs != s.PlayerCount {
		t.Fatalf("dataset tidak konsisten: %+v", s)
	}
}
