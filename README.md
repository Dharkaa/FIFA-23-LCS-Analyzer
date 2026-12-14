# FIFA 23 LCS Analyzer

Aplikasi web untuk membandingkan urutan peringkat pemain FIFA 23 berdasarkan **Overall** dan **Potential** menggunakan algoritma **Longest Common Subsequence (LCS)**, dengan dua implementasi yang dibandingkan hasil dan performanya:

1. **Iteratif**: bottom-up dynamic programming.
2. **Rekursif**: top-down dynamic programming dengan memoization.

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![Dependencies](https://img.shields.io/badge/dependencies-none-brightgreen)
![Dataset](https://img.shields.io/badge/dataset-FIFA%2023-8457E0)

---

## Daftar Isi

- [Gambaran Umum](#gambaran-umum)
- [Fitur](#fitur)
- [Cara Menjalankan](#cara-menjalankan)
- [Cara Kerja](#cara-kerja)
- [Struktur Proyek](#struktur-proyek)
- [API](#api)
- [Hasil Pengukuran](#hasil-pengukuran)
- [Pengujian](#pengujian)
- [Dataset](#dataset)
- [Dokumentasi Lengkap](#dokumentasi-lengkap)

---

## Gambaran Umum

Setiap pemain FIFA 23 punya nilai **Overall** (kemampuan saat ini) dan **Potential** (kemampuan maksimal). Proyek ini memakai metode **Same Population Ranking Comparison**:

1. Ambil satu populasi pemain yang sama.
2. Urutkan populasi itu dua kali: berdasarkan Overall dan berdasarkan Potential.
3. Ubah kedua ranking menjadi sequence Player ID.
4. Cari LCS dari kedua sequence, yaitu urutan pemain terpanjang yang posisi relatifnya sama di kedua ranking.

Contoh ilustrasi (bukan data FIFA 23 asli):

```text
Ranking Overall:   [101, 102, 103, 104, 105]
Ranking Potential: [101, 103, 105, 102, 104]

Salah satu LCS:    [101, 102, 104]   → panjang 3
LCS Similarity:    3 / 5 × 100% = 60%
```

> **Catatan:** LCS Similarity adalah proporsi panjang subsequence bersama terhadap ukuran populasi. Nilai ini **bukan** korelasi statistik dan **bukan** persentase pemain dengan peringkat identik.

## Fitur

| Halaman | Isi |
|---|---|
| **Dashboard** (`/`) | Ringkasan dataset, alur kerja, dan hasil analisis terakhir |
| **Dataset** (`/dataset`) | Jumlah baris, ID unik, kolom, rentang rating, dan baris yang ditolak |
| **Ranking** (`/ranking`) | Form populasi (sampel ber-seed atau seluruh pemain, filter posisi/klub/usia), dua tabel ranking, pencarian, filter "hanya LCS", dan export CSV |
| **Analisis LCS** (`/analysis`) | Relasi DP dan definisi X/Y/n/m, sequence X/Y, hasil LCS iteratif dan rekursif, similarity, pembanding urutan acak (30 trial ber-seed), uji sensitivitas tie-breaker, checklist validasi, dan export CSV |
| **Tabel DP** (`/dp`) | Visualisasi tabel DP iteratif dan memo rekursif beserta jalur backtracking (populasi kecil) |
| **Performa** (`/performance`) | Benchmark waktu dan alokasi heap kedua algoritma, waktu (ternormalisasi) per state potensial, grafik Chart.js, kompleksitas, dan export CSV |

Kelebihan lain:

- Ditulis dengan **Go standard library saja**, tanpa dependensi eksternal.
- **Bisa dipakai offline**, karena Chart.js sudah disertakan di `static/vendor/`.
- **Hasil bisa diulang:** sampling deterministik memakai seed dan tidak bergantung pada nilai Overall/Potential.

## Cara Menjalankan

### Prasyarat

- [Go](https://go.dev/dl/) versi **1.22 atau lebih baru**, karena proyek memakai pola routing `net/http` seperti `"GET /path"`.

### Langkah

```bash
git clone https://github.com/<username>/fifa23-lcs-analyzer.git
cd fifa23-lcs-analyzer

go run ./cmd/server
```

Setelah server berjalan, buka **http://localhost:8080** di browser.

### Opsi Server

```bash
go run ./cmd/server -addr :9090 -max-population 17660
```

| Flag | Default | Keterangan |
|---|---|---|
| `-addr` | `:8080` | Alamat HTTP server |
| `-data` | `dataset/raw/FIFA23_official_data.csv` | Path file CSV |
| `-web` | `.` | Folder yang berisi `templates/` dan `static/` |
| `-max-population` | `5000` | Batas ukuran populasi. Gunakan `17660` untuk seluruh pemain (tabel DP 4 × (N+1)² byte ≈ 1,25 GB per algoritma) |
| `-max-benchmark` | `3000` | Batas ukuran input per titik benchmark lewat website |
| `-max-dp` | `15` | Batas ukuran populasi untuk visualisasi tabel DP |
| `-baseline-trials` | `30` | Jumlah permutasi acak pembanding. Dikurangi otomatis bila N besar (anggaran 10⁹ state DP, minimal 5 trial) |

Jika file CSV tidak ditemukan, server tetap berjalan dan setiap halaman menampilkan pesan error.

**Batas server vs GitHub Pages.** Frontend membaca batas dari konfigurasi yang sedang berjalan (`/api/config` atau `window.LCS_STATIC`), jadi angka di UI selalu sama dengan yang diperiksa backend. Server lokal memakai default di atas (populasi 5.000, benchmark 3.000). Versi GitHub Pages (`cmd/staticgen`) memakai populasi 3.000 dan benchmark 2.000 karena komputasi berjalan di browser lewat WebAssembly (satu thread, memori tab terbatas).

### Build Binary

```bash
go build -o fifa23-lcs-analyzer ./cmd/server
./fifa23-lcs-analyzer
```

## Cara Kerja

Misalkan `X` adalah sequence ranking Overall (panjang `n`) dan `Y` adalah sequence ranking Potential (panjang `m`). Relasi DP-nya:

```text
DP[i][0] = DP[0][j] = 0

DP[i][j] = 1 + DP[i-1][j-1]                 jika X[i-1] == Y[j-1]
DP[i][j] = max(DP[i-1][j], DP[i][j-1])      jika berbeda
```

| | Iteratif (bottom-up) | Rekursif (top-down + memo) |
|---|---|---|
| Waktu | `O(n × m)` | `O(n × m)` |
| Ruang | `O(n × m)` | `O(n × m)` + stack rekursi `O(n + m)` |
| Penanda state belum dihitung | — | Sentinel `-1` |

**Analisis kompleksitas.**

- *Ukuran input:* n = |X| dan m = |Y|.
- *Operasi dasar:* membandingkan `X[i-1]` dengan `Y[j-1]` lalu mengisi satu state `DP[i][j]`.
- Ada n × m state non-basis. Iteratif mengisi masing-masing tepat satu kali; rekursif + memo menghitung setiap state paling banyak satu kali (panggilan berikutnya hanya membaca memo). Karena itu keduanya `O(n × m)`.
- Pada Same Population, n = m = N, sehingga waktu dan ruang menjadi `O(N²)`, ditambah stack rekursi `O(N)`.
- Rekonstruksi berjalan mundur dari `(n, m)` paling banyak n + m langkah, jadi `O(n + m)`. Rekonstruksi termasuk waktu yang diukur.
- Sorting ranking `O(N log N)` adalah tahap persiapan dan **tidak** ikut diukur.
- Waktu per state yang relatif datar pada grafik adalah *indikasi empiris* pertumbuhan `O(n × m)`, bukan bukti matematis.

**Aturan pengurutan ranking:** nilai rating diurutkan menurun. Jika nilainya sama, pemain diurutkan berdasarkan Player ID menaik. Karena Overall dan Potential berupa bilangan bulat, sangat banyak pemain bernilai sama (pada sampel 500 pemain, 499 berada di kelompok Overall yang seri). Aturan tie-breaker karena itu ikut menentukan urutan. Halaman Analisis menjalankan **uji sensitivitas tie-breaker** (Player ID menurun) sebagai eksperimen terpisah; hasil utama tetap memakai Player ID menaik.

**Pembanding urutan acak.** Sequence X diacak (Fisher–Yates ber-seed) sebanyak 30 kali, lalu dihitung LCS-nya terhadap X. Yang dilaporkan: jumlah trial, seed, rata-rata, minimum, maksimum, dan rata-rata similarity. Nilai 2√N ditampilkan sebagai *perkiraan teoretis* asimtotik, bukan hasil pengukuran. Untuk N besar jumlah trial dikurangi otomatis (minimal 5) agar beban server tetap wajar.

**Keputusan implementasi:**

- Tabel DP disimpan sebagai `int32` dalam satu slice kontigu, sehingga memorinya setengah dari `int` 64-bit.
- Kode algoritma ditulis dengan gaya yang mendekati `TUBES.go`: komentar dan nama lokal berbahasa Indonesia, serta loop counter eksplisit (`i := 0; for i < n { ...; i += 1 }`).
- Kedua algoritma memakai tie-breaking rekonstruksi yang sama (jika atas = kiri, pilih atas), jadi sequence LCS yang dihasilkan identik.
- Hanya satu komputasi berat yang berjalan dalam satu waktu (semaphore), dan `runtime.GC()` dipanggil di antara kedua algoritma.
- Hasil divalidasi: panjang LCS keduanya harus sama, dan sequence LCS harus merupakan subsequence dari X dan Y.

## Struktur Proyek

```text
.
├── cmd/server/            # Entry point web server
├── internal/
│   ├── data/              # Loader dan validasi CSV, model Player
│   ├── population/        # Pemilihan populasi (filter dan sampel ber-seed)
│   ├── ranking/           # Pembentukan ranking Overall dan Potential
│   ├── lcs/               # LCS iteratif, rekursif, rekonstruksi, baseline acak
│   ├── benchmark/         # Pengukuran waktu dan alokasi heap
│   └── handler/           # HTTP handler dan API JSON
├── templates/             # Template HTML (html/template)
├── static/
│   ├── css/               # Stylesheet
│   ├── js/                # Script per halaman
│   └── vendor/            # Chart.js (MIT)
├── dataset/
│   ├── raw/               # FIFA23_official_data.csv
│   └── processed/
└── docs/
    └── DESIGN.md          # Rancangan teknis lengkap
```

## API

| Method | Endpoint | Fungsi |
|---|---|---|
| `GET` | `/api/dataset/summary` | Ringkasan hasil loader |
| `GET` | `/api/dataset/filters` | Daftar posisi, klub, dan rentang usia yang ada di dataset |
| `GET` | `/api/config` | Batas aman dan pola benchmark |
| `POST` | `/api/ranking/compare` | Populasi → dua ranking → LCS iteratif dan rekursif → validasi |
| `POST` | `/api/lcs/dp-table` | Tabel DP dan memo untuk populasi kecil |
| `POST` | `/api/benchmark` | Benchmark dengan pola `dataset`, `near_identical`, `random`, `block_moves` |

Contoh request:

```bash
curl -X POST http://localhost:8080/api/ranking/compare \
  -H "Content-Type: application/json" \
  -d '{"population": {"mode": "sample", "sample_size": 500, "seed": 42}}'
```

Filter opsional dikirim di `population.filters` dengan field `position`, `club`, `age_min`, dan `age_max`. Format lengkapnya ada di [docs/DESIGN.md](docs/DESIGN.md).

## Hasil Pengukuran

Angka di bagian ini adalah **hasil pengukuran aktual**, bukan contoh. Contoh ilustrasi hanya ada di [Gambaran Umum](#gambaran-umum). Waktu bergantung pada perangkat; jalankan halaman Performa untuk mengukur di mesin sendiri. Lingkungan setiap pengukuran tercatat di halaman Performa (“Kondisi eksperimen”) dan di file CSV hasil export.

**Pengukuran 1: seluruh rentang N.** Sampel deterministik seed 42; Go 1.24, linux/amd64, Intel Xeon 2,30 GHz, 2 core, RAM 8 GB. Waktu adalah satu kali jalan. “Memori proses” adalah pemakaian RAM proses (perkiraan kasar), berbeda dengan *alokasi heap per eksekusi* di halaman Performa.

| n | Panjang LCS | LCS Similarity | Iteratif | Rekursif + memo | Memori proses |
|---:|---:|---:|---:|---:|---:|
| 2.000 | 394 | 19,70% | 9 ms | 23 ms | ±40 MB |
| 5.000 | 973 | 19,46% | 56 ms | 152 ms | ±123 MB |
| 10.000 | 1.892 | 18,92% | 247 ms | 582 ms | ±411 MB |
| 17.660 (semua) | 3.332 | 18,87% | 725 ms | 1,92 s | ±1,2 GB |

**Pengukuran 2: pembanding acak dan sensitivitas tie-breaker.** Server lokal, Go 1.27.5, windows/amd64, 8 core, sampel N = 500, seed 42:

| Besaran | Hasil |
|---|---:|
| Panjang LCS Overall vs Potential | 116 (23,20%) |
| Rata-rata LCS urutan acak (30 trial, seed 42) | 39,97 (7,99%) |
| Minimum – maksimum LCS acak | 36 – 44 |
| 2√N (perkiraan teoretis, bukan pengukuran) | ≈ 44,7 |
| Rasio terhadap rata-rata acak | ≈ 2,9× |
| LCS dengan tie-breaker alternatif (Player ID menurun) | 115 (selisih −1) |

Artinya, kemiripan urutan kedua ranking sekitar **2,9× lebih tinggi** daripada kebetulan. Mengganti tie-breaker hanya menggeser panjang LCS sebanyak 1 dari 500 (0,2%) pada sampel ini; untuk populasi lain, lihat kartu uji sensitivitas di halaman Analisis.

**Keterbatasan.** Hasil berlaku untuk FIFA 23 saja. Sampel ber-seed hanya mewakili satu kemungkinan pengambilan; ulangi dengan beberapa seed untuk melihat variasinya. Urutan pemain yang ratingnya seri ditentukan tie-breaker, sehingga panjang LCS bisa sedikit berubah bila aturan tie-breaker diganti.

## Pengujian

```bash
# Unit test semua paket
go test ./...

# Benchmark standar Go
go test ./internal/benchmark -run=^$ -bench=. -benchmem
```

Unit test mencakup loader dataset, pemilihan populasi, pembentukan ranking, kedua implementasi LCS beserta rekonstruksinya, benchmark, dan HTTP handler. Fixture wajib LCS (`TestFixtureWajib`):

| X | Y | LCS |
|---|---|---:|
| `[1,2,3]` | `[1,2,3]` | 3 |
| `[1,2,3]` | `[3,2,1]` | 1 |
| `[1,2,3,4]` | `[1,3,4]` | 3 |
| `[1,2,4,3]` | `[1,3,4]` | 2 |
| `[]` | `[1,2]` | 0 |
| `[1,2]` | `[]` | 0 |
| `[]` | `[]` | 0 |

Pemeriksaan sebelum rilis: `gofmt -l .`, `go vet ./...`, `go test ./...`, `go build ./cmd/server`, build WebAssembly, lalu `go run ./cmd/staticgen -out docs`.

## Dataset

- **Sumber:** [FIFA Player Stats Database – Kaggle (bryanb)](https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database/data?select=FIFA23_official_data.csv)
- **File:** `dataset/raw/FIFA23_official_data.csv` (khusus edisi FIFA 23)
- **Isi:** 17.660 pemain valid, 29 kolom, Overall 43–91, Potential 42–95

Detail validasi dan catatan kolom ada di [dataset/README.md](dataset/README.md).

## Dokumentasi Lengkap

Rancangan teknis lengkap ada di **[docs/DESIGN.md](docs/DESIGN.md)**. Isinya mencakup analisis kebutuhan memori, desain API, design token UI, rencana benchmark, kriteria pengujian, dan catatan keputusan implementasi.

---

<sub>Data pemain © EA Sports, diperoleh dari dataset publik Kaggle. Proyek ini dibuat untuk keperluan akademik (Tugas Besar Analisis Algoritma).</sub>
