// Package data mengurus pembacaan, validasi, dan representasi data pemain FIFA 23.
package data

// Player adalah model minimal satu pemain FIFA 23.
// ID, Name, Overall, dan Potential wajib; Club, Position, dan Age opsional
// (hanya terisi bila kolomnya tersedia pada header CSV).
type Player struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Overall   int    `json:"overall"`
	Potential int    `json:"potential"`

	Club     string `json:"club,omitempty"`
	Position string `json:"position,omitempty"`
	Age      int    `json:"age,omitempty"`
}

// RowIssue mencatat satu baris CSV yang ditolak atau diberi peringatan.
type RowIssue struct {
	Line   int    `json:"line"`
	ID     string `json:"id,omitempty"`
	Reason string `json:"reason"`
}

// Dataset adalah hasil loading dan validasi file CSV.
type Dataset struct {
	File    string
	Path    string
	Columns []string
	HasBOM  bool

	// Kolom opsional yang benar-benar ada pada header.
	HasClub     bool
	HasPosition bool
	HasAge      bool

	// Players berisi pemain valid, diurutkan berdasarkan ID ascending.
	Players []Player

	RowsRead     int
	Rejected     []RowIssue
	Warnings     []RowIssue
	DuplicateIDs []int
}

// Summary adalah ringkasan dataset yang dikirim ke frontend.
type Summary struct {
	Dataset         string     `json:"dataset"`
	File            string     `json:"file"`
	Path            string     `json:"path"`
	SourceURL       string     `json:"source_url"`
	RowsRead        int        `json:"rows_read"`
	PlayerCount     int        `json:"player_count"`
	UniqueIDs       int        `json:"unique_ids"`
	RejectedCount   int        `json:"rejected_count"`
	WarningCount    int        `json:"warning_count"`
	Valid           bool       `json:"valid"`
	Status          string     `json:"status"`
	ColumnCount     int        `json:"column_count"`
	Columns         []string   `json:"columns"`
	RequiredColumns []string   `json:"required_columns"`
	OptionalColumns []string   `json:"optional_columns_available"`
	OverallMin      int        `json:"overall_min"`
	OverallMax      int        `json:"overall_max"`
	PotentialMin    int        `json:"potential_min"`
	PotentialMax    int        `json:"potential_max"`
	HasBOM          bool       `json:"has_bom"`
	DuplicateIDs    []int      `json:"duplicate_ids"`
	RejectedRows    []RowIssue `json:"rejected_rows"`
	Warnings        []RowIssue `json:"warnings"`
	IssuesTruncated bool       `json:"issues_truncated"`
}

// SourceURL adalah halaman Kaggle sumber dataset.
const SourceURL = "https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database/data?select=FIFA23_official_data.csv"

// maxIssuesInSummary membatasi jumlah baris bermasalah yang dikirim ke browser.
const maxIssuesInSummary = 100

// Summary menghitung ringkasan dataset dari hasil loader (bukan hardcode).
func (d *Dataset) Summary() Summary {
	s := Summary{
		Dataset:         "FIFA 23 Official Data",
		File:            d.File,
		Path:            d.Path,
		SourceURL:       SourceURL,
		RowsRead:        d.RowsRead,
		PlayerCount:     len(d.Players),
		RejectedCount:   len(d.Rejected),
		WarningCount:    len(d.Warnings),
		ColumnCount:     len(d.Columns),
		Columns:         d.Columns,
		RequiredColumns: RequiredColumns,
		OptionalColumns: d.availableOptional(),
		HasBOM:          d.HasBOM,
		DuplicateIDs:    d.DuplicateIDs,
	}
	if s.DuplicateIDs == nil {
		s.DuplicateIDs = []int{}
	}

	ids := make(map[int]struct{}, len(d.Players))
	for i, p := range d.Players {
		ids[p.ID] = struct{}{}
		if i == 0 || p.Overall < s.OverallMin {
			s.OverallMin = p.Overall
		}
		if i == 0 || p.Overall > s.OverallMax {
			s.OverallMax = p.Overall
		}
		if i == 0 || p.Potential < s.PotentialMin {
			s.PotentialMin = p.Potential
		}
		if i == 0 || p.Potential > s.PotentialMax {
			s.PotentialMax = p.Potential
		}
	}
	s.UniqueIDs = len(ids)

	s.RejectedRows = truncateIssues(d.Rejected, &s.IssuesTruncated)
	s.Warnings = truncateIssues(d.Warnings, &s.IssuesTruncated)

	switch {
	case len(d.Players) == 0:
		s.Valid, s.Status = false, "Tidak ada pemain valid"
	case len(d.Rejected) > 0:
		s.Valid, s.Status = false, "Sebagian baris ditolak — periksa daftar baris tidak valid"
	default:
		s.Valid, s.Status = true, "Valid"
	}
	return s
}

func (d *Dataset) availableOptional() []string {
	out := []string{}
	if d.HasClub {
		out = append(out, "Club")
	}
	if d.HasPosition {
		out = append(out, "Position")
	}
	if d.HasAge {
		out = append(out, "Age")
	}
	return out
}

func truncateIssues(in []RowIssue, truncated *bool) []RowIssue {
	if len(in) > maxIssuesInSummary {
		*truncated = true
		return in[:maxIssuesInSummary]
	}
	if in == nil {
		return []RowIssue{}
	}
	return in
}
