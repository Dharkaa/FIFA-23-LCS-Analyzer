// Package handler menerima HTTP request, memvalidasi input, memanggil paket
// data/population/ranking/lcs/benchmark, lalu mengirim response HTML atau JSON.
package handler

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"time"

	"fifa23-lcs-analyzer/internal/benchmark"
	"fifa23-lcs-analyzer/internal/data"
	"fifa23-lcs-analyzer/internal/lcs"
	"fifa23-lcs-analyzer/internal/population"
	"fifa23-lcs-analyzer/internal/ranking"
)

// Limits adalah batas aman aplikasi. Server lokal mengaturnya lewat flag di
// cmd/server (default populasi 5000, benchmark 3000); build GitHub Pages memakai
// nilai lebih kecil di cmd/staticgen (3000 dan 2000) karena berjalan di browser
// (WebAssembly, satu thread, memori terbatas). Frontend membaca nilai ini saat
// runtime, sehingga batas di UI selalu sama dengan batas yang diperiksa backend.
type Limits struct {
	MaxPopulation  int `json:"max_population"`
	MaxBenchmarkN  int `json:"max_benchmark_n"`
	MaxBenchSizes  int `json:"max_benchmark_sizes"`
	MaxRepetitions int `json:"max_repetitions"`
	MaxDP          int `json:"max_dp"`
	// BaselineTrials adalah jumlah permutasi acak yang DIMINTA untuk pembanding.
	// Untuk N besar jumlahnya dikurangi otomatis (lihat lcs.BaselineTrials). 0 = default.
	BaselineTrials int `json:"baseline_trials"`
}

// Konfigurasi pembanding acak.
const (
	DefaultBaselineTrials = 30            // jumlah trial default
	minBaselineTrials     = 5             // trial minimum walau N besar
	baselineCellBudget    = 1_000_000_000 // anggaran total sel DP seluruh trial (±1 detik native)
)

// tieBreakUtama adalah deskripsi aturan tie-breaker hasil utama.
const tieBreakUtama = "Overall/Potential descending, lalu Player ID ascending jika nilai sama"

// Server menyimpan dataset yang sudah dimuat, template, dan konfigurasi.
type Server struct {
	ds        *data.Dataset
	loadErr   error
	limits    Limits
	pages     map[string]*template.Template
	staticDir string
	// busy membatasi satu komputasi berat (LCS/benchmark) pada satu waktu
	// agar dua tabel DP besar tidak dialokasikan bersamaan.
	busy chan struct{}
}

// New membuat Server. ds boleh nil bila loading gagal; loadErr akan ditampilkan ke pengguna.
func New(ds *data.Dataset, loadErr error, limits Limits, webDir string) (*Server, error) {
	s := &Server{
		ds: ds, loadErr: loadErr, limits: limits,
		pages:     map[string]*template.Template{},
		staticDir: filepath.Join(webDir, "static"),
		busy:      make(chan struct{}, 1),
	}
	if webDir == "" {
		// Mode API saja (mis. build WebAssembly untuk GitHub Pages): tanpa template HTML.
		return s, nil
	}
	tplDir := filepath.Join(webDir, "templates")
	funcs := template.FuncMap{"fmtInt": fmtInt, "dict": dict}
	for _, page := range []string{"index", "dataset", "ranking", "analysis", "dp", "performance"} {
		t, err := template.New("layout.html").Funcs(funcs).ParseFiles(
			filepath.Join(tplDir, "layout.html"),
			filepath.Join(tplDir, "partials.html"),
			filepath.Join(tplDir, page+".html"),
		)
		if err != nil {
			return nil, fmt.Errorf("gagal memuat template %s: %w", page, err)
		}
		s.pages[page] = t
	}
	return s, nil
}

