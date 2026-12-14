# FIFA 23 LCS Analyzer

Dokumen ini merupakan rancangan teknis dan panduan implementasi website **FIFA 23 LCS Analyzer**, yaitu aplikasi untuk membandingkan urutan peringkat pemain berdasarkan atribut **Overall** dan **Potential** menggunakan algoritma **Longest Common Subsequence (LCS)**.

> **Dataset utama:** [FIFA Player Stats Database – Kaggle (BryanB)](https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database/data?select=FIFA23_official_data.csv). File yang digunakan khusus edisi FIFA 23, yaitu `FIFA23_official_data.csv`. Nama file lokal proyek adalah `FIFA23_official_data.csv` dan lokasi yang diharapkan adalah `dataset/raw/FIFA23_official_data.csv`.
>
> **Metode utama:** *Same Population Ranking Comparison*. Kedua ranking harus dibentuk dari kelompok pemain yang sama. Pemain diurutkan secara terpisah berdasarkan Overall dan Potential, kemudian dua sequence Player ID dibandingkan menggunakan LCS.

---

## 1. Ringkasan Proyek

### 1.1 Tujuan

Aplikasi memuat data pemain FIFA 23, membentuk dua urutan peringkat dari populasi pemain yang sama, lalu membandingkannya menggunakan dua implementasi LCS:

1. **Iteratif (Bottom-Up Dynamic Programming)**.
2. **Rekursif (Top-Down Dynamic Programming dengan Memoization)**.

Aplikasi menampilkan ranking Overall, ranking Potential, panjang LCS, salah satu sequence LCS yang valid, ringkasan kesamaan urutan, serta perbandingan waktu eksekusi kedua implementasi.

### 1.2 Topik dan Permasalahan

**Topik Tugas Besar:**

> Membandingkan urutan peringkat pemain berdasarkan Overall dan Potential menggunakan LCS.

Setiap pemain memiliki nilai Overall dan Potential. Dua ranking dibuat dari kumpulan pemain yang sama: ranking pertama diurutkan berdasarkan Overall, sedangkan ranking kedua diurutkan berdasarkan Potential. LCS digunakan untuk mencari subsequence terpanjang berisi identitas pemain yang urutannya relatif sama pada kedua ranking.

LCS pada proyek ini mengukur **kesamaan urutan relatif**, bukan korelasi statistik antara nilai Overall dan Potential, bukan kesamaan nilai rating, dan bukan penilaian langsung terhadap kualitas pemain.

### 1.3 Istilah Utama

| Istilah | Arti dalam proyek |
|---|---|
| Populasi | Kelompok pemain yang sama dan memenuhi kriteria analisis |
| Ranking Overall | Urutan pemain berdasarkan Overall dari nilai tertinggi ke terendah |
| Ranking Potential | Urutan pemain berdasarkan Potential dari nilai tertinggi ke terendah |
| Sequence | Rangkaian Player ID sesuai urutan ranking |
| LCS | Subsequence terpanjang yang muncul pada kedua sequence dengan urutan relatif yang sama |
| Same Population | Kedua ranking dibentuk dari anggota populasi yang identik |
| Top-N terpisah | Dua kelompok Top-N dipilih secara independen dari atribut masing-masing; bukan metode utama proyek |

### 1.4 Metode Same Population

Metode utama proyek adalah **Same Population**, dengan aturan:

1. Muat dan validasi seluruh data pemain FIFA 23.
2. Tentukan satu populasi analisis berdasarkan kriteria yang sama, tanpa memilih anggota berdasarkan Overall atau Potential.
3. Gunakan anggota populasi tersebut untuk kedua ranking.
4. Urutkan salinan populasi pertama berdasarkan Overall descending.
5. Urutkan salinan populasi kedua berdasarkan Potential descending.
6. Bentuk sequence dari Player ID masing-masing ranking.
7. Jalankan LCS pada kedua sequence.

Jika tidak ada filter atau sampling, populasi adalah seluruh pemain valid dalam dataset. Jika ukuran populasi dibatasi karena pertimbangan memori, subset harus dipilih **sekali** dari populasi valid dengan metode deterministik yang tidak menggunakan Overall atau Potential, lalu subset yang sama digunakan untuk kedua ranking. Catat ukuran subset, kriteria, dan seed sampling di hasil analisis.

**Jangan** mengambil Top-N Overall dan Top-N Potential secara terpisah untuk mode Same Population. Cara tersebut mengubah keanggotaan kedua kelompok dan membuat hasil LCS mengukur gabungan kesamaan anggota serta kesamaan urutan.

### 1.5 Tie-Breaking Ranking

Untuk memastikan hasil pengurutan deterministik:

- Ranking Overall: Overall descending, kemudian ID ascending jika nilai Overall sama.
- Ranking Potential: Potential descending, kemudian ID ascending jika nilai Potential sama.

Aturan ID ascending adalah aturan teknis untuk menentukan urutan ketika rating sama. Aturan ini harus disebutkan dalam laporan karena pemain dengan nilai rating identik tidak memiliki perbedaan nilai pada atribut tersebut.

---

## 2. Dataset dan Validasi Data

### 2.1 Sumber Dataset

| Informasi | Keterangan |
|---|---|
| Nama dataset | FIFA Player Stats Database |
| Platform | Kaggle |
| Pembuat/akun | `bryanb` |
| Edisi yang digunakan | FIFA 23 saja |
| File sumber | `FIFA23_official_data.csv` |
| Lokasi file lokal | `dataset/raw/FIFA23_official_data.csv` |
| Tautan | https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database/data?select=FIFA23_official_data.csv |

Jangan mencampurkan file FIFA 17, FIFA 18, FIFA 19, FIFA 20, FIFA 21, atau FIFA 22. Proyek ini hanya menggunakan file FIFA 23 yang ditentukan.

### 2.2 Hasil Pemeriksaan File yang Diunggah

Ringkasan berikut berasal dari pemeriksaan file `FIFA23_official_data.csv` yang diberikan dalam percakapan ini. Loader tetap harus menjalankan validasi ulang terhadap file yang benar-benar berada di repository.

| Pemeriksaan | Hasil pemeriksaan |
|---|---:|
| Jumlah baris pemain | 17.660 |
| Jumlah kolom | 29 |
| Jumlah ID unik | 17.660 |
| Missing value pada kolom utama (`ID`, `Name`, `Overall`, `Potential`) | 0 |
| Rentang Overall | 43–91 |
| Rentang Potential | 42–95 |
| Duplikasi ID | Tidak ditemukan |

Angka di atas merupakan hasil pemeriksaan file yang diunggah pada saat penyusunan dokumen. Jika file diganti atau diperbarui, jalankan pemeriksaan ulang dan sesuaikan angka dokumentasi.

### 2.3 Kolom Dataset yang Digunakan

| Kolom | Keterangan | Penggunaan |
|---|---|---|
| `ID` | Identitas pemain | Kunci unik dan elemen sequence |
| `Name` | Nama pemain | Label yang ditampilkan pada website |
| `Overall` | Rating keseluruhan | Dasar pengurutan ranking pertama |
| `Potential` | Rating potensi | Dasar pengurutan ranking kedua |
| `Club` | Klub pemain, jika tersedia pada file | Metadata/filter opsional |
| `Position` | Posisi pemain, jika tersedia pada file | Metadata/filter opsional |
| `Age` | Usia pemain, jika tersedia pada file | Metadata/filter opsional |

Kolom opsional hanya boleh digunakan setelah loader memastikan kolom tersebut benar-benar tersedia pada header file. Kolom inti yang wajib tersedia adalah `ID`, `Name`, `Overall`, dan `Potential`.

### 2.4 Validasi Dataset saat Loading

Saat aplikasi memuat CSV, lakukan pemeriksaan berikut:

1. File dapat dibuka dan header CSV dapat dibaca.
2. Kolom wajib `ID`, `Name`, `Overall`, dan `Potential` tersedia.
3. `ID` dapat diparsing sebagai identitas pemain dan tidak kosong.
4. `ID` tidak duplikat. Jika ada duplikasi, tampilkan error atau laporan data; jangan memilih salah satu baris diam-diam.
5. `Name` tidak kosong untuk data pemain yang akan ditampilkan.
6. `Overall` dan `Potential` dapat diparsing sebagai bilangan bulat dalam rentang rating yang masuk akal.
7. Baris yang tidak valid dilaporkan dengan nomor baris dan alasan. Jangan menghapus data tidak valid secara diam-diam.
8. Jumlah baris yang dibaca, jumlah pemain valid, jumlah ID unik, dan jumlah baris yang ditolak ditampilkan pada ringkasan dataset.

