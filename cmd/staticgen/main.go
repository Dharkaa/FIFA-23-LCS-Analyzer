// Command staticgen membangun versi statis website (untuk GitHub Pages) ke folder docs/.
// Halaman HTML dirender sekali dari template; perhitungan LCS dijalankan di browser
// lewat WebAssembly (lihat cmd/wasm dan static/js/wasm-worker.js).
//
//	GOOS=js GOARCH=wasm go build -o docs/static/lcs.wasm ./cmd/wasm
//	go run ./cmd/staticgen
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"fifa23-lcs-analyzer/internal/data"
	"fifa23-lcs-analyzer/internal/handler"
)

var pages = []string{"", "dataset", "ranking", "analysis", "dp", "performance"}

func main() {
	out := flag.String("out", "docs", "folder output")
	dataPath := flag.String("data", "dataset/raw/FIFA23_official_data.csv", "path CSV FIFA 23")
	flag.Parse()

	// Batas lebih kecil dari versi server agar tetap ringan di browser/HP.
	// Batas GitHub Pages lebih kecil dari server lokal (5000/3000) karena komputasi
	// berjalan di browser lewat WebAssembly: satu thread dan memori tab terbatas.
	limits := handler.Limits{
		MaxPopulation:  3000,
		MaxBenchmarkN:  2000,
		MaxBenchSizes:  12,
		MaxRepetitions: 20,
		MaxDP:          15,
		BaselineTrials: handler.DefaultBaselineTrials,
	}

	ds, err := data.LoadFile(*dataPath)
	if err != nil {
		log.Fatal(err)
	}
	srv, err := handler.New(ds, nil, limits, ".")
	if err != nil {
		log.Fatal(err)
	}
	h := srv.Routes()
	limitsJSON, _ := json.Marshal(limits)

	for _, p := range pages {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/"+p, nil))
		if rec.Code != 200 {
			log.Fatalf("halaman /%s: HTTP %d", p, rec.Code)
		}
		prefix := "./"
		if p != "" {
			prefix = "../"
		}
		html := rewrite(rec.Body.String(), prefix)
		boot := `<script>window.LCS_STATIC={base:"` + prefix + `",limits:` + string(limitsJSON) + `};</script>` + "\n  "
		html = strings.Replace(html, `<script src="`+prefix+`static/js/app.js`, boot+`<script src="`+prefix+`static/js/app.js`, 1)
		dir := filepath.Join(*out, p)
		must(os.MkdirAll(dir, 0o755))
		must(os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644))
	}

	must(copyDir("static", filepath.Join(*out, "static")))
	must(copyFile(*dataPath, filepath.Join(*out, "static", "data", "FIFA23_official_data.csv")))
	wasmExec := filepath.Join(runtime.GOROOT(), "lib", "wasm", "wasm_exec.js")
	if _, err := os.Stat(wasmExec); err != nil {
		wasmExec = filepath.Join(runtime.GOROOT(), "misc", "wasm", "wasm_exec.js")
	}
	must(copyFile(wasmExec, filepath.Join(*out, "static", "js", "wasm_exec.js")))
	must(os.WriteFile(filepath.Join(*out, ".nojekyll"), nil, 0o644))
	log.Printf("situs statis ditulis ke %s/", *out)
}

// rewrite mengubah link absolut ("/ranking", "/static/...") menjadi relatif,
// agar situs berjalan di sub-path GitHub Pages (https://user.github.io/repo/).
func rewrite(html, prefix string) string {
	for _, attr := range []string{`href="/`, `src="/`} {
		html = strings.ReplaceAll(html, attr+`static/`, attr[:len(attr)-1]+prefix+`static/`)
		for _, p := range pages[1:] {
			html = strings.ReplaceAll(html, attr+p+`"`, attr[:len(attr)-1]+prefix+p+`/"`)
		}
		html = strings.ReplaceAll(html, attr+`"`, attr[:len(attr)-1]+prefix+`"`)
	}
	return html
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