// Routes mendaftarkan semua route (pola routing Go 1.22+).
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(s.staticDir))))

	mux.HandleFunc("GET /{$}", s.page("index", "Dashboard"))
	mux.HandleFunc("GET /dataset", s.page("dataset", "Dataset Overview"))
	mux.HandleFunc("GET /ranking", s.page("ranking", "Ranking Comparison"))
	mux.HandleFunc("GET /analysis", s.page("analysis", "LCS Analysis"))
	mux.HandleFunc("GET /dp", s.page("dp", "DP Visualization"))
	mux.HandleFunc("GET /performance", s.page("performance", "Performance Analysis"))

	mux.HandleFunc("GET /api/dataset/summary", s.handleSummary)
	mux.HandleFunc("GET /api/dataset/filters", s.handleFilters)
	mux.HandleFunc("GET /api/config", s.handleConfig)
	mux.HandleFunc("POST /api/ranking/compare", s.withDataset(s.handleCompare))
	mux.HandleFunc("POST /api/lcs/dp-table", s.withDataset(s.handleDP))
	mux.HandleFunc("POST /api/benchmark", s.handleBenchmark)
	return logRequests(mux)
}

// ---------- Halaman HTML ----------

type pageData struct {
	Title     string
	Active    string
	Summary   *data.Summary
	LoadError string
	Limits    Limits
}

func (s *Server) page(name, title string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pd := pageData{Title: title, Active: name, Limits: s.limits}
		if s.ds != nil {
			sum := s.ds.Summary()
			pd.Summary = &sum
		}
		if s.loadErr != nil {
			pd.LoadError = s.loadErr.Error()
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := s.pages[name].ExecuteTemplate(w, "layout.html", pd); err != nil {
			log.Printf("render %s: %v", name, err)
		}
	}
}

// ---------- API dataset ----------

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	if s.ds == nil {
		writeError(w, http.StatusServiceUnavailable, "dataset belum dimuat: "+s.loadErr.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.ds.Summary())
}

type option struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

func (s *Server) handleFilters(w http.ResponseWriter, r *http.Request) {
	if s.ds == nil {
		writeError(w, http.StatusServiceUnavailable, "dataset belum dimuat: "+s.loadErr.Error())
		return
	}
	resp := map[string]any{"positions": []option{}, "clubs": []option{}}
	count := func(get func(data.Player) string) []option {
		m := map[string]int{}
		for _, p := range s.ds.Players {
			if v := get(p); v != "" {
				m[v]++
			}
		}
		out := make([]option, 0, len(m))
		for v, c := range m {
			out = append(out, option{v, c})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Value < out[j].Value })
		return out
	}
	// Hanya filter yang benar-benar didukung header file yang dikirim.
	if s.ds.HasPosition {
		resp["positions"] = count(func(p data.Player) string { return p.Position })
	}
	if s.ds.HasClub {
		resp["clubs"] = count(func(p data.Player) string { return p.Club })
	}
	if s.ds.HasAge {
		lo, hi := 0, 0
		for _, p := range s.ds.Players {
			if p.Age == 0 {
				continue
			}
			if lo == 0 || p.Age < lo {
				lo = p.Age
			}
			if p.Age > hi {
				hi = p.Age
			}
		}
		resp["age"] = map[string]int{"min": lo, "max": hi}
	}
	resp["player_count"] = len(s.ds.Players)
	resp["limits"] = s.limits
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"limits": s.limits, "patterns": benchmark.Patterns})
}

// ---------- API ranking & LCS ----------

func (s *Server) withDataset(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.ds == nil {
			writeError(w, http.StatusServiceUnavailable, "dataset belum dimuat: "+s.loadErr.Error())
			return
		}
		h(w, r)
	}
}

// acquire menunggu giliran komputasi berat paling lama 30 detik.
func (s *Server) acquire(w http.ResponseWriter) bool {
	select {
	case s.busy <- struct{}{}:
		return true
	case <-time.After(30 * time.Second):
		writeError(w, http.StatusTooManyRequests, "server sedang memproses analisis lain, coba lagi sebentar")
		return false
	}
}

func (s *Server) release() { <-s.busy }

