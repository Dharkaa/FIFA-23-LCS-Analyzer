package data

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Rentang rating yang dianggap masuk akal untuk Overall dan Potential.
const (
	MinRating = 1
	MaxRating = 99
)

// RequiredColumns adalah kolom inti yang wajib ada pada header CSV.
var RequiredColumns = []string{"ID", "Name", "Overall", "Potential"}

// LoadFile membuka file CSV pada path lalu memuat dan memvalidasinya.
func LoadFile(path string) (*Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("file dataset tidak dapat dibuka (%s): %w", path, err)
	}
	defer f.Close()

	ds, err := Load(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	ds.Path = path
	ds.File = filepath.Base(path)
	return ds, nil
}

type candidate struct {
	line   int
	player Player
}

// Load membaca CSV dari r dan memvalidasi setiap baris.
// Baris tidak valid tidak dihapus diam-diam: semuanya dicatat di Dataset.Rejected
// lengkap dengan nomor baris dan alasan.
func Load(r io.Reader) (*Dataset, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // jumlah kolom diperiksa manual agar baris rusak bisa dilaporkan

	header, err := cr.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("file CSV kosong, header tidak ditemukan")
		}
		return nil, fmt.Errorf("header CSV tidak dapat dibaca: %w", err)
	}

	ds := &Dataset{}
	if len(header) > 0 && strings.HasPrefix(header[0], "\ufeff") {
		ds.HasBOM = true
		header[0] = strings.TrimPrefix(header[0], "\ufeff")
	}
	idx := make(map[string]int, len(header))
	for i, h := range header {
		h = strings.TrimSpace(h)
		header[i] = h
		if _, dup := idx[h]; !dup {
			idx[h] = i
		}
	}
	ds.Columns = append([]string(nil), header...)

	var missing []string
	for _, col := range RequiredColumns {
		if _, ok := idx[col]; !ok {
			missing = append(missing, col)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("kolom wajib tidak ditemukan pada header: %s", strings.Join(missing, ", "))
	}
	clubIdx, hasClub := idx["Club"]
	posIdx, hasPos := idx["Position"]
	ageIdx, hasAge := idx["Age"]
	ds.HasClub, ds.HasPosition, ds.HasAge = hasClub, hasPos, hasAge

	var cands []candidate
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var pe *csv.ParseError
			line := 0
			if errors.As(err, &pe) {
				line = pe.StartLine
			}
			ds.RowsRead++
			ds.Rejected = append(ds.Rejected, RowIssue{Line: line, Reason: "baris CSV rusak: " + err.Error()})
			continue
		}
		ds.RowsRead++
		line, _ := cr.FieldPos(0)

		if len(rec) != len(header) {
			ds.Rejected = append(ds.Rejected, RowIssue{Line: line, Reason: fmt.Sprintf("jumlah kolom %d, seharusnya %d", len(rec), len(header))})
			continue
		}

		rawID := strings.TrimSpace(rec[idx["ID"]])
		p, reason := parseCore(rec, idx)
		if reason != "" {
			ds.Rejected = append(ds.Rejected, RowIssue{Line: line, ID: rawID, Reason: reason})
			continue
		}
		if hasClub {
			p.Club = normalizeText(rec[clubIdx])
		}
		if hasPos {
			p.Position = NormalizePosition(rec[posIdx])
		}
		if hasAge {
			raw := strings.TrimSpace(rec[ageIdx])
			age, err := strconv.Atoi(raw)
			if err != nil || age < 10 || age > 60 {
				ds.Warnings = append(ds.Warnings, RowIssue{Line: line, ID: rawID, Reason: fmt.Sprintf("Age %q tidak valid; usia dikosongkan (pemain tetap dipakai)", raw)})
			} else {
				p.Age = age
			}
		}
		cands = append(cands, candidate{line: line, player: p})
	}

	// Deteksi ID duplikat. Semua baris dengan ID duplikat ditolak dan dilaporkan;
	// tidak ada satu baris pun yang dipilih diam-diam.
	lines := make(map[int][]int)
	for _, c := range cands {
		lines[c.player.ID] = append(lines[c.player.ID], c.line)
	}
	for _, c := range cands {
		if ls := lines[c.player.ID]; len(ls) > 1 {
			ds.Rejected = append(ds.Rejected, RowIssue{
				Line:   c.line,
				ID:     strconv.Itoa(c.player.ID),
				Reason: fmt.Sprintf("ID duplikat (muncul di baris %s)", joinInts(ls)),
			})
			continue
		}
		ds.Players = append(ds.Players, c.player)
	}
	for id, ls := range lines {
		if len(ls) > 1 {
			ds.DuplicateIDs = append(ds.DuplicateIDs, id)
		}
	}
	sort.Ints(ds.DuplicateIDs)
	sort.Slice(ds.Rejected, func(i, j int) bool { return ds.Rejected[i].Line < ds.Rejected[j].Line })
	sort.Slice(ds.Players, func(i, j int) bool { return ds.Players[i].ID < ds.Players[j].ID })
	return ds, nil
}

func parseCore(rec []string, idx map[string]int) (Player, string) {
	var p Player
	rawID := strings.TrimSpace(rec[idx["ID"]])
	if rawID == "" {
		return p, "ID kosong"
	}
	id, err := strconv.Atoi(rawID)
	if err != nil || id <= 0 {
		return p, fmt.Sprintf("ID %q bukan bilangan bulat positif", rawID)
	}
	p.ID = id

	p.Name = normalizeText(rec[idx["Name"]])
	if p.Name == "" {
		return p, "Name kosong"
	}

	var reason string
	if p.Overall, reason = parseRating(rec[idx["Overall"]], "Overall"); reason != "" {
		return p, reason
	}
	if p.Potential, reason = parseRating(rec[idx["Potential"]], "Potential"); reason != "" {
		return p, reason
	}
	return p, ""
}

func parseRating(raw, col string) (int, string) {
	raw = strings.TrimSpace(raw)
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Sprintf("%s %q bukan bilangan bulat", col, raw)
	}
	if v < MinRating || v > MaxRating {
		return 0, fmt.Sprintf("%s %d di luar rentang %d–%d", col, v, MinRating, MaxRating)
	}
	return v, ""
}

// normalizeText merapikan spasi dan mengubah penanda kosong ("nan") menjadi string kosong.
func normalizeText(s string) string {
	s = strings.TrimSpace(s)
	if strings.EqualFold(s, "nan") || strings.EqualFold(s, "null") {
		return ""
	}
	return s
}

// NormalizePosition membersihkan nilai kolom Position.
// Pada file FIFA23_official_data.csv nilainya berbentuk `<span class="pos pos28">SUB`,
// sehingga hanya teks setelah tanda '>' terakhir yang dipakai.
func NormalizePosition(s string) string {
	if i := strings.LastIndex(s, ">"); i >= 0 {
		s = s[i+1:]
	}
	return strings.ToUpper(normalizeText(s))
}

func joinInts(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ", ")
}
