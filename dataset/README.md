# Dataset

- **Sumber:** [FIFA Player Stats Database – Kaggle (bryanb)](https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database/data?select=FIFA23_official_data.csv)
- **Edisi:** FIFA 23 saja. Jangan campurkan file FIFA 17–22.
- **File sumber:** `raw/FIFA23_official_data.csv`, tidak boleh diedit manual.
- **`processed/`:** tempat file hasil preprocessing, jika nanti diperlukan. Jangan menimpa file sumber.

Hasil loader terhadap file di repository (dihitung ulang setiap server dijalankan):

| Pemeriksaan | Hasil |
|---|---:|
| Baris pemain dibaca | 17.660 |
| Pemain valid | 17.660 |
| ID unik | 17.660 |
| Baris ditolak | 0 |
| Kolom | 29 |
| Overall | 43–91 |
| Potential | 42–95 |
| BOM UTF-8 | tidak ada |

Catatan kolom: `Position` berbentuk `<span class="pos pos28">SUB`. Loader mengambil teks setelah tanda `>` terakhir (`SUB`). Nilai `nan` pada `Club`/`Position` dianggap kosong. Nilai posisi pada file ini adalah posisi di skuad (`SUB` = cadangan, `RES` = reserve, `LCB`, `ST`, dst.), bukan posisi natural pemain.

## Keterbatasan pemakaian dalam analisis

- **Nilai seri (tie).** Overall dan Potential berupa bilangan bulat, sehingga banyak pemain bernilai sama. Urutan di dalam kelompok seri ditentukan tie-breaker **Player ID menaik**. Aturan ini deterministik tetapi tidak bermakna sepak bola; halaman Analisis menampilkan uji sensitivitas dengan Player ID menurun sebagai pembanding terpisah.
- **Sampling.** Mode sampel mengambil N pemain secara acak dengan seed (Fisher–Yates parsial) setelah filter, tanpa melihat Overall/Potential. Satu seed hanya mewakili satu kemungkinan sampel; hasil untuk seed lain dapat sedikit berbeda.
- **Filter** (posisi, klub, usia) diterapkan sekali sebelum ranking dibuat, sehingga kedua ranking selalu berisi himpunan Player ID yang sama (Same Population).
- **Posisi** adalah posisi di skuad pada file ini (lihat catatan kolom), bukan posisi natural, sehingga filter posisi `SUB`/`RES` berisi pemain dari berbagai posisi.
- **Ukuran.** Seluruh 17.660 pemain membutuhkan tabel DP 4 × (N+1)² byte ≈ 1,25 GB per algoritma; server lokal default membatasi populasi 5.000 dan versi GitHub Pages 3.000.
