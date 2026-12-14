package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"fifa23-lcs-analyzer/internal/benchmark"
	"fifa23-lcs-analyzer/internal/data"
	"fifa23-lcs-analyzer/internal/lcs"
	"fifa23-lcs-analyzer/internal/population"
)

// ---------- Request ----------

// CompareRequest adalah body POST /api/ranking/compare dan POST /api/lcs/dp-table.
type CompareRequest struct {
	Population population.Config `json:"population"`
}

// BenchmarkRequest adalah body POST /api/benchmark.
type BenchmarkRequest struct {
	Sizes       []int  `json:"sizes"`
	Repetitions int    `json:"repetitions"`
	Seed        int64  `json:"seed"`
	Pattern     string `json:"pattern"`
}

// ---------- Response ----------

// PlayerRow adalah satu pemain pada tabel ranking.
type PlayerRow struct {
	data.Player
	RankOverall   int  `json:"rank_overall"`
	RankPotential int  `json:"rank_potential"`
	InLCS         bool `json:"in_lcs"`
}

// AlgoResult adalah hasil satu implementasi LCS.
type AlgoResult struct {
	Name      string `json:"name"`
	LCSIDs    []int  `json:"lcs_ids"`
	Length    int    `json:"length"`
	RuntimeNs int64  `json:"runtime_ns"`
	Valid     bool   `json:"valid"`
	Error     string `json:"error,omitempty"`
}

// Validation merangkum pemeriksaan invariant dan hasil.
type Validation struct {
	SamePopulation     bool     `json:"same_population"`
	SameLength         bool     `json:"same_length"`
	IterativeValid     bool     `json:"iterative_valid"`
	RecursiveValid     bool     `json:"recursive_valid"`
	SequencesIdentical bool     `json:"sequences_identical"`
	Messages           []string `json:"messages"`
}

// CompareResponse adalah response POST /api/ranking/compare.
type CompareResponse struct {
	Population        *population.Population `json:"population"`
	PopulationSize    int                    `json:"population_size"`
	TieBreak          string                 `json:"tie_break"`
	Players           []PlayerRow            `json:"players"` // urut ranking Overall
	RankingOverall    []int                  `json:"ranking_overall"`
	RankingPotential  []int                  `json:"ranking_potential"`
	Iterative         AlgoResult             `json:"iterative"`
	Recursive         AlgoResult             `json:"recursive"`
	LCSLength         int                    `json:"lcs_length"`
	SimilarityPercent float64                `json:"similarity_percent"`
	SimilarityNote    string                 `json:"similarity_note"`
	SameRankCount     int                    `json:"same_rank_count"`
	ResultsMatch      bool                   `json:"results_match"`
	Validation        Validation             `json:"validation"`
	Baseline          BaselineView           `json:"baseline"`
	TieSensitivity    *TieSensitivity        `json:"tie_sensitivity,omitempty"`
}

// TieSensitivity adalah hasil uji sensitivitas tie-breaker. Dilaporkan terpisah:
// hasil utama selalu memakai aturan Player ID ascending.
type TieSensitivity struct {
	MainRule       string  `json:"main_rule"`
	AltRule        string  `json:"alt_rule"`
	MainLength     int     `json:"main_length"`
	AltLength      int     `json:"alt_length"`
	Delta          int     `json:"delta"` // AltLength − MainLength
	MainSimilarity float64 `json:"main_similarity_percent"`
	AltSimilarity  float64 `json:"alt_similarity_percent"`
	TiedOverall    int     `json:"tied_overall"`   // pemain di kelompok Overall yang seri
	TiedPotential  int     `json:"tied_potential"` // pemain di kelompok Potential yang seri
}

// BaselineView membandingkan LCS Overall vs Potential dengan LCS terhadap urutan acak.
type BaselineView struct {
	lcs.Baseline
	Ratio float64 `json:"ratio"` // panjang LCS data ÷ rata-rata panjang LCS acak
}

// DPPlayer adalah header baris/kolom tabel DP.
type DPPlayer struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Rating int    `json:"rating"`
}

// DPResponse adalah response POST /api/lcs/dp-table.
type DPResponse struct {
	Population    *population.Population `json:"population"`
	X             []DPPlayer             `json:"x"` // ranking Overall (baris)
	Y             []DPPlayer             `json:"y"` // ranking Potential (kolom)
	Table         [][]int32              `json:"table"`
	Memo          [][]int32              `json:"memo"` // -1 = tidak pernah dihitung oleh rekursif
	Path          []lcs.Cell             `json:"path"`
	LCSIDs        []int                  `json:"lcs_ids"`
	LCSLength     int                    `json:"lcs_length"`
	TotalCells    int                    `json:"total_cells"`
	ComputedCells int                    `json:"recursive_computed_cells"`
}

// BenchmarkResponse adalah response POST /api/benchmark.
type BenchmarkResponse struct {
	Pattern      string                  `json:"pattern"`
	PatternLabel string                  `json:"pattern_label"`
	Seed         int64                   `json:"seed"`
	Repetitions  int                     `json:"repetitions"`
	Measurements []benchmark.Measurement `json:"measurements"`
	Environment  benchmark.Environment   `json:"environment"`
	TotalMs      int64                   `json:"total_ms"`
}

// ---------- Helper ----------

type errorBody struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("gagal menulis response JSON: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorBody{Error: msg})
}

// writeErr memetakan InputError ke 400 dan error lain ke 500.
func writeErr(w http.ResponseWriter, err error) {
	var ie *population.InputError
	if errors.As(err, &ie) {
		writeError(w, http.StatusBadRequest, ie.Msg)
		return
	}
	log.Printf("error internal: %v", err)
	writeError(w, http.StatusInternalServerError, err.Error())
}

const maxBodyBytes = 1 << 20

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return &population.InputError{Msg: "body request kosong"}
		}
		return &population.InputError{Msg: fmt.Sprintf("JSON request tidak valid: %v", err)}
	}
	return nil
}

func table2D(t lcs.Table) [][]int32 {
	out := make([][]int32, t.Rows)
	for i := range out {
		out[i] = append([]int32(nil), t.Data[i*t.Cols:(i+1)*t.Cols]...)
	}
	return out
}
