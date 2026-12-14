// Command server menjalankan website FIFA 23 LCS Analyzer.
//
//	go run ./cmd/server
//	go run ./cmd/server -addr :9090 -max-population 17660
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"fifa23-lcs-analyzer/internal/data"
	"fifa23-lcs-analyzer/internal/handler"
)

func main() {
	addr := flag.String("addr", ":8080", "alamat HTTP server")
	dataPath := flag.String("data", "dataset/raw/FIFA23_official_data.csv", "path file CSV FIFA 23")
	webDir := flag.String("web", ".", "folder yang berisi templates/ dan static/")
	maxPop := flag.Int("max-population", 5000, "batas ukuran populasi untuk perbandingan ranking (seluruh 17660 pemain butuh ±1,3 GB RAM)")
	maxBench := flag.Int("max-benchmark", 3000, "batas ukuran input per titik benchmark via website")
	maxDP := flag.Int("max-dp", 15, "batas ukuran populasi untuk visualisasi tabel DP")
	baseTrials := flag.Int("baseline-trials", handler.DefaultBaselineTrials,
		"jumlah permutasi acak pembanding LCS (dikurangi otomatis untuk N besar, minimal 5)")
	flag.Parse()

	// Platform hosting (Render, Railway, Fly.io, dll.) memberi port lewat env PORT.
	if port := os.Getenv("PORT"); port != "" && *addr == ":8080" {
		*addr = ":" + port
	}

	limits := handler.Limits{
		MaxPopulation:  *maxPop,
		MaxBenchmarkN:  *maxBench,
		MaxBenchSizes:  12,
		MaxRepetitions: 20,
		MaxDP:          *maxDP,
		BaselineTrials: *baseTrials,
	}

	start := time.Now()
	ds, loadErr := data.LoadFile(*dataPath)
	if loadErr != nil {
		// Server tetap berjalan agar pesan error dapat dilihat di website.
		log.Printf("PERINGATAN: dataset gagal dimuat: %v", loadErr)
	} else {
		s := ds.Summary()
		log.Printf("dataset %s dimuat dalam %v: %d baris, %d pemain valid, %d ditolak, %d peringatan",
			s.File, time.Since(start).Round(time.Millisecond), s.RowsRead, s.PlayerCount, s.RejectedCount, s.WarningCount)
	}

	srv, err := handler.New(ds, loadErr, limits, *webDir)
	if err != nil {
		log.Fatal(err)
	}
	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      10 * time.Minute, // benchmark dapat berjalan lama
	}
	log.Printf("FIFA 23 LCS Analyzer berjalan di http://localhost%s", *addr)
	log.Fatal(httpServer.ListenAndServe())
}
