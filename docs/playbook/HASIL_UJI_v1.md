# Hasil Uji Playbook Thermis v1

**Tanggal run final:** 1 Januari 2027  
**Model:** `gemini-3.1-flash-lite` (paid tier belum aktif; free tier, 15 request/menit)  
**Server:** lokal port 18080, playbook `umum-jasa` v2.0 (19 aturan)  
**Suite:** 9 kontrak sintetis `simulasi_v1/`  
**Sumber hasil mentah:** `simulasi_v1/hasil_uji_v1.json`

## Ringkasan

| Metrik | Hasil |
|---|---:|
| TP | 28 |
| FP | 0 |
| FN | 0 |
| Recall (semua `harus_muncul`) | 100% |
| Presisi | 100% |
| Panggilan LLM | 27 |
| Error streaming | 0 |
| Fallback "LLM tidak merespons" | 0 |
| Rule PB-01..PB-19 yang terwakili | 19/19 |

**Catatan:** angka 100% ini hanya untuk suite sintetis kecil ini, satu kali run final yang bersih. Jangan diklaim sebagai akurasi umum di proposal.

## Hasil per skenario

| Kode | Posisi kantor | Harus muncul | Muncul | TP | FP | FN | Panggilan LLM | Uncertain | Durasi |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| S01_jasa_ti_pelanggaran | pembayar | 7 | 7 | 7 | 0 | 0 | 5 | 1 | 3.14 s |
| S02_konsultan_patuh_semua | pembayar | 0 | 0 | 0 | 0 | 0 | 14 | 0 | 10.22 s |
| S03_kebersihan_deterministik | netral | 6 | 6 | 6 | 0 | 0 | 0 | 1 | 0.04 s |
| S04_agen_pemasaran | pembayar | 4 | 4 | 4 | 0 | 0 | 4 | 0 | 2.54 s |
| S05_event_organizer | pembayar | 4 | 4 | 4 | 0 | 0 | 4 | 0 | 2.99 s |
| S06_penerima_pembayaran_patuh | penerima pembayaran | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0.02 s |
| S07_penerima_salah_basis | penerima pembayaran | 1 | 1 | 1 | 0 | 0 | 0 | 1 | 0.01 s |
| S08_pembayar_30_hari_kerja | pembayar | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0.01 s |
| S09_ambiguitas_lunak | netral | 6 | 6 | 6 | 0 | 0 | 0 | 5 | 0.02 s |

- S07 `uncertain=true` karena klausul memakai **hari kerja** padahal kantor adalah penerima pembayaran (preferensinya hari kalender). S08 memakai kalimat yang sama tetapi posisi kantor pembayar → lolos. Ini menguji varian posisi PB-01.
- S09 sekarang tertangkap seluruhnya: 5 saran `uncertain` dari jalur `deterministic_gap` + 1 pelanggaran PB-04 dari sinonim "diperbarui dengan sendirinya".

## Yang diperbaiki karena tes (bukan cuma lulus di atas kertas)

1. **PB-06 false positive** — versi prompt awal menandai klausul "hukum Indonesia + Pengadilan Negeri" sebagai pelanggaran PB-06. Prompt dipertegas: hanya menilai lingkup aturan; forum sengketa bukan cakupan PB-06. Diuji lewat S02 Pasal 8 (sekarang bersih).
2. **PB-12 terlalu luas** — deskripsi awal meminta identitas para pihak di dalam klausul kewenangan sehingga S02 ditandai. Deskripsi dipersempit ke kewenangan penanda tangan; S02 bersih.
3. **PB-18 vs template** — contoh kalimat lama mewajibkan musyawarah, membuat pasal yang langsung ke Pengadilan Negeri dianggap kurang. Preferensi diselaraskan: forum Indonesia yang jelas itu patuh; musyawarah tidak diwajibkan aturan. S05 (arbitrase Singapura) tetap tertangkap.
4. **Tabrakan keyword** — PB-01 tidak lagi memakai `hari kerja`/`hari kalender` saja; PB-02 tidak lagi memakai `keterlambatan`/`terlambat` saja; PB-05 tidak lagi memakai `pemberitahuan tertulis`/`mengakhiri perjanjian` saja; PB-07 tidak lagi memakai `kerahasiaan`; PB-10 tidak lagi memakai `tanggal`/`jangka waktu`; PB-12 tidak lagi memakai `para pihak`/`diwakili`.
5. **Klausul ambigu tanpa angka** — dulu didiamkan. Sekarang, jika keyword cocok tetapi angka/persen/tanggal terukur tidak ditemukan, engine mengeluarkan saran `uncertain=true` dengan source `deterministic_gap` dan alasan "Perlu verifikasi manual". Ditambah sinonim auto-renewal (PB-04) seperti "diperbarui dengan sendirinya".
6. **Varian posisi PB-01** — `pembayar` (30 Hari Kerja) vs `penerima_pembayaran` (30 hari kalender), termasuk `day_basis`; S07 vs S08 adalah A/B untuk ini. Aturan `HitungBatas` dan prompt ikut membawa `sifat`/`dasar_hukum`/`posisi_kantor`.

## Yang masih kurang / belum boleh diklaim

- **Klausul yang tidak ada** (missing clause) belum terdeteksi. Contoh: kontrak tanpa pasal PDP sama sekali tidak memberi temuan PDP.
- **Posisi kantor** baru diterapkan pada PB-01. Aturan lain belum punya varian posisi.
- **Uji stabilitas** antar-run belum dilakukan; ini satu run bersih.
- **Sampel kecil** (9 kontrak sintetis). Recall 100% bukan klaim akurasi umum.
- **Free tier**: tanpa jeda, panggilan ke-16 dalam semenit menghasilkan 429 dan backend menulis saran fallback "Perlu cek manual (LLM tidak merespons)". Run yang mengandung fallback tidak valid; ulangi setelah reset. Untuk demo, paid tier sangat disarankan.
- `dasar_hukum` untuk wajib_hukum masih rujukan awal; role 3 harus verifikasi kutipan pasalnya sebelum ditulis di proposal.

## Rekomendasi sebelum submit

1. Aktifkan paid tier (kuota + klaim privasi).
2. Jalankan ulang suite ini setelah semua perubahan final; simpan `hasil_uji_v1.json`.
3. Jangan menambah aturan baru setelah suite dianggap final tanpa update kunci + run ulang.
4. Tulis keterbatasan di proposal secara jujur; jangan mengutip "100%" tanpa konteks 9 kontrak sintetis.
