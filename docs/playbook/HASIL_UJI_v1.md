# Hasil Uji Playbook Thermis v1

**Tanggal run valid terakhir:** 1 Januari 2027 — **2 run v2.1** (17.16–17.24 dan 17.24–17.28 WIB) + **1 run v2.2** setelah semua aturan diberi `dasar_hukum` (18.01–18.04 WIB).  
**Model:** `gemini-3.1-flash-lite` (paid tier belum aktif; free tier, 15 request/menit)  
**Server:** lokal port 18080, playbook `umum-jasa` v2.2 (19 aturan) untuk run valid terakhir. v2.3 belum diuji ulang di dev suite — lihat catatan kuota di bawah.  
**Suite:** 11 kontrak sintetis `simulasi_v1/`  
**Sumber hasil mentah:** `simulasi_v1/hasil_uji_v1.json`

## Ringkasan

| Metrik | Hasil |
|---|---:|
| TP | 72 |
| FP | 0 |
| FN | 0 |
| Recall (semua `harus_muncul`) | 100% |
| Presisi | 100% |
| Panggilan LLM | 35 |
| Error streaming | 0 |
| Fallback "LLM tidak merespons" | 0 |
| Rule PB-01..PB-19 yang terwakili | 19/19 |
| Saran `missing_clause` | 37 |
| Saran LLM | 20 |
| Saran deterministik | 10 |
| Saran `deterministic_gap` (ambiguous) | 5 |

**Catatan:** TP 72 berasal dari 11 kontrak sintetis. Dua run v2.1 berturut-turut dan run v2.2 setelah penambahan rujukan hukum semuanya menghasilkan set `rule_id` yang identik untuk setiap skenario (TP=72, FP=0, FN=0, 35 panggilan LLM, 0 fallback). Angka ini bukan klaim akurasi umum di proposal.

**Penting — status v2.3:** setelah holdout pertama menemukan kelemahan generalisasi, playbook diubah ke v2.3 (sinonim keyword, klarifikasi cakupan aturan, toleransi jawaban LLM berupa array). Perubahan itu sudah diuji pada holdout v1 (setelah perbaikan) dan holdout v2 yang baru, dengan hasil bersih. **Dev suite v2.3 belum bisa dijalankan ulang dengan hasil valid**: kuota harian Free Tier (500 request/model/hari) habis; dua percobaan pada 18.26 dan 18.30 menghasilkan fallback `LLM tidak merespons` dan tidak dipakai. `hasil_uji_v1.json` di repo adalah hasil valid terakhir v2.2. Jalankan ulang dev suite setelah kuota reset atau paid tier aktif.

## Hasil per skenario

| Kode | Posisi kantor | Harus muncul | Muncul | TP | FP | FN | Panggilan LLM | Uncertain | Durasi |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| S01_jasa_ti_pelanggaran | pembayar | 9 | 9 | 9 | 0 | 0 | 5 | 3 | 3.88 s |
| S02_konsultan_patuh_semua | pembayar | 0 | 0 | 0 | 0 | 0 | 14 | 0 | 9.44 s |
| S03_kebersihan_deterministik | netral | 9 | 9 | 9 | 0 | 0 | 0 | 4 | 0.03 s |
| S04_agen_pemasaran | netral | 8 | 8 | 8 | 0 | 0 | 4 | 4 | 3.60 s |
| S05_event_organizer | pembayar | 8 | 8 | 8 | 0 | 0 | 4 | 4 | 2.65 s |
| S06_penerima_pembayaran_patuh | penerima pembayaran | 3 | 3 | 3 | 0 | 0 | 0 | 3 | 0.00 s |
| S07_penerima_salah_basis | penerima pembayaran | 5 | 5 | 5 | 0 | 0 | 0 | 5 | 0.02 s |
| S08_pembayar_30_hari_kerja | pembayar | 4 | 4 | 4 | 0 | 0 | 0 | 4 | 0.02 s |
| S09_ambiguitas_lunak | netral | 9 | 9 | 9 | 0 | 0 | 0 | 8 | 0.02 s |
| S10_penerima_konflik_kepentingan | penerima pembayaran | 9 | 9 | 9 | 0 | 0 | 4 | 5 | 2.75 s |
| S11_pembayar_varian | pembayar | 8 | 8 | 8 | 0 | 0 | 4 | 5 | 3.21 s |