func (s *Server) handleCompare(w http.ResponseWriter, r *http.Request) {
	var req CompareRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	// Populasi dibentuk di backend dari dataset tervalidasi; daftar ID dari browser tidak diterima.
	pop, err := population.Build(s.ds.Players, req.Population, s.limits.MaxPopulation)
	if err != nil {
		writeErr(w, err)
		return
	}
	pair, err := ranking.Build(pop.Players)
	if err != nil {
		writeErr(w, fmt.Errorf("invariant populasi dilanggar: %w", err))
		return
	}
	if !s.acquire(w) {
		return
	}
	defer s.release()

	x, y := pair.X, pair.Y
	it := runAlgo("Iteratif (Bottom-Up DP)", x, y, lcs.Iterative)
	freeLarge(len(x)) // tabel iteratif dilepas sebelum rekursif dijalankan
	rec := runAlgo("Rekursif (Top-Down + Memoization)", x, y, lcs.Recursive)
	freeLarge(len(x))

	resp := CompareResponse{
		Population:       pop,
		PopulationSize:   pop.Size,
		TieBreak:         tieBreakUtama,
		RankingOverall:   x,
		RankingPotential: y,
		Iterative:        it,
		Recursive:        rec,
		LCSLength:        it.Length,
		ResultsMatch:     it.Length == rec.Length,
	}
	if pop.Size > 0 {
		resp.SimilarityPercent = 100 * float64(it.Length) / float64(pop.Size)
	}
	resp.SimilarityNote = fmt.Sprintf(
		"%d dari %d pemain dapat disusun dalam urutan relatif yang sama pada kedua ranking. "+
			"Nilai ini adalah proporsi panjang LCS terhadap ukuran populasi — bukan korelasi statistik, "+
			"bukan persentase pemain dengan peringkat identik, dan bukan ukuran kualitas pemain.",
		it.Length, pop.Size)

	// Tabel pemain (urut ranking Overall) dengan peringkat di kedua ranking.
	rankPot := make(map[int]int, len(y))
	for i, id := range y {
		rankPot[id] = i + 1
	}
	inLCS := make(map[int]bool, it.Length)
	for _, id := range it.LCSIDs {
		inLCS[id] = true
	}
	resp.Players = make([]PlayerRow, len(pair.Overall))
	for i, p := range pair.Overall {
		resp.Players[i] = PlayerRow{Player: p, RankOverall: i + 1, RankPotential: rankPot[p.ID], InLCS: inLCS[p.ID]}
		if i+1 == rankPot[p.ID] {
			resp.SameRankCount++
		}
	}

	v := Validation{
		SamePopulation:     true, // ranking.Build sudah memeriksa invariant
		SameLength:         resp.ResultsMatch,
		IterativeValid:     it.Valid,
		RecursiveValid:     rec.Valid,
		SequencesIdentical: reflect.DeepEqual(it.LCSIDs, rec.LCSIDs),
	}
	v.Messages = append(v.Messages, fmt.Sprintf("Kedua ranking berisi %d Player ID yang sama tanpa duplikat.", len(x)))
	if v.SameLength {
		v.Messages = append(v.Messages, fmt.Sprintf("Panjang LCS iteratif dan rekursif sama (%d).", it.Length))
	} else {
		v.Messages = append(v.Messages, fmt.Sprintf("PERINGATAN: panjang LCS berbeda (iteratif %d, rekursif %d).", it.Length, rec.Length))
	}
	for _, a := range []AlgoResult{it, rec} {
		if a.Valid {
			v.Messages = append(v.Messages, a.Name+": hasil adalah subsequence dari kedua ranking.")
		} else {
			v.Messages = append(v.Messages, a.Name+": "+a.Error)
		}
	}
	if v.SequencesIdentical {
		v.Messages = append(v.Messages, "Sequence LCS kedua metode identik (aturan tie-breaking rekonstruksi sama: pilih sel atas).")
	} else {
		v.Messages = append(v.Messages, "Sequence LCS berbeda tetapi sama-sama valid dengan panjang maksimum yang sama.")
	}
	resp.Validation = v

	// Pembanding: LCS sequence X terhadap permutasi acak dari X (ukuran populasi sama).
	diminta := s.limits.BaselineTrials
	if diminta <= 0 {
		diminta = DefaultBaselineTrials
	}
	trials := lcs.BaselineTrials(len(x), diminta, minBaselineTrials, baselineCellBudget)
	base := lcs.RandomBaseline(x, trials, pop.Seed)
	base.RequestedTrials = diminta
	resp.Baseline = BaselineView{Baseline: base}
	if base.MeanLength > 0 {
		resp.Baseline.Ratio = float64(it.Length) / base.MeanLength
	}

	// Uji sensitivitas tie-breaker: eksperimen TERPISAH, tidak mengubah hasil utama.
	resp.TieSensitivity = tieSensitivity(pop.Players, it.Length)
	writeJSON(w, http.StatusOK, resp)
}

