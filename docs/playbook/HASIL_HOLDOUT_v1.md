# Hasil Uji Overfitting: Dev Suite vs Holdout

**Tanggal:** 1 Januari 2027  
**Model:** `gemini-3.1-flash-lite`, free tier (15 req/menit; kuota harian 500 req/model)  
**Playbook saat holdout:** v2.2 → setelah perbaikan v2.3

## Kenapa perlu holdout

Suite `simulasi_v1` adalah **dev set**: 11 skenario itu dipakai untuk menemukan bug lalu kami perbaiki
(PB-06, PB-12, PB-18, keyword collision, missing clause, dan seterusnya). Skor 100% di sana
**bukan bukti bebas overfitting**. Karena itu dibuat dua holdout terpisah:

- `holdout_v1/` — 5 kontrak baru, dibuat terpisah dari `simulasi_v1`.
- `holdout_v2/` — 4 kontrak baru lagi, dibuat setelah perbaikan holdout v1 dan dijalankan sekali.

Skor holdout hanya menghitung saran substantif; `missing_clause` dicatat terpisah (tidak discore).
Alasannya: rule_id yang sama bisa muncul sebagai missing karena parafrase tidak cocok keyword,
padahal klausulnya ada.

## Holdout v1 — run pertama (sebelum perbaikan)

| | |
|---|---:|
| TP | 13 |
| FP | 9 |
| FN | 2 |
| Presisi | 59,1% |
| Recall | 86,7% |

**Artinya: v2.2 memang belum general.** Kegagalannya bukan satu-dua typo:

- FP PB-12: model mengira harus ada surat kuasa padahal anggaran dasar sudah cukup.
- FP PB-13: klausul 2 tahun dianggap kurang dari template 3 tahun.
- FP PB-16: audit dengan notice 5 hari dianggap kurang dari 7 hari.
- FP PB-11: ruang lingkup jelas tapi tanpa klausul perubahan dianggap kurang.
- FP PB-06: kata "arbitrase" pada klausul forum memicu aturan governing law.
- FP PB-14: "harga sudah termasuk PPN" dianggap pelanggaran karena template menulis "belum termasuk".
- FP PB-03: klausul indemnitas ikut dinilai aturan batas tanggung jawab.
- FN PB-01: "dilunasi" tidak dikenali sebagai kata kunci pembayaran.
- FN PB-04: "diperbaharui otomatis" (tanpa "secara") tidak dikenali.

## Perbaikan generalisasi (v2.3)

- Keyword PB-01 ditambah frasa pembayaran yang lebih umum; PB-04 menambah varian "diperbaharui otomatis".
- Keyword PB-06 dirapikan: "arbitrase" dihapus (forum bukan governing law); "diatur berdasarkan hukum"/"tunduk pada hukum" dikenali.
- Deskripsi diperjelas: PB-12 (salah satu dasar kewenangan cukup), PB-13 (2 tahun wajar, cukup pengecualian publik), PB-16 (notice 5–7 hari wajar), PB-11 (scope jelas tanpa klausul perubahan tetap patuh), PB-14 (sudah/belum termasuk PPN sama-sama boleh), PB-03 (indemnitas dinilai PB-15).
- Prompt: jika pasal di luar cakupan aturan → `violated=false, uncertain=false` (tidak membuat saran).
- Parser LLM menerima jawaban objek yang dibungkus array (`[{...}]`) — sebelumnya dianggap gagal dan jadi fallback.
- Template PB-13 2 tahun dan PB-14 netral (tidak memaksa "belum termasuk PPN").

## Hasil setelah perbaikan

**Holdout v1 (sekarang sudah ikut dituning, jadi statusnya dev):**

| | |
|---|---:|
| TP | 15 |
| FP | 0 |
| FN | 0 |

**Holdout v2 — fresh, belum pernah dipakai tuning:**

| Kode | Posisi | Harus muncul | Muncul | TP | FP | FN |
|---|---|---:|---:|---:|---:|---:|
| G01_pengelolaan_parkir | pembayar | 0 | 0 | 0 | 0 | 0 |
| G02_penulisan_konten | penerima pembayaran | 6 | 6 | 6 | 0 | 0 |
| G03_perawatan_ac | netral | 7 | 7 | 7 | 0 | 0 |
| G04_pengelolaan_arsip | pembayar | 6 | 6 | 6 | 0 | 0 |
| **Total** | | **19** | **19** | **19** | **0** | **0** |

19 panggilan LLM, 0 error, 0 fallback. Holdout v2 mencakup posisi pembayar,
penerima pembayaran, dan netral, termasuk baseline bersih G01 dan kontrol negatif
PB-16 pada G04.

## Status jujur

- Hasil `simulasi_v1` (TP 72) adalah skor dev pada playbook v2.2 — bukan bukti generalisasi.
- Holdout v1 pertama menjadi bukti bahwa v2.2 **memang overfit terhadap kalimat dev**.
- Setelah perbaikan, holdout v1 dan holdout v2 bersih; holdout v2 adalah bukti generalisasi terkuat yang kita punya.
- **Belum cukup untuk klaim "tidak overfitting" mutlak**: sampel cuma 11 dev + 5 holdout v1 + 4 holdout v2, satu model, satu run per holdout. Tidak ada jaminan untuk kontrak di luar distribusi ini.
- **Dev suite v2.3 belum bisa dijalankan ulang** karena kuota harian free tier habis (500 request/model/hari). Dua percobaan ulang menghasilkan fallback 429 dan tidak dipakai. `hasil_uji_v1.json` di repo adalah hasil valid terakhir v2.2. Setelah kuota reset/paid tier, jalankan ulang dev suite.

## File

- `holdout_v1/kunci_holdout_v1.json`, `holdout_v1/hasil_holdout_v1.json`
- `holdout_v2/kunci_holdout_v2.json`, `holdout_v2/hasil_holdout_v2.json`
- Generator: `generate_holdout_v1.py`, `generate_holdout_v2.py`
- Runner: `qa_holdout_v1.py`, `qa_holdout_v2.py`

Catatan operasional: kemerosotan hasil pada percobaan 18.26/18.30 BUKAN kegagalan model — semuanya error 429 kuota harian. Jangan memakai run yang ada fallback "LLM tidak merespons" sebagai skor.