Contoh isi temuan:

- S01: 7 temuan substantif + 2 temuan kelengkapan (PB-06, PB-10).
- S07: PB-01 `uncertain=true` karena klausul memakai **hari kerja** padahal kantor penerima pembayaran (preferensinya hari kalender).
- S08: kalimat sama, kantor pembayar → PB-01 lolos.
- S09: 5 klausul ambigu jadi `deterministic_gap` + PB-04 auto-renewal dari sinonim "diperbarui dengan sendirinya".
- S10: posisi penerima pembayaran → PB-08 (HKI), PB-15 (indemnitas), PB-16 (audit), PB-17 (subkontrak) ditandai; ditambah 5 temuan kelengkapan.
- S11: posisi pembayar → PB-08, PB-16, PB-17 ditandai; **PB-15 tidak muncul** karena klausul indemnitas justru menguntungkan kantor.

## Yang ditambal setelah laporan sebelumnya

1. **Missing clause / kelengkapan kontrak** — 5 aturan `wajib_ada` (PB-01, PB-06, PB-10, PB-11, PB-12) kini dicari keberadaannya. Kalau keyword-nya tidak ada di seluruh kontrak, engine mengeluarkan saran `source=missing_clause`, `clause_id=kontrak`, `quote=""`, `uncertain=true`.
2. **Varian posisi bertambah** — PB-08 (HKI, penerima), PB-15 (indemnitas, dua arah), PB-16 (audit, dua arah), PB-17 (subkontrak, penerima) di samping PB-01.
3. **Uji baru S10/S11** — menguji varian penerima dan pembayar; S11 juga menguji bahwa indemnitas yang menguntungkan kantor tidak ditandai.
4. **PB-16 varian pembayar** — awalnya menandai klausul audit wajar di S02; preferensi diperbaiki agar hak audit luas dianggap wajar, dan S02 diubah ke klausul audit yang sesuai preferensi pembayar. Diuji ulang → S02 bersih.
5. Semua perbaikan sebelumnya tetap: prompt scope (PB-06), PB-12 dipersempit, PB-18 diselaraskan, keyword collision dipersempit, `deterministic_gap`, sinonim auto-renewal.

## Yang masih kurang / belum boleh diklaim

- Missing clause baru untuk 5 aturan wajib; aturan kondisional (mis. PDP) tidak diwajibkan hadir.
- Varian posisi baru untuk 5 aturan (PB-01, PB-08, PB-15, PB-16, PB-17). Aturan lain standar netral.
- Saran `missing_clause` belum disisipkan ke `.docx` saat diterima; ia temuan tingkat kontrak (sentinel `clause_id=kontrak`). UI perlu menampilkannya.
- Uji stabilitas terbatas pada **3 run valid** (dua run v2.1 + satu run v2.2) dengan set rule identik; v2.3 belum diuji ulang di dev suite (lihat catatan kuota). Belum diuji dengan variasi temperatur/model atau sampel besar.
- **Free tier** 15 req/menit; run harus dijeda. 429 membuat fallback "LLM tidak merespons" (tidak valid). Paid tier tetap disarankan untuk demo + klaim privasi.
- `dasar_hukum` sudah terisi untuk 19 aturan tetapi semuanya rujukan awal yang belum diverifikasi; role 3 harus cek kutipan pasalnya. Hanya PB-07 dan PB-12 berstatus `wajib_hukum`.

## Rekomendasi sebelum submit

1. Aktifkan paid tier (kuota + klaim privasi).
2. Jalankan ulang suite setelah perubahan final; simpan `hasil_uji_v1.json`.
3. Jangan tambah aturan/varian tanpa update kunci + run ulang.
4. Tulis keterbatasan di proposal; jangan kutip "100%" tanpa konteks 11 kontrak sintetis.