Gunakan `encoding/csv` dari Go Standard Library. Jika file memiliki BOM UTF-8, tangani BOM pada header. Jangan mengasumsikan encoding sebelum memeriksa file aktual.

### 2.5 Penyimpanan Dataset di Proyek

File CSV tidak dimasukkan ke dalam file Markdown. README hanya mendokumentasikan sumber dan cara penggunaan dataset. File CSV yang sesungguhnya disimpan di folder proyek:

```text
fifa23-lcs-analyzer/
└── dataset/
    ├── raw/
    │   └── FIFA23_official_data.csv
    ├── processed/
    └── README.md
```

Langkah memasukkan data:

1. Unduh hanya `FIFA23_official_data.csv` dari halaman Kaggle yang ditautkan pada bagian 2.1.
2. Simpan file di `dataset/raw/`.
3. Pastikan nama file persis sama dengan konfigurasi aplikasi.
4. Jangan mengedit nilai pemain secara manual.
5. Jalankan validasi loader sebelum membentuk ranking.
6. File hasil preprocessing, jika memang diperlukan, disimpan di `dataset/processed/` dan tidak menimpa file sumber.

### 2.6 Definisi Populasi Analisis

Populasi adalah himpunan pemain valid setelah validasi dataset dan penerapan kriteria filter yang dipilih pengguna.

Contoh:

- Tanpa filter: seluruh pemain valid FIFA 23.
- Filter posisi: hanya pemain pada posisi tertentu, apabila kolom posisi tersedia dan nilainya sudah dinormalisasi.
- Filter klub: hanya pemain dari klub tertentu, apabila kolom klub tersedia.
- Filter usia: hanya pemain dalam rentang usia tertentu, apabila kolom usia tersedia.

Filter diterapkan **satu kali sebelum proses pengurutan**. Hasil populasi yang sama kemudian disalin untuk membentuk ranking Overall dan Potential.

Jika pengguna memilih ukuran sampel `N`, sistem mengambil `N` pemain dari populasi valid menggunakan sampling deterministik dengan seed yang dicatat. Pemilihan sampel tidak boleh memakai nilai Overall atau Potential sebagai kriteria. Sampel yang sama digunakan untuk kedua ranking.

Mode default yang disarankan adalah populasi valid yang sama dengan ukuran analisis yang dibatasi sesuai kemampuan perangkat. Penggunaan seluruh 17.660 pemain dapat diaktifkan hanya setelah uji kelayakan memori dan waktu.

---

## 3. Ruang Lingkup Fitur

### 3.1 Fitur Utama

| Fitur | Deskripsi | Prioritas |
|---|---|---|
| Dataset overview | Menampilkan nama file, jumlah pemain, kolom, dan status validasi | Wajib |
| Populasi analysis | Menentukan populasi sama melalui filter/sampling yang tidak bergantung pada Overall/Potential | Wajib |
| Ranking Overall | Mengurutkan populasi berdasarkan Overall descending dan ID ascending sebagai tie-breaker | Wajib |
| Ranking Potential | Mengurutkan populasi yang sama berdasarkan Potential descending dan ID ascending sebagai tie-breaker | Wajib |
| Sequence generator | Membentuk sequence dari Player ID kedua ranking | Wajib |
| LCS iteratif | Menghitung LCS menggunakan Bottom-Up DP | Wajib |
| LCS rekursif | Menghitung LCS menggunakan Top-Down DP dengan memoization | Wajib |
| Rekonstruksi LCS | Menghasilkan salah satu subsequence LCS yang valid | Wajib |
| Result validation | Memastikan panjang LCS kedua metode sama dan hasil merupakan subsequence valid | Wajib |
| Similarity summary | Menampilkan `LCS length / population size × 100%` dengan label interpretasi yang tepat | Wajib |
| Benchmark | Membandingkan waktu eksekusi kedua algoritma pada input identik | Wajib |
| Grafik benchmark | Menampilkan waktu eksekusi terhadap ukuran input | Wajib |
| Ranking table | Menampilkan ranking Overall dan Potential | Wajib |
| DP visualization | Menampilkan tabel DP untuk ukuran input kecil | Opsional tetapi disarankan |
| Export result | Mengunduh ringkasan ranking/LCS/benchmark ke CSV | Opsional |

### 3.2 Di Luar Ruang Lingkup Awal

- Prediksi performa pemain di dunia nyata.
- Mengukur korelasi statistik Overall dan Potential.
- Menentukan pemain terbaik secara objektif dari hasil LCS.
- Mengubah LCS menjadi algoritma LIS sebagai algoritma utama tugas.
- Sistem akun dan autentikasi pengguna.
- Database relasional, kecuali nantinya benar-benar diperlukan.
- Frontend framework besar seperti React atau Next.js.
- Membandingkan beberapa edisi FIFA dalam satu eksperimen. Dataset proyek hanya FIFA 23.

---

## 4. Teknologi

| Bagian | Teknologi | Kegunaan |
|---|---|---|
| Bahasa utama | Go (Golang) | Algoritma, backend, data processing, benchmark |
| HTTP server | `net/http` | Routing dan penanganan request |
| Template | `html/template` | Merender halaman HTML dari Go |
| Data pertukaran | JSON | Komunikasi frontend-backend |
| Data pemain | CSV dan `encoding/csv` | Membaca dataset FIFA 23 |
| Frontend | HTML, CSS, JavaScript | Tampilan dan interaksi |
| Grafik | Chart.js | Grafik waktu eksekusi |
| Pengujian | `testing` | Unit test dan benchmark Go |

**Keputusan implementasi:** gunakan Go Standard Library terlebih dahulu. Framework backend tambahan tidak diperlukan untuk ruang lingkup aplikasi ini.

Dokumentasi resmi:

- Go: <https://go.dev/doc/>
- Go `net/http`: <https://pkg.go.dev/net/http>
- Go `html/template`: <https://pkg.go.dev/html/template>
- Go `encoding/csv`: <https://pkg.go.dev/encoding/csv>
- Go `testing`: <https://pkg.go.dev/testing>
- Chart.js: <https://www.chartjs.org/docs/latest/>

---

## 5. Arsitektur Aplikasi

Aplikasi menggunakan arsitektur sederhana. Frontend mengirim request HTTP ke backend Go. Backend membaca dataset, membentuk populasi dan ranking, menjalankan algoritma LCS, melakukan validasi hasil, lalu mengirim response JSON.

```text
┌────────────────────────────────────────────────────────┐
│                       FRONTEND                         │
│               HTML + CSS + JavaScript                  │
│ Dataset overview | Filter | Ranking | LCS | Benchmark  │
└──────────────────────────┬─────────────────────────────┘
                           │ HTTP / JSON
┌──────────────────────────▼─────────────────────────────┐
│                       BACKEND GO                       │
│                                                        │
│  HTTP Handler                                          │
│      │                                                 │
│      ▼                                                 │
│  Input validation                                      │
│      │                                                 │
│      ▼                                                 │
│  Dataset Loader ──► Player records                     │
│      │                                                 │
│      ▼                                                 │
│  Population Builder (satu populasi bersama)             │
│      │                                                 │
│      ├───────────────┬────────────────┐                │
│      ▼               ▼                │                │
│  Sort Overall    Sort Potential       │                │
│      │               │                │                │
│      ▼               ▼                │                │
│  Sequence X      Sequence Y           │                │
│      └───────────────┬────────────────┘                │
│                      ▼                                 │
│                LCS Engine                              │
│          ┌───────────┴───────────┐                     │
│          ▼                       ▼                     │
│    Iterative LCS          Recursive LCS                │
│    Bottom-Up DP            Top-Down + Memo             │
│          └───────────┬───────────┘                     │
│                      ▼                                 │
│             Result Validation                          │
│                      ▼                                 │
│                  Benchmark                             │
└──────────────────────┬─────────────────────────────────┘
                       │
┌──────────────────────▼─────────────────────────────────┐
│                     OUTPUT                             │
│ Rankings | Sequence LCS | Similarity | Runtime | Chart │
└────────────────────────────────────────────────────────┘
```

### 5.1 Prinsip Pemisahan Tanggung Jawab

