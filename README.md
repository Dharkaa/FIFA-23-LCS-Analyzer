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
| **Analisis LCS** (`/analysis`) | Sequence X/Y, hasil LCS iteratif dan rekursif, similarity, pembanding urutan acak, checklist validasi, dan export CSV |
| **Tabel DP** (`/dp`) | Visualisasi tabel DP iteratif dan memo rekursif beserta jalur backtracking (populasi kecil) |
| **Performa** (`/performance`) | Benchmark waktu dan memori kedua algoritma, grafik Chart.js, waktu per sel, dan export CSV |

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
| `-max-population` | `5000` | Batas ukuran populasi. Gunakan `17660` untuk seluruh pemain (butuh ±1,3 GB RAM) |
| `-max-benchmark` | `3000` | Batas ukuran input per titik benchmark lewat website |
| `-max-dp` | `15` | Batas ukuran populasi untuk visualisasi tabel DP |

Jika file CSV tidak ditemukan, server tetap berjalan dan setiap halaman menampilkan pesan error.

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
| Penanda sel belum dihitung | — | Sentinel `-1` |

**Aturan pengurutan ranking:** nilai rating diurutkan menurun. Jika nilainya sama, pemain diurutkan berdasarkan Player ID menaik.

**Keputusan implementasi:**

- Tabel DP disimpan sebagai `int32` dalam satu slice kontigu, sehingga memorinya setengah dari `int` 64-bit.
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
│   ├── benchmark/         # Pengukuran waktu dan memori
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

Diukur dengan sampel deterministik seed 42 pada Go 1.24, linux/amd64, Intel Xeon 2,30 GHz, 2 core, RAM 8 GB. Angka akan berbeda di perangkat lain.

| n | Panjang LCS | LCS Similarity | Iteratif | Rekursif + memo | Memori proses |
|---:|---:|---:|---:|---:|---:|
| 2.000 | 394 | 19,70% | 9 ms | 23 ms | ±40 MB |
| 5.000 | 973 | 19,46% | 56 ms | 152 ms | ±123 MB |
| 10.000 | 1.892 | 18,92% | 247 ms | 582 ms | ±411 MB |
| 17.660 (semua) | 3.332 | 18,87% | 725 ms | 1,92 s | ±1,2 GB |

**Pembanding urutan acak.** Untuk N = 500, panjang LCS Overall vs Potential adalah 116, sedangkan rata-rata LCS terhadap urutan acak hanya 39,0. Artinya, kemiripan urutan kedua ranking sekitar **3× lebih tinggi** daripada kebetulan.

## Pengujian

```bash
# Unit test semua paket
go test ./...

# Benchmark standar Go
go test ./internal/benchmark -run=^$ -bench=. -benchmem
```

Unit test mencakup loader dataset, pemilihan populasi, pembentukan ranking, kedua implementasi LCS beserta rekonstruksinya, benchmark, dan HTTP handler.

## Dataset

- **Sumber:** [FIFA Player Stats Database – Kaggle (bryanb)](https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database/data?select=FIFA23_official_data.csv)
- **File:** `dataset/raw/FIFA23_official_data.csv` (khusus edisi FIFA 23)
- **Isi:** 17.660 pemain valid, 29 kolom, Overall 43–91, Potential 42–95

Detail validasi dan catatan kolom ada di [dataset/README.md](dataset/README.md).

## Dokumentasi Lengkap

Rancangan teknis lengkap ada di **[docs/DESIGN.md](docs/DESIGN.md)**. Isinya mencakup analisis kebutuhan memori, desain API, design token UI, rencana benchmark, kriteria pengujian, dan catatan keputusan implementasi.

---

<sub>Data pemain © EA Sports, diperoleh dari dataset publik Kaggle. Proyek ini dibuat untuk keperluan akademik (Tugas Besar Analisis Algoritma).</sub>