// tieSensitivity menghitung ulang panjang LCS dengan tie-breaker alternatif
// (Player ID descending) pada populasi yang sama. Hanya panjang yang dihitung
// (lcs.Length, memori O(N)), sehingga tidak ada tabel DP kedua yang dialokasikan.
func tieSensitivity(pop []data.Player, panjangUtama int) *TieSensitivity {
	alt, err := ranking.BuildWith(pop, ranking.TieBreakAlternatif)
	if err != nil {
		return nil
	}
	panjangAlt := lcs.Length(alt.X, alt.Y)
	ts := &TieSensitivity{
		MainRule:      tieBreakUtama,
		AltRule:       "Overall/Potential descending, lalu Player ID descending jika nilai sama",
		MainLength:    panjangUtama,
		AltLength:     panjangAlt,
		Delta:         panjangAlt - panjangUtama,
		TiedOverall:   ranking.TiedPlayers(pop, true),
		TiedPotential: ranking.TiedPlayers(pop, false),
	}
	if n := len(pop); n > 0 {
		ts.MainSimilarity = 100 * float64(panjangUtama) / float64(n)
		ts.AltSimilarity = 100 * float64(panjangAlt) / float64(n)
	}
	return ts
}

func runAlgo(name string, x, y []int, fn func(x, y []int) lcs.Result) AlgoResult {
	// Timer resolusi tinggi (QPC di Windows) agar populasi kecil tidak tercatat 0 ns.
	start := benchmark.NowNs()
	res := fn(x, y)
	elapsed := benchmark.NowNs() - start
	out := AlgoResult{Name: name, LCSIDs: res.Sequence, Length: res.Length, RuntimeNs: elapsed, Valid: true}
	if out.LCSIDs == nil {
		out.LCSIDs = []int{}
	}
	if err := lcs.Validate(res, x, y); err != nil {
		out.Valid, out.Error = false, err.Error()
	}
	return out
}

// freeLarge memicu GC setelah komputasi besar agar tabel DP segera dilepas.
func freeLarge(n int) {
	if n >= 2000 {
		runtime.GC()
	}
}

func (s *Server) handleDP(w http.ResponseWriter, r *http.Request) {
	var req CompareRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	pop, err := population.Build(s.ds.Players, req.Population, s.limits.MaxDP)
	if err != nil {
		writeErr(w, err)
		return
	}
	pair, err := ranking.Build(pop.Players)
	if err != nil {
		writeErr(w, err)
		return
	}
	x, y := pair.X, pair.Y
	table := lcs.IterativeTable(x, y)
	memo := lcs.RecursiveMemo(x, y)
	seq, path := lcs.ReconstructPath(table.At, x, y)

	resp := DPResponse{
		Population:    pop,
		Table:         table2D(table),
		Memo:          table2D(memo),
		Path:          path,
		LCSIDs:        seq,
		LCSLength:     int(table.At(len(x), len(y))),
		TotalCells:    len(x) * len(y),
		ComputedCells: lcs.ComputedCells(memo),
	}
	if resp.LCSIDs == nil {
		resp.LCSIDs = []int{}
	}
	for _, p := range pair.Overall {
		resp.X = append(resp.X, DPPlayer{p.ID, p.Name, p.Overall})
	}
	for _, p := range pair.Potential {
		resp.Y = append(resp.Y, DPPlayer{p.ID, p.Name, p.Potential})
	}
	writeJSON(w, http.StatusOK, resp)
}