- Paket `data` hanya mengurus pembacaan, validasi, dan representasi data pemain.
- Paket `population` mengurus pembentukan kelompok pemain yang sama untuk dua ranking.
- Paket `ranking` mengurutkan kelompok yang sama berdasarkan Overall dan Potential.
- Paket `lcs` hanya mengurus perhitungan LCS dan rekonstruksi hasil.
- Paket `benchmark` hanya mengurus pengukuran performa algoritma.
- Paket `handler` menerima HTTP request, memvalidasi input, dan mengirim response.
- Frontend hanya mengurus interaksi dan penyajian hasil.

Algoritma harus dapat diuji melalui unit test tanpa menjalankan website.

---

## 6. Struktur Folder

Struktur awal yang disarankan:

```text
fifa23-lcs-analyzer/
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── data/
│   │   ├── loader.go
│   │   ├── player.go
│   │   └── loader_test.go
│   │
│   ├── population/
│   │   ├── selector.go
│   │   └── selector_test.go
│   │
│   ├── ranking/
│   │   ├── ranking.go
│   │   └── ranking_test.go
│   │
│   ├── lcs/
│   │   ├── iterative.go
│   │   ├── recursive.go
│   │   ├── reconstruct.go
│   │   └── lcs_test.go
│   │
│   ├── benchmark/
│   │   └── benchmark.go
│   │
│   └── handler/
│       ├── handler.go
│       └── response.go
│
├── templates/
│   ├── layout.html
│   ├── index.html
│   ├── ranking.html
│   └── analysis.html
│
├── static/
│   ├── css/
│   │   └── style.css
│   ├── js/
│   │   ├── app.js
│   │   ├── ranking.js
│   │   └── benchmark.js
│   └── vendor/
│       └── chart.js
│
├── dataset/
│   ├── raw/
│   │   └── FIFA23_official_data.csv
│   ├── processed/
│   └── README.md
│
├── go.mod
└── README.md
```

Tanggung jawab file utama:

| File | Tanggung jawab |
|---|---|
| `player.go` | Struct/model data pemain |
| `loader.go` | Membaca dan memvalidasi CSV |
| `selector.go` | Menentukan populasi yang sama dan sampling deterministik |
| `ranking.go` | Mengurutkan pemain berdasarkan Overall dan Potential |
| `iterative.go` | Algoritma LCS iteratif |
| `recursive.go` | Algoritma LCS rekursif + memoization |
| `reconstruct.go` | Rekonstruksi salah satu sequence LCS valid |
| `benchmark.go` | Pengukuran runtime dan memori |
| `handler.go` | HTTP handler dan integrasi service |
| `main.go` | Inisialisasi aplikasi dan HTTP server |

---

## 7. Model Data dan Pembentukan Ranking

### 7.1 Model Player

Model minimal yang dibutuhkan:

```go
type Player struct {
    ID        int
    Name      string
    Overall   int
    Potential int

    // Metadata opsional jika kolom tersedia dan tervalidasi.
    Club     string
    Position string
    Age      int
}
```

Field metadata opsional dapat disesuaikan dengan header file CSV yang sebenarnya. Kolom inti yang wajib digunakan adalah ID, Name, Overall, dan Potential.

### 7.2 Pembentukan Same Population

Misalkan `P` adalah kumpulan pemain valid setelah filter diterapkan.

```text
P = valid players after shared filters

X = copy(P), sorted by Overall descending, ID ascending
Y = copy(P), sorted by Potential descending, ID ascending

Sequence X = [player.ID for player in X]
Sequence Y = [player.ID for player in Y]
```

Invariant yang wajib dipenuhi:

1. `len(X) == len(Y)`.
2. Set ID pada X sama persis dengan set ID pada Y.
3. Tidak ada ID duplikat dalam X maupun Y.
4. Setiap ID pada X dan Y berasal dari populasi P yang sama.
5. Pengurutan hanya berbeda pada atribut utama: Overall atau Potential; aturan tie-breaker tetap sama.

### 7.3 Aturan Pengurutan

Ranking Overall:

```text
1. Overall descending
2. ID ascending jika Overall sama
```

Ranking Potential:

```text
1. Potential descending
2. ID ascending jika Potential sama
```

Jangan menggunakan `Name` sebagai identitas sequence karena nama tidak selalu unik. Gunakan `ID` sebagai kunci pemain.

### 7.4 Contoh Pembentukan Sequence

Contoh berikut hanya ilustrasi, bukan data yang diklaim berasal dari CSV:

| ID | Name | Overall | Potential |
|---|---|---:|---:|
| 101 | Player A | 91 | 95 |
| 102 | Player B | 89 | 90 |
| 103 | Player C | 87 | 93 |
| 104 | Player D | 85 | 88 |
| 105 | Player E | 83 | 91 |

Ranking Overall:

```text
101, 102, 103, 104, 105
```

Ranking Potential:

```text
101, 103, 105, 102, 104
```

Kedua sequence kemudian dibandingkan menggunakan LCS. Contoh tersebut menunjukkan bahwa elemen sequence adalah ID pemain, bukan nilai rating.

### 7.5 Pemilihan Populasi dan Ukuran Analisis

Aplikasi dapat menyediakan opsi:

- Seluruh pemain valid (jika sumber daya perangkat mencukupi).
- Filter berdasarkan metadata yang tervalidasi, misalnya posisi, klub, atau rentang usia.
- Sampel deterministik berukuran N dari populasi yang telah difilter, dengan seed yang dicatat.

Semua filter dan sampling diterapkan **sebelum** ranking Overall dan Potential dibuat. Dengan demikian, kedua ranking selalu berasal dari anggota yang sama.

Jangan menyediakan pilihan `Top-N Overall` dan `Top-N Potential` sebagai metode utama Same Population. Jika fitur Top-N terpisah disediakan sebagai eksplorasi tambahan, beri label yang jelas dan jelaskan bahwa interpretasinya berbeda.

---

## 8. Desain Algoritma LCS

Misalkan:

- `X` adalah sequence Player ID berdasarkan ranking Overall, panjang `n`.
- `Y` adalah sequence Player ID berdasarkan ranking Potential, panjang `m`.
- `DP[i][j]` adalah panjang LCS antara `i` elemen pertama X dan `j` elemen pertama Y.

### 8.1 Relasi Dynamic Programming

Kondisi dasar:

```text
DP[i][0] = 0
DP[0][j] = 0
```

Jika ID pemain pada kedua prefix sama:

```text
DP[i][j] = 1 + DP[i-1][j-1]
```

Jika berbeda:

```text
DP[i][j] = max(DP[i-1][j], DP[i][j-1])
```

Kompleksitas waktu terburuk kedua pendekatan dengan DP/memoization penuh adalah `O(n × m)`. Kompleksitas ruang tabel penuh adalah `O(n × m)`, belum termasuk overhead stack rekursif pada pendekatan rekursif.

### 8.2 Algoritma 1 — Iteratif (Bottom-Up)

**Cara kerja:**

1. Buat tabel DP berukuran `(n+1) × (m+1)`.
2. Inisialisasi baris dan kolom pertama dengan nol.
3. Iterasi `i` dari 1 sampai `n`.
4. Untuk setiap `i`, iterasi `j` dari 1 sampai `m`.
5. Bandingkan `X[i-1]` dan `Y[j-1]`.
6. Terapkan relasi DP.
7. Panjang LCS berada pada `DP[n][m]`.
8. Lakukan backtracking untuk memperoleh salah satu sequence LCS.

Pseudocode:

```text
LCS_ITERATIVE(X, Y):
    n = length(X)
    m = length(Y)
    buat DP berukuran (n+1) x (m+1), isi nol

    for i = 1 sampai n:
        for j = 1 sampai m:
            if X[i-1] == Y[j-1]:
                DP[i][j] = 1 + DP[i-1][j-1]
            else:
                DP[i][j] = max(DP[i-1][j], DP[i][j-1])

    kembalikan DP dan DP[n][m]
```

### 8.3 Algoritma 2 — Rekursif (Top-Down dengan Memoization)

**Cara kerja:**

1. Mulai dari subpermasalahan `LCS(n, m)`.
2. Jika `i == 0` atau `j == 0`, kembalikan nol.
3. Jika hasil `memo[i][j]` sudah tersedia, gunakan hasil tersebut.
4. Jika `X[i-1] == Y[j-1]`, hitung `1 + LCS(i-1, j-1)`.
5. Jika berbeda, hitung maksimum dari `LCS(i-1, j)` dan `LCS(i, j-1)`.
6. Simpan hasil ke `memo[i][j]` sebelum mengembalikannya.
7. Gunakan memoization untuk rekonstruksi salah satu LCS yang valid.

Pseudocode:

