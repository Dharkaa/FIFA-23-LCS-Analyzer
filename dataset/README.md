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