// ---------- API benchmark ----------

func (s *Server) handleBenchmark(w http.ResponseWriter, r *http.Request) {
	var req BenchmarkRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.Pattern == "" {
		req.Pattern = benchmark.PatternDataset
	}
	label, ok := benchmark.Patterns[req.Pattern]
	if !ok {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("pola %q tidak dikenal", req.Pattern))
		return
	}
	if req.Pattern == benchmark.PatternDataset && s.ds == nil {
		writeError(w, http.StatusServiceUnavailable, "dataset belum dimuat")
		return
	}
	if req.Repetitions < 1 || req.Repetitions > s.limits.MaxRepetitions {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("repetitions harus 1–%d", s.limits.MaxRepetitions))
		return
	}
	if len(req.Sizes) == 0 || len(req.Sizes) > s.limits.MaxBenchSizes {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("jumlah ukuran input harus 1–%d", s.limits.MaxBenchSizes))
		return
	}
	sizes := append([]int(nil), req.Sizes...)
	sort.Ints(sizes)
	for i, n := range sizes {
		if n <= 0 {
			writeError(w, http.StatusBadRequest, "ukuran input harus lebih dari 0")
			return
		}
		if n > s.limits.MaxBenchmarkN {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("ukuran %d melebihi batas benchmark %d (jalankan ukuran besar lewat go test -bench)", n, s.limits.MaxBenchmarkN))
			return
		}
		if req.Pattern == benchmark.PatternDataset && n > len(s.ds.Players) {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("ukuran %d melebihi jumlah pemain valid (%d)", n, len(s.ds.Players)))
			return
		}
		if i > 0 && sizes[i-1] == n {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("ukuran %d ditulis lebih dari sekali", n))
			return
		}
	}

	if !s.acquire(w) {
		return
	}
	defer s.release()

	start := time.Now()
	resp := BenchmarkResponse{Pattern: req.Pattern, PatternLabel: label, Seed: req.Seed, Repetitions: req.Repetitions, Environment: benchmark.Env()}
	for _, n := range sizes {
		// Input disiapkan SEBELUM timer algoritma dimulai.
		var x, y []int
		if req.Pattern == benchmark.PatternDataset {
			pop, err := population.Build(s.ds.Players, population.Config{Mode: population.ModeSample, SampleSize: n, Seed: req.Seed}, 0)
			if err != nil {
				writeErr(w, err)
				return
			}
			pair, err := ranking.Build(pop.Players)
			if err != nil {
				writeErr(w, err)
				return
			}
			x, y = pair.X, pair.Y
		} else {
			var err error
			if x, y, err = benchmark.GeneratePair(req.Pattern, n, req.Seed); err != nil {
				writeErr(w, err)
				return
			}
		}
		m, err := benchmark.Measure(x, y, req.Repetitions)
		if err != nil {
			writeErr(w, err)
			return
		}
		resp.Measurements = append(resp.Measurements, m)
	}
	resp.TotalMs = time.Since(start).Milliseconds()
	writeJSON(w, http.StatusOK, resp)
}

// ---------- Utilitas ----------

func logRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		h.ServeHTTP(w, r)
		if r.URL.Path[:min(len(r.URL.Path), 8)] != "/static/" {
			log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
		}
	})
}

// dict membuat map dari pasangan key/value untuk dikirim ke partial template.
func dict(kv ...any) (map[string]any, error) {
	if len(kv)%2 != 0 {
		return nil, fmt.Errorf("dict membutuhkan pasangan key/value")
	}
	m := make(map[string]any, len(kv)/2)
	for i := 0; i < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			return nil, fmt.Errorf("key dict harus string")
		}
		m[k] = kv[i+1]
	}
	return m, nil
}

// fmtInt memformat bilangan dengan pemisah ribuan titik (format Indonesia).
func fmtInt(n int) string {
	s := fmt.Sprint(n)
	neg := n < 0
	if neg {
		s = s[1:]
	}
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, c)
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}