```text
LCS_RECURSIVE(i, j):
    if i == 0 atau j == 0:
        return 0

    if memo[i][j] sudah dihitung:
        return memo[i][j]

    if X[i-1] == Y[j-1]:
        memo[i][j] = 1 + LCS_RECURSIVE(i-1, j-1)
    else:
        memo[i][j] = max(
            LCS_RECURSIVE(i-1, j),
            LCS_RECURSIVE(i, j-1)
        )

    return memo[i][j]
```

**Catatan implementasi:** nilai nol yang sah harus dapat dibedakan dari kondisi memo yang belum dihitung. Gunakan sentinel seperti `-1` pada tabel integer yang diinisialisasi secara khusus, atau gunakan struktur penanda terpisah.

### 8.4 Rekonstruksi Sequence LCS

Nilai `DP[n][m]` hanya menunjukkan panjang LCS. Aplikasi juga harus mengembalikan salah satu sequence Player ID yang valid.

Untuk tabel DP:

1. Mulai dari `i = n`, `j = m`.
2. Jika `X[i-1] == Y[j-1]`, masukkan ID tersebut ke hasil sementara, lalu bergerak diagonal (`i--`, `j--`).
3. Jika berbeda, bergerak ke sel atas atau kiri yang memiliki nilai DP lebih besar.
4. Jika nilai atas dan kiri sama, gunakan aturan tie-breaking yang konsisten, misalnya memilih sel atas.
5. Balik hasil sementara karena penelusuran berjalan dari belakang.

Untuk pendekatan rekursif, gunakan memoization untuk melakukan rekonstruksi dengan prinsip yang sama. Tetapkan aturan tie-breaking yang sama agar hasil kedua implementasi konsisten bila memungkinkan.

**Validasi penting:** dapat terdapat lebih dari satu LCS dengan panjang maksimum yang sama. Pengujian harus memastikan hasil merupakan subsequence dari X dan Y serta panjangnya sama dengan nilai LCS maksimum. Jangan hanya mengharuskan string hasil kedua algoritma selalu identik jika aturan tie-breaking belum disamakan.

### 8.5 Contoh Input dan Hasil

Contoh ini hanya ilustrasi algoritma, bukan klaim hasil dari dataset:

```text
Ranking Overall:   [101, 102, 103, 104, 105]
Ranking Potential: [101, 103, 105, 102, 104]

Salah satu LCS:    [101, 102, 104]
Panjang LCS:       3
```

Kedua algoritma harus menghasilkan panjang LCS yang sama dan sequence yang valid.

### 8.6 Interpretasi Similarity

Untuk dua sequence dengan anggota yang sama dan panjang `N`, aplikasi dapat menampilkan ringkasan:

```text
LCS Similarity = (LCS Length / N) × 100%
```

Nilai ini adalah **proporsi panjang subsequence bersama terhadap jumlah pemain populasi**, bukan korelasi statistik, bukan persentase pemain dengan peringkat identik, dan bukan ukuran langsung kualitas pemain.

---

## 9. Kebutuhan Memori dan Batas Ukuran Input

Jika kedua sequence memiliki panjang N, tabel DP penuh memiliki `(N+1) × (N+1)` sel.

Untuk populasi 17.660 pemain, tabel memiliki sekitar 311,9 juta sel (menggunakan dimensi `N × N` sebagai pendekatan). Dengan `int` 64-bit, nilai tabel saja memerlukan sekitar 2,5 GB dalam satuan desimal, belum termasuk overhead slice, objek, data pemain, dan stack.

| Ukuran N | Perkiraan sel DP (`N × N`) |
|---:|---:|
| 100 | 10.000 |
| 250 | 62.500 |
| 500 | 250.000 |
| 1.000 | 1.000.000 |
| 2.000 | 4.000.000 |
| 5.000 | 25.000.000 |
| 10.000 | 100.000.000 |
| 17.660 | 311.875.600 |

Catatan:

- Angka di atas menghitung sel utama `N × N`; implementasi tabel sebenarnya menggunakan `(N+1) × (N+1)`.
- Dua algoritma sebaiknya dijalankan dan diukur secara terpisah, bukan menyimpan dua tabel besar secara bersamaan.
- Uji ukuran input secara bertahap dan catat penggunaan memori aktual.
- Jangan menganggap seluruh 17.660 pemain pasti dapat diproses pada semua perangkat.
- Tetapkan batas maksimum aplikasi setelah pengujian pada perangkat pengembangan.
- Visualisasi seluruh matriks DP tidak layak untuk ukuran besar; tampilkan tabel hanya untuk input kecil.

Karena tugas membandingkan dua implementasi LCS, jangan mengganti algoritma utama dengan LIS atau pendekatan lain. Jika hubungan matematis LCS dan LIS dibahas, posisikan sebagai catatan teori/pengembangan lanjutan, bukan pengganti implementasi yang diminta.

---

## 10. Desain API Backend

### 10.1 `GET /`

Mengembalikan halaman utama dari `templates/index.html`.

### 10.2 `GET /api/dataset/summary`

Mengembalikan ringkasan dataset, misalnya nama file, jumlah baris, jumlah pemain valid, kolom inti, serta status validasi.

Contoh response konseptual:

```json
{
  "dataset": "FIFA 23 Official Data",
  "file": "FIFA23_official_data.csv",
  "player_count": 17660,
  "valid": true,
  "required_columns": ["ID", "Name", "Overall", "Potential"]
}
```

Angka response harus berasal dari hasil loader saat aplikasi berjalan, bukan hardcode.

### 10.3 `GET /api/dataset/filters`

Mengembalikan pilihan filter yang benar-benar tersedia pada file, misalnya daftar posisi atau klub jika kolom terkait telah divalidasi. Jangan mengirim filter yang tidak didukung dataset.

### 10.4 `POST /api/ranking/compare`

Membentuk satu populasi, mengurutkannya berdasarkan Overall dan Potential, lalu menjalankan kedua implementasi LCS.

Contoh request konseptual:

```json
{
  "population": {
    "mode": "all_valid",
    "sample_size": 500,
    "seed": 42,
    "filters": {
      "position": null,
      "club": null
    }
  }
}
```

`sample_size` dan filter bersifat opsional sesuai implementasi. Jika mode `all_valid` digunakan, semua pemain valid menjadi populasi. Jika sampling digunakan, seed dan ukuran sampel harus dicatat. Filter hanya boleh menggunakan kolom yang tersedia dan divalidasi.

Contoh response konseptual:

```json
{
  "population_size": 500,
  "ranking_overall": [101, 102, 103],
  "ranking_potential": [101, 103, 102],
  "iterative": {
    "lcs_ids": [101, 102],
    "length": 2
  },
  "recursive": {
    "lcs_ids": [101, 102],
    "length": 2
  },
  "similarity_percent": 0.4,
  "results_match": true
}
```

Nilai pada contoh JSON hanya ilustrasi format. Implementasi harus mengembalikan data aktual, dan response produksi dapat membatasi jumlah ID yang dikirim agar payload tidak terlalu besar.

### 10.5 `POST /api/benchmark`

Menerima daftar ukuran input dan konfigurasi pengulangan, lalu menjalankan benchmark kedua algoritma pada pasangan sequence yang identik.

Contoh request konseptual:

```json
{
  "sizes": [10, 20, 50, 100, 200, 500, 1000],
  "repetitions": 10,
  "seed": 42
}
```

Contoh response konseptual:

```json
{
  "measurements": [
    {
      "n": 100,
      "m": 100,
      "iterative_ns": 0,
      "recursive_memo_ns": 0
    }
  ]
}
```

Nilai `0` di atas adalah placeholder format, bukan hasil benchmark. Benchmark harus menggunakan data aktual.

### 10.6 Validasi API

- Validasi ukuran populasi terhadap batas aman aplikasi.
- Tolak ukuran nol atau negatif.
- Pastikan sampel tidak melebihi jumlah pemain valid setelah filter.
- Pastikan kedua ranking dibentuk dari populasi dan ID yang sama.
- Jangan menerima daftar Player ID arbitrer dari browser sebagai sumber kebenaran populasi tanpa validasi backend.
- Berikan pesan error yang jelas untuk file tidak ditemukan, CSV tidak valid, filter tidak dikenal, atau ukuran input melebihi batas.
- Jangan menjalankan benchmark ukuran besar melalui request normal tanpa batas waktu dan batas memori.

---

## 11. Desain Halaman Website dan UI

### 11.1 Arah Visual dan Identitas UI

Arah visual website adalah **football player analytics dashboard**: modern, rapi, informatif, dan berorientasi pada data pemain. Tampilan utama menggunakan tema terang agar tabel ranking, nilai rating, sequence Player ID, tabel DP, dan grafik mudah dibaca.

Gunakan navy untuk identitas aplikasi, biru untuk ranking Overall dan aksi utama, teal/hijau untuk ranking Potential, serta ungu untuk menandai elemen yang termasuk LCS.

Prinsip desain:

- Utamakan keterbacaan data dibanding dekorasi.
- Gunakan latar belakang terang dan kartu putih untuk memisahkan area konten.
- Gunakan warna Overall dan Potential secara konsisten pada seluruh halaman.
- Gunakan warna ungu untuk menyorot Player ID yang termasuk salah satu LCS.
- Jangan menyampaikan informasi hanya melalui warna; sertakan label atau teks.
- Hindari terlalu banyak warna aksen, animasi, gradien, dan bayangan tebal.

### 11.2 Palet Warna Utama

| Peran | Nama token | Hex | Penggunaan |
|---|---|---|---|
| Brand / header | `--color-navy-900` | `#14213D` | Header, sidebar, footer gelap |
| Brand gelap | `--color-navy-950` | `#0B132B` | Area gelap dan hover navigasi |
| Aksi utama | `--color-primary-600` | `#2563EB` | Tombol utama, link aktif |
| Aksi hover | `--color-primary-700` | `#1D4ED8` | Hover tombol utama |
| Latar halaman | `--color-background` | `#F5F7FB` | Latar keseluruhan |
| Permukaan/kartu | `--color-surface` | `#FFFFFF` | Kartu, panel, tabel |
| Teks utama | `--color-text` | `#111827` | Judul, isi, angka |
| Teks sekunder | `--color-muted` | `#64748B` | Deskripsi dan metadata |
| Border | `--color-border` | `#E2E8F0` | Garis tabel dan kartu |
| Overall | `--color-overall` | `#2563EB` | Label/ranking Overall |
| Potential | `--color-potential` | `#0F9D80` | Label/ranking Potential |
| LCS highlight | `--color-lcs` | `#7C3AED` | Pemain yang termasuk LCS |
| Success | `--color-success` | `#15803D` | Validasi hasil berhasil |
| Warning | `--color-warning` | `#B45309` | Peringatan ukuran input |
| Error | `--color-error` | `#B91C1C` | Error validasi/proses |

### 11.3 Warna dan Gaya Grafik

| Elemen | Warna | Penggunaan |
|---|---|---|
| Seri Iteratif | `#2563EB` | Bar/garis waktu LCS iteratif |
| Seri Rekursif + Memoization | `#F59E0B` | Bar/garis waktu LCS rekursif |
| Ranking Overall | `#2563EB` | Identitas ranking Overall |
| Ranking Potential | `#0F9D80` | Identitas ranking Potential |
| Sorotan LCS | `#7C3AED` | Menandai elemen sequence hasil LCS |

Legenda dan nama algoritma harus tetap ditampilkan. Jangan mengandalkan warna saja untuk membedakan informasi.

### 11.4 Tipografi dan Bentuk Komponen

- Font utama: `Inter` jika tersedia; fallback `system-ui`, `-apple-system`, `BlinkMacSystemFont`, `"Segoe UI"`, dan `sans-serif`.
- Judul halaman: tegas dan ringkas.
- Teks isi: sekitar `14–16px` dengan line-height yang nyaman.
- Label dan metadata: sekitar `12–14px`, tetap terbaca.
- Radius kartu: `12–16px`.
- Radius tombol dan input: `8–10px`.
- Gunakan spacing kelipatan `4px` atau `8px`.
- Gunakan border lembut dan bayangan tipis.

### 11.5 Design Tokens CSS

```css
:root {
  --color-navy-900: #14213D;
  --color-navy-950: #0B132B;
  --color-primary-600: #2563EB;
  --color-primary-700: #1D4ED8;

  --color-background: #F5F7FB;
  --color-surface: #FFFFFF;
  --color-text: #111827;
  --color-muted: #64748B;
  --color-border: #E2E8F0;

  --color-overall: #2563EB;
  --color-potential: #0F9D80;
  --color-lcs: #7C3AED;

  --color-success: #15803D;
  --color-warning: #B45309;
  --color-error: #B91C1C;

  --color-iterative: #2563EB;
  --color-recursive: #F59E0B;

  --radius-card: 14px;
  --radius-control: 9px;
  --shadow-card: 0 2px 10px rgba(15, 23, 42, 0.05);
}

body {
  margin: 0;
  background: var(--color-background);
  color: var(--color-text);
  font-family: Inter, system-ui, -apple-system, BlinkMacSystemFont,
    "Segoe UI", sans-serif;
}

.card {
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-card);
  box-shadow: var(--shadow-card);
}
```

### 11.6 Halaman Dashboard

Menampilkan:

- Nama aplikasi: **FIFA 23 LCS Analyzer**.
- Ringkasan sumber dataset dan jumlah pemain valid.
- Penjelasan singkat perbandingan Overall dan Potential.
- Ringkasan ukuran populasi terakhir yang dianalisis.
- Tombol menuju Ranking Comparison dan Performance Analysis.

### 11.7 Halaman Dataset Overview

Menampilkan:

- Nama file dan sumber dataset.
- Jumlah baris yang dibaca dan pemain valid.
- Jumlah ID unik.
- Daftar kolom inti.
- Jumlah baris tidak valid/missing pada kolom inti.
- Status validasi dan pesan jika file tidak ditemukan atau header tidak sesuai.

### 11.8 Halaman Ranking Comparison

Komponen:

- Pilihan populasi: seluruh pemain valid, filter bersama, atau sampel deterministik.
- Filter metadata yang tersedia dan tervalidasi, misalnya klub, posisi, atau usia.
- Input ukuran sampel dan seed bila mode sampling digunakan.
- Ringkasan jumlah pemain dalam populasi.
- Tabel ranking Overall dengan nomor peringkat, ID, nama, Overall, Potential.
- Tabel ranking Potential dengan nomor peringkat, ID, Potential, Overall.
- Tombol **Compare Rankings**.

Kedua tabel harus menggunakan populasi pemain yang sama. Nilai rank ditampilkan sesuai urutan masing-masing atribut.

### 11.9 Halaman LCS Analysis

Menampilkan:

- Sequence Player ID berdasarkan Overall.
- Sequence Player ID berdasarkan Potential.
- Panjang kedua sequence.
- Sequence LCS hasil iteratif.
- Sequence LCS hasil rekursif.
- Panjang LCS.
- Persentase `LCS length / population size × 100%`.
- Status validasi: panjang kedua hasil sama dan sequence valid pada kedua input.
- Detail nama pemain untuk ID yang termasuk LCS.

### 11.10 Halaman DP Visualization

Menampilkan tabel DP untuk ukuran input kecil. Pemilihan ukuran maksimum matriks yang divisualisasikan harus dikonfigurasi dan diuji. Untuk input besar, jangan merender seluruh matriks ke browser; tampilkan peringatan dan hasil ringkas saja.

### 11.11 Halaman Performance Analysis

Menampilkan:

- Ukuran input/populasi (`n`, `m`).
- Waktu eksekusi LCS iteratif.
- Waktu eksekusi LCS rekursif dengan memoization.
- Grafik perbandingan waktu eksekusi.
- Penggunaan memori jika diukur.
- Catatan kondisi eksperimen: versi Go, sistem operasi, spesifikasi perangkat, pola sequence, seed, jumlah pengulangan, dan metode pengukuran.

---

## 12. Rencana Benchmark dan Analisis Kompleksitas

### 12.1 Kompleksitas Teoretis

| Implementasi | Kompleksitas waktu terburuk | Kompleksitas ruang |
|---|---:|---:|
| Iteratif Bottom-Up | `O(n × m)` | `O(n × m)` |
| Rekursif Top-Down + Memoization | `O(n × m)` | `O(n × m)` |

Kompleksitas ruang mencakup tabel DP/memoization penuh. Pendekatan rekursif juga memiliki overhead stack pemanggilan fungsi.

### 12.2 Ukuran Input Awal

Mulai dari ukuran kecil dan tingkatkan bertahap:

```text
10, 20, 50, 100, 200, 500, 1.000
```

Ukuran lebih besar seperti 2.000, 5.000, dan 10.000 hanya dijalankan setelah uji kelayakan memori dan stack. Pengujian seluruh 17.660 pemain tidak boleh dijanjikan sebelum diuji pada perangkat yang digunakan.

### 12.3 Sumber Input Benchmark

Pisahkan dua jenis eksperimen:

1. **Studi kasus dataset:** gunakan ranking Overall dan Potential dari populasi FIFA 23 yang sama.
2. **Eksperimen ukuran input:** gunakan pasangan permutasi Player ID yang disiapkan secara deterministik untuk ukuran yang meningkat. Bila mengambil sampel dari dataset, gunakan satu sampel ID yang sama untuk membentuk kedua ranking dan catat seed-nya.

Benchmark bertujuan mengukur kedua implementasi pada input yang sama. Jangan menggunakan Top-N Overall dan Top-N Potential yang berbeda untuk mengklaim pengujian Same Population.

### 12.4 Variasi Data Uji

Gunakan beberapa bentuk pasangan sequence:

- Dua ranking yang hampir sama.
- Dua ranking dengan banyak perubahan urutan.
- Ranking dengan beberapa blok elemen yang berpindah posisi.
- Permutasi deterministik dengan seed berbeda.

Karena sequence ranking merupakan permutasi ID unik dari populasi yang sama, generator benchmark harus mempertahankan sifat tersebut. Untuk unit test LCS umum, boleh gunakan sequence kecil dengan elemen berulang sebagai pengujian tambahan.

### 12.5 Prosedur Pengukuran

1. Muat CSV dan bentuk populasi sebelum timer algoritma dimulai.
2. Siapkan sequence X dan Y sebelum timer dimulai.
3. Pastikan kedua algoritma menerima pasangan sequence identik.
4. Ukur waktu algoritma termasuk alokasi struktur DP/memoization yang memang menjadi bagian implementasi.
5. Jangan memasukkan waktu parsing CSV, sorting ranking, HTTP, atau render grafik ke waktu LCS.
6. Gunakan beberapa pengulangan dan laporkan median atau statistik ringkasan yang dipilih.
7. Catat versi Go, sistem operasi, spesifikasi perangkat, ukuran input, seed, dan kondisi eksperimen.
8. Verifikasi panjang dan validitas LCS sebelum menerima hasil waktu.
9. Jalankan iteratif dan rekursif secara terpisah untuk menghindari dua matriks besar tersimpan bersamaan.

Gunakan `go test -bench` untuk benchmark Go yang terstandar. Jangan menjalankan ukuran besar tanpa batas memori/waktu.

---

## 13. Pengujian dan Kriteria Penerimaan

### 13.1 Unit Test Dataset Loader

- File CSV dapat dibaca.
- Kolom wajib ditemukan.
- ID kosong atau duplikat terdeteksi.
- Nilai Overall/Potential tidak valid terdeteksi.
- Jumlah baris valid dan ditolak dilaporkan.

### 13.2 Unit Test Population dan Ranking

- Filter diterapkan sebelum ranking.
- Kedua ranking berisi set ID yang sama.
- Tidak ada ID duplikat.
- Ranking Overall benar secara descending.
- Ranking Potential benar secara descending.
- Tie-breaking ID ascending berjalan konsisten.
- Sampling deterministik menghasilkan anggota yang sama ketika seed dan parameter sama.

### 13.3 Unit Test LCS

Gunakan kasus:

- Sequence kosong.
- Dua sequence identik.
- Tidak ada ID yang sama.
- Sequence berbeda urutan.
- Beberapa kemungkinan LCS dengan panjang maksimum yang sama.
- Sequence satu elemen.
- Sequence ranking dengan ID unik.

Validasi hasil:

1. Panjang LCS iteratif sama dengan panjang LCS rekursif.
2. Sequence hasil adalah subsequence dari X.
3. Sequence hasil adalah subsequence dari Y.
4. Panjang sequence hasil sama dengan panjang maksimum yang dihitung.
5. Untuk input yang sama, hasil panjang kedua algoritma harus sama.

### 13.4 Integration dan Acceptance Test

Proyek dianggap memenuhi kriteria dasar jika:

- Dataset FIFA 23 dapat dimuat dan divalidasi.
- Satu populasi pemain dapat dibentuk.
- Dua ranking terbentuk dari anggota yang identik.
- Sequence menggunakan Player ID.
- Kedua algoritma mengembalikan panjang LCS yang sama.
- Website menampilkan ranking, hasil LCS, dan ringkasan similarity.
- Benchmark memakai input yang identik dan prosedurnya terdokumentasi.
- UI memberi peringatan ketika ukuran input melebihi batas aman.

---

## 14. Risiko Teknis dan Mitigasi

| Risiko | Dampak | Mitigasi |
|---|---|---|
| File CSV tidak ditemukan atau header berbeda | Dataset tidak dapat dimuat | Periksa path dan kolom wajib; tampilkan error yang jelas |
| ID pemain duplikat | Identitas sequence tidak valid | Validasi ID unik dan laporkan duplikasi |
| Overall/Potential tidak valid | Ranking salah | Validasi tipe dan rentang nilai |
| Populasi berbeda antar-ranking | Interpretasi LCS bias | Bentuk satu populasi, salin, lalu sort dua salinan |
| Tie pada rating | Ranking tidak deterministik | Gunakan ID ascending sebagai tie-breaker |
| Input terlalu besar | Memori tinggi dan proses lambat | Batasi ukuran, uji bertahap, dan catat resource |
| Kedalaman rekursi | Overhead stack atau kegagalan pada input besar | Uji batas praktis dan dokumentasikan hasil |
| Hasil LCS berbeda karena tie-breaking | Sequence hasil dapat berbeda walau panjang sama | Samakan aturan rekonstruksi atau validasi panjang dan subsequence |
| Benchmark tidak adil | Kesimpulan performa bias | Input identik, pengukuran terpisah, pengulangan, kondisi konsisten |
| Matriks DP terlalu besar untuk UI | Browser tidak responsif | Visualisasikan matriks hanya untuk input kecil |

---

## 15. Tahapan Pengembangan dan Kriteria Selesai

### Tahap 1 — Dataset Loader

- [ ] Inisialisasi module Go.
- [ ] Letakkan `FIFA23_official_data.csv` di `dataset/raw/`.
- [ ] Buat struct `Player`.
- [ ] Implementasikan pembacaan CSV.
- [ ] Validasi kolom inti, ID unik, dan nilai rating.
- [ ] Tampilkan ringkasan jumlah data valid dan tidak valid.

**Kriteria selesai:** file FIFA 23 dapat dibaca dan menghasilkan kumpulan Player valid.

### Tahap 2 — Population dan Ranking

- [ ] Implementasikan shared population/filter.
- [ ] Implementasikan sampling deterministik opsional.
- [ ] Buat ranking Overall descending + ID ascending.
- [ ] Buat ranking Potential descending + ID ascending.
- [ ] Bentuk sequence Player ID.
- [ ] Validasi kedua sequence berasal dari set ID yang sama.

**Kriteria selesai:** dua sequence ranking valid dengan populasi identik.

### Tahap 3 — Modul Algoritma LCS

- [ ] Implementasikan LCS iteratif Bottom-Up.
- [ ] Implementasikan LCS rekursif Top-Down dengan memoization.
- [ ] Implementasikan rekonstruksi sequence LCS.
- [ ] Tambahkan unit test.
- [ ] Pastikan kedua algoritma menghasilkan panjang LCS sama.

**Kriteria selesai:** algoritma dapat diuji secara independen dari website.

### Tahap 4 — Benchmark

- [ ] Buat generator pasangan ranking/permutasi deterministik.
- [ ] Buat benchmark dua implementasi.
- [ ] Ukur beberapa ukuran input secara bertahap.
- [ ] Catat runtime dan memori jika memungkinkan.
- [ ] Ekspor hasil benchmark untuk grafik dan laporan.

**Kriteria selesai:** tersedia hasil benchmark yang dapat direproduksi dan kondisi pengujian terdokumentasi.

### Tahap 5 — Dasar Frontend

- [ ] Buat struktur HTML halaman.
- [ ] Terapkan CSS design tokens dan komponen.
- [ ] Implementasikan JavaScript dasar dan `fetch()`.
- [ ] Buat halaman statis untuk dashboard dan ranking.

**Kriteria selesai:** pengguna dapat berinteraksi dengan form dan tabel statis.

### Tahap 6 — Backend HTTP

- [ ] Buat server dengan `net/http`.
- [ ] Sajikan template dan static files.
- [ ] Implementasikan endpoint dataset summary.
- [ ] Implementasikan endpoint ranking comparison.
- [ ] Implementasikan endpoint benchmark.
- [ ] Tambahkan validasi request dan response JSON.

**Kriteria selesai:** frontend dapat memanggil backend dan menampilkan hasil aktual.

### Tahap 7 — Visualisasi dan Integrasi Final

- [ ] Tampilkan dua tabel ranking.
- [ ] Tampilkan sequence LCS.
- [ ] Sorot pemain yang masuk LCS.
- [ ] Tampilkan similarity dengan label interpretasi yang benar.
- [ ] Tampilkan tabel DP untuk input kecil.
- [ ] Tampilkan tabel dan grafik benchmark.
- [ ] Uji alur dari loading dataset sampai hasil ditampilkan.

**Kriteria selesai:** website menjalankan alur analisis FIFA 23 secara lengkap dan hasil dapat dijelaskan.

---

## 16. Cara Menjalankan Proyek (Rencana)

Setelah struktur dan `main.go` dibuat:

```bash
# Inisialisasi module (jalankan satu kali)
go mod init fifa23-lcs-analyzer

# Menjalankan unit test
go test ./...

# Menjalankan benchmark paket (sesuaikan path setelah paket dibuat)
go test ./internal/benchmark -bench=. -benchmem

# Menjalankan web server
go run ./cmd/server
```

Perintah benchmark dan lokasi paket dapat disesuaikan setelah implementasi selesai.

---

## 17. Keputusan Proyek

### 17.1 Sudah Ditetapkan

- Topik: **Membandingkan urutan peringkat pemain berdasarkan Overall dan Potential menggunakan LCS**.
- Dataset: FIFA Player Stats Database – FIFA 23 saja.
- File: `FIFA23_official_data.csv`.
- Elemen sequence: Player ID.
- Metode populasi: Same Population.
- Ranking pertama: Overall descending, tie-breaker ID ascending.
- Ranking kedua: Potential descending, tie-breaker ID ascending.
- Algoritma pertama: Iteratif Bottom-Up DP.
- Algoritma kedua: Rekursif Top-Down DP dengan Memoization.
- Platform: website.
- Backend dan bahasa utama: Go.
- Frontend: HTML, CSS, JavaScript.
- Grafik: Chart.js.

### 17.2 Perlu Diuji atau Diputuskan saat Implementasi

- Batas maksimum populasi yang layak pada perangkat pengembangan.
- Apakah analisis default menggunakan seluruh pemain atau sampel deterministik.
- Kriteria filter populasi yang akan disediakan di UI.
- Ukuran maksimum untuk visualisasi tabel DP.
- Jumlah pengulangan dan konfigurasi benchmark final.
- Apakah export hasil ranking/LCS diperlukan.

---

## 18. Prinsip Pengembangan

1. Prioritaskan kebenaran data dan algoritma sebelum mempercantik tampilan.
2. Gunakan hanya dataset FIFA 23 pada proyek ini.
3. Bentuk satu populasi yang sama sebelum membuat dua ranking.
4. Gunakan Player ID sebagai elemen sequence, bukan nama pemain atau rating.
5. Terapkan tie-breaking yang deterministik pada kedua ranking.
6. Jangan menafsirkan panjang LCS sebagai korelasi statistik Overall dan Potential.
7. Kedua algoritma harus menerima pasangan sequence yang identik.
8. Pisahkan waktu algoritma dari loading CSV, sorting ranking, HTTP, dan render UI.
9. Catat batas memori dan rekursi secara jujur.
10. Gunakan angka hasil eksperimen yang benar-benar diukur; jangan memasukkan angka ilustrasi sebagai hasil.
11. Jika beberapa LCS memiliki panjang maksimum yang sama, validasi panjang dan keabsahan subsequence, bukan hanya kesamaan teks hasil.

---

## 19. Referensi

- Dataset: [Kaggle – FIFA Player Stats Database (FIFA 23 file)](https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database/data?select=FIFA23_official_data.csv)
- Go documentation: <https://go.dev/doc/>
- Go `net/http`: <https://pkg.go.dev/net/http>
- Go `html/template`: <https://pkg.go.dev/html/template>
- Go `encoding/csv`: <https://pkg.go.dev/encoding/csv>
- Go `testing`: <https://pkg.go.dev/testing>
- Chart.js: <https://www.chartjs.org/docs/latest/>

Dokumen ini merupakan **blueprint teknis** untuk pengembangan FIFA 23 LCS Analyzer. Nilai jumlah pemain dan hasil validasi dataset merujuk pada file yang pernah diunggah dan diperiksa dalam percakapan. Loader tetap harus melakukan validasi ulang terhadap salinan `dataset/raw/FIFA23_official_data.csv` yang benar-benar digunakan di repository.

---

## 20. Catatan Implementasi (hasil pengerjaan)

Bagian ini mencatat keputusan yang diambil saat implementasi dan hasil uji kelayakan yang benar-benar diukur.

### 20.1 Cara menjalankan

```bash
# Go 1.22+ (memakai pola routing net/http "GET /path")
go test ./...                                         # unit test
go test ./internal/benchmark -run=^$ -bench=. -benchmem # benchmark standar Go
go run ./cmd/server                                   # buka http://localhost:8080
```

Flag server:

| Flag | Default | Keterangan |
|---|---|---|
| `-addr` | `:8080` | alamat HTTP |
| `-data` | `dataset/raw/FIFA23_official_data.csv` | path CSV |
| `-web` | `.` | folder berisi `templates/` dan `static/` |
| `-max-population` | `5000` | batas populasi Ranking/Analisis. Gunakan `17660` untuk seluruh pemain (tabel DP 4 × (N+1)² byte ≈ 1,25 GB per algoritma) |
| `-max-benchmark` | `3000` | batas n per titik benchmark lewat website |
| `-max-dp` | `15` | batas populasi untuk visualisasi tabel DP |
| `-baseline-trials` | `30` | jumlah permutasi acak pembanding (dikurangi otomatis untuk N besar, minimal 5) |

Build GitHub Pages (`cmd/staticgen`) memakai batas lebih kecil: populasi 3.000 dan benchmark 2.000, karena komputasi berjalan di browser lewat WebAssembly. Frontend membaca batas dari konfigurasi runtime (`/api/config` atau `window.LCS_STATIC`), sehingga UI dan backend selalu memakai angka yang sama.

Jika CSV tidak ditemukan atau header tidak sesuai, server tetap berjalan dan setiap halaman menampilkan pesan error.

### 20.2 Halaman dan endpoint

| Halaman | Isi |
|---|---|
| `/` | Dashboard: ringkasan dataset, cara kerja, analisis terakhir (disimpan di browser) |
| `/dataset` | Dataset Overview: jumlah baris, ID unik, kolom, rentang rating, baris ditolak |
| `/ranking` | Form populasi + dua tabel ranking (cari, filter "hanya LCS", paginasi, export CSV) |
| `/analysis` | Relasi DP + definisi X/Y/n/m, sequence X/Y, LCS iteratif & rekursif, similarity, pembanding acak, uji sensitivitas tie-breaker, checklist validasi, tabel pemain LCS, export CSV |
| `/dp` | Tabel DP iteratif dan memo rekursif (sel −1 = tidak dikunjungi) dengan jalur backtracking |
| `/performance` | Benchmark, grafik waktu / waktu per state potensial / alokasi heap (Chart.js), kompleksitas, kondisi eksperimen, export CSV |

| Endpoint | Fungsi |
|---|---|
| `GET /api/dataset/summary` | ringkasan hasil loader |
| `GET /api/dataset/filters` | posisi, klub, rentang usia yang benar-benar ada di file |
| `GET /api/config` | batas aman dan pola benchmark |
| `POST /api/ranking/compare` | populasi → dua ranking → LCS iteratif & rekursif → validasi |
| `POST /api/lcs/dp-table` | tabel DP + memo untuk populasi kecil |
| `POST /api/benchmark` | benchmark pada pola `dataset`, `near_identical`, `random`, `block_moves` |

Request `compare`/`dp-table` memakai format bagian 10.4 (`population.mode` = `all_valid` atau `sample`, plus `sample_size`, `seed`, `filters.position`, `filters.club`, `filters.age_min`, `filters.age_max`).

### 20.3 Keputusan teknis

- **Tabel DP bertipe `int32`** dalam satu slice kontigu: memori menjadi setengah dari `int` 64-bit (±1,25 GB untuk 17.660 × 17.660).
- **Sentinel memo = −1**, sehingga nilai 0 yang sah bisa dibedakan dari state yang belum dihitung.
- **Gaya kode algoritma** mengikuti `TUBES.go`: komentar dan nama lokal berbahasa Indonesia, loop counter eksplisit (`i := 0; for i < n { ...; i += 1 }`), tanpa mengubah API yang diekspor, tabel `int32` kontigu, `sort.Slice`, sentinel, dan aturan backtracking.
- **Tie-breaking rekonstruksi sama untuk kedua algoritma** (atas = kiri → pilih atas). Hasilnya, sequence LCS iteratif dan rekursif identik. Pengujian tetap memeriksa panjang dan validitas subsequence.
- **Sampling deterministik**: partial Fisher–Yates dengan `math/rand` ber-seed pada populasi terurut ID, tanpa melihat Overall/Potential.
- **ID duplikat**: semua baris yang ID-nya duplikat ditolak dan dilaporkan; tidak ada yang dipilih diam-diam.
- **Satu komputasi berat dalam satu waktu** (semaphore) dan `runtime.GC()` di antara iteratif dan rekursif, agar dua tabel besar tidak tersimpan bersamaan.
- **Benchmark** mengukur waktu di sekitar pemanggilan algoritma (termasuk alokasi tabel dan rekonstruksi) dengan jam monotonic beresolusi tinggi (`QueryPerformanceCounter` di Windows, `time.Now` di sistem lain). Satu sampel berlangsung minimal 1 ms: eksekusi yang lebih singkat diulang di dalam sampel lalu dirata-rata, sehingga n kecil tidak tercatat 0. Dilaporkan median dari beberapa pengulangan, serta `runtime.MemStats.TotalAlloc` untuk alokasi heap per eksekusi. Alokasi heap **bukan** puncak RAM proses dan tidak menghitung stack rekursi. Sorting ranking `O(N log N)` disiapkan sebelum timer dan tidak ikut diukur; rekonstruksi `O(n + m)` ikut diukur. Hasil diverifikasi sebelum diterima.
- **Kompleksitas.** Ukuran input n = |X|, m = |Y|; operasi dasar = membandingkan `X[i-1]` dengan `Y[j-1]` lalu mengisi satu state. Setiap state dihitung paling banyak sekali (iteratif tepat sekali, rekursif + memo paling banyak sekali), sehingga waktu `O(n × m)`. Pada Same Population n = m = N → `O(N²)` ditambah stack `O(N)` untuk rekursif. Contoh persamaan karakteristik pada materi 03b tidak dipaksakan ke LCS karena DP ini tidak dianalisis lewat relasi rekurens satu variabel.

### 20.4 Uji kelayakan ukuran populasi (hasil terukur)

**Hasil aktual** pada lingkungan pengembangan (Go 1.24, linux/amd64, Intel Xeon 2,30 GHz, 2 core, RAM 8 GB). Sampel deterministik seed 42, satu kali jalan. “Memori proses” adalah pemakaian RAM proses (perkiraan), berbeda dengan alokasi heap per eksekusi di halaman Performa. Ulangi di perangkat Anda sebelum mengutip angka ini di laporan.

| n | Panjang LCS | LCS Similarity | Iteratif | Rekursif + memo | Memori proses |
|---:|---:|---:|---:|---:|---:|
| 2.000 | 394 | 19,70% | 9 ms | 23 ms | ±40 MB |
| 5.000 | 973 | 19,46% | 56 ms | 152 ms | ±123 MB |
| 10.000 | 1.892 | 18,92% | 247 ms | 582 ms | ±411 MB |
| 17.660 (semua) | 3.332 | 18,87% | 725 ms | 1,92 s | ±1,2 GB |

Kesimpulan untuk bagian 17.2:

- Seluruh 17.660 pemain **dapat** diproses di perangkat ini, termasuk kedalaman rekursi ±35.000 (stack goroutine Go tumbuh dinamis). Batas default tetap 5.000 agar aman di laptop dengan RAM lebih kecil; aktifkan dengan `-max-population 17660`.
- Default analisis: sampel deterministik N = 500, seed 42.
- Filter UI: posisi (posisi skuad pada file), klub, dan rentang usia.
- Visualisasi DP: maksimum 15 pemain.
- Benchmark website: ukuran 10–1.000 dengan 10 pengulangan (maks. n = 3.000, 20 pengulangan). Ukuran lebih besar dijalankan lewat `go test -bench`.
- Export CSV tersedia untuk ranking, hasil LCS, dan benchmark.

### 20.5 Pembanding urutan acak, sensitivitas tie-breaker, dan waktu per state

Dua tambahan untuk mendukung tujuan analisis kompleksitas dan penafsiran hasil:

**Pembanding urutan acak** (halaman Ranking dan Analisis LCS). Persentase LCS saja belum menjawab "seberapa mirip". Karena itu aplikasi mengacak sequence Overall sebanyak 30 kali (flag `-baseline-trials`; Fisher–Yates ber-seed, seed sama dengan seed populasi) dan menghitung panjang LCS terhadap setiap acakan. Setiap trial berbiaya O(N²), jadi untuk N besar jumlah trial dikurangi otomatis agar total state ≤ 10⁹ (minimal 5 trial); jumlah yang diminta dan yang dijalankan sama-sama dilaporkan, bersama seed, rata-rata, minimum, maksimum, dan rata-rata similarity. Panjang LCS ini dihitung dengan DP dua baris (`lcs.Length`, ruang O(m)) hanya sebagai patokan; dua implementasi utama yang dibandingkan tetap iteratif dan rekursif. Rasio = panjang LCS Overall vs Potential ÷ rata-rata panjang LCS acak. Sebagai *perkiraan teoretis* (bukan hasil ukur), LCS dua permutasi acak berukuran N mendekati 2√N. Rasio hanya dibandingkan antar-populasi berukuran sama, karena nilainya ikut bertambah saat N membesar.

Hasil aktual (server lokal, Go 1.27.5, windows/amd64, sampel seed 42, 30 trial):

| N | LCS Overall vs Potential | Rata-rata LCS acak | Min–maks acak | 2√N (teoretis) | Rasio |
|---:|---:|---:|---:|---:|---:|
| 500 | 116 (23,20%) | 39,97 (7,99%) | 36–44 | 44,7 | 2,90× |
| 5.000 | 973 (19,46%) | 134,90 (2,70%) | 130–145 | 141,4 | 7,21× |

**Uji sensitivitas tie-breaker** (halaman Analisis LCS). Overall/Potential bernilai bulat sehingga hampir semua pemain berada di kelompok seri (sampel 500: 499 pemain pada Overall, 494 pada Potential). Populasi yang sama diurutkan ulang dengan tie-breaker Player ID **menurun**, lalu hanya panjang LCS-nya dihitung (`lcs.Length`, memori O(N)). Hasil ini dilaporkan terpisah dan tidak mengubah hasil utama (Player ID menaik). Hasil aktual seed 42: N = 500 → 115 (selisih −1); N = 5.000 → 974 (selisih +1). Artinya pengaruh tie-breaker terhadap panjang LCS kecil pada sampel ini, tetapi tetap merupakan keterbatasan yang perlu disebut di laporan.

**Waktu (ternormalisasi) per state potensial** (halaman Performa). Kolom "Iteratif / state" dan "Rekursif / state" = waktu median ÷ (n × m). Penyebut n × m adalah jumlah state *potensial*: iteratif mengisi semuanya, sedangkan rekursif + memo bisa hanya menghitung sebagian (kolom "State memo dihitung"). Jika kompleksitas waktu O(n × m), nilai ini relatif stabil saat n bertambah; garis yang datar adalah indikasi empiris, bukan bukti matematis. Contoh hasil pengukuran lama (permutasi acak, seed 42, 10 pengulangan): dari n = 100 ke 2.000 jumlah state naik 400×, sedangkan waktu per state tetap ±1,8–2,5 ns (iteratif) dan ±5,3–6,4 ns (rekursif). Ulangi di perangkat Anda sebelum mengutip angka ini.

**Rasio rek/it** = waktu median rekursif ÷ waktu median iteratif pada n yang sama; tidak dihitung bila salah satu waktu di bawah resolusi timer. Titik yang di bawah resolusi timer tidak digambar sebagai 0.

### 20.6 File tambahan di luar struktur bagian 6

`templates/partials.html` (form populasi bersama), `templates/dataset.html`, `templates/dp.html`, `templates/performance.html`, `static/js/analysis.js`, `static/js/dp.js`, `internal/lcs/baseline.go` (pembanding acak), `internal/benchmark/benchmark_test.go`, `internal/handler/handler_test.go`. Chart.js 4.6.3 (MIT) disertakan di `static/vendor/` sehingga website berjalan tanpa internet.
