# Playbook `umum-jasa` v2.3 — Ringkasan

**Status:** draf kerja 1 Januari 2027. Bukan nasihat hukum.

Playbook default sekarang **19 aturan** untuk perjanjian jasa/pengadaan umum — bukan khusus kurir. Tiap aturan punya `sifat`:

- `wajib_hukum` — ada dasar hukum yang perlu dipatuhi (mis. UU PDP).
- `preferensi_kantor` — kebijakan/posisi negosiasi kantor, bukan kewajiban UU.

Semua 19 aturan kini punya rujukan `dasar_hukum` awal; hanya PB-07 dan PB-12 yang berstatus `wajib_hukum`, sisanya preferensi/standar netral dengan rujukan pendukung. Daftar lengkap ada di `DASAR_HUKUM_DAN_CONTOH_KLAUSUL_v1.md`; semua rujukan belum diverifikasi legal officer.

## Daftar aturan

| ID | Topik | Mode | Severity | Sifat | wajib_ada |
|---|---|---|---|---|---:|
| PB-01 | Pembayaran | deterministic_days | high | preferensi_kantor | ya |
| PB-02 | Denda Keterlambatan | deterministic_percent | medium | preferensi_kantor | - |
| PB-03 | Batas Tanggung Jawab | llm | high | preferensi_kantor | - |
| PB-04 | Perpanjangan Otomatis | deterministic_months | medium | preferensi_kantor | - |
| PB-05 | Pemberitahuan Terminasi | deterministic_days | medium | preferensi_kantor | - |
| PB-06 | Hukum yang Berlaku | llm | high | preferensi_kantor | ya |
| PB-07 | Perlindungan Data Pribadi | llm | high | wajib_hukum | - |
| PB-08 | Hak Kekayaan Intelektual | llm | medium | preferensi_kantor | - |
| PB-09 | Keadaan Kahar (Force Majeure) | deterministic_days | low | preferensi_kantor | - |
| PB-10 | Tanggal Berlaku | deterministic_date | low | preferensi_kantor | ya |
| PB-11 | Ruang Lingkup dan Perubahan Pekerjaan | llm | high | preferensi_kantor | ya |
| PB-12 | Legalitas dan Kewenangan Para Pihak | llm | high | wajib_hukum | ya |
| PB-13 | Kerahasiaan | llm | medium | preferensi_kantor | - |
| PB-14 | Pajak dan Pemotongan | llm | medium | preferensi_kantor | - |
| PB-15 | Indemnitas dan Tuntutan Pihak Ketiga | llm | high | preferensi_kantor | - |
| PB-16 | Hak Audit dan Pemeriksaan | llm | medium | preferensi_kantor | - |
| PB-17 | Subkontrak dan Pengalihan | llm | medium | preferensi_kantor | - |
| PB-18 | Penyelesaian Sengketa | llm | medium | preferensi_kantor | - |
| PB-19 | Wanprestasi dan Masa Perbaikan | llm | medium | preferensi_kantor | - |

## Varian posisi kantor

Gabungkan ke request review:

```json
{
  "filename": "kontrak.docx",
  "text": "...",
  "playbook_id": "umum-jasa",
  "posisi_kantor": "pembayar"
}
```

Nilai `posisi_kantor`:

- `pembayar` — kantor pihak yang ditagih. Preferensi PB-01: waktu pembayaran **minimal 30 Hari Kerja** (Senin–Jumat, di luar libur nasional) setelah invoice lengkap. Diksi "30 hari kalender" ditandai `uncertain` karena dasarnya lebih pendek.
- `penerima_pembayaran` — kantor pihak yang menagih. Preferensi PB-01: jatuh tempo **maksimal 30 hari kalender termasuk hari libur**, dihitung sejak invoice diterbitkan. Diksi "30 hari kerja" ditandai `uncertain`.
- Kosong/tidak dikenal → aturan dasar/standar netral.

Untuk upload multipart `.docx`, kirim field `posisi_kantor`; untuk Google Docs URL/teks, taruh di body JSON. Untuk semua pemanggilan, `playbook_id` opsional (default `umum-jasa`).

Varian posisi saat ini:

| Rule | `pembayar` (kantor ditagih) | `penerima_pembayaran` (kantor menagih) |
|---|---|---|
| PB-01 Pembayaran | minimal 30 Hari Kerja | maksimal 30 hari kalender |
| PB-08 HKI | hasil khusus milik Pengguna Jasa | HKI tetap milik Penyedia; Pengguna Jasa dapat lisensi |
| PB-15 Indemnitas | Penyedia yang mengganti kerugian kantor | Pengguna Jasa yang mengganti kerugian kantor |
| PB-16 Audit | hak audit kantor luas; pembatasan tidak wajar = pelanggaran | audit harus wajar; audit tanpa batas = pelanggaran |
| PB-17 Subkontrak | subkontrak butuh persetujuan tertulis kantor | subkontrak non-inti boleh asal tetap bertanggung jawab |

Aturan lain memakai standar netral/satu arah.

## Perilaku untuk klausul ambigu

Kalau keyword aturan deterministik cocok tetapi angka/persen/tanggal tidak ditemukan (mis. "pembayaran segera", "pemberitahuan yang wajar"), engine mengeluarkan saran `uncertain=true` dengan source `deterministic_gap` dan alasan "Perlu verifikasi manual". Auto-renewal juga mengenali sinonim seperti "diperbarui dengan sendirinya".

## Temuan kelengkapan (missing clause)

Aturan dengan `wajib_ada: true` — saat ini PB-01, PB-06, PB-10, PB-11, PB-12 — dicek keberadaannya di seluruh kontrak. Jika tidak ada satu pun keyword-nya yang cocok, engine mengeluarkan saran:

- `source: "missing_clause"`, `clause_id: "kontrak"`, `quote: ""`, `uncertain: true`;
- `reason` diawali "Temuan kelengkapan: klausul wajib ... tidak ditemukan";
- `proposed_text` = usulan klausul dari playbook.

Ini temuan tingkat dokumen, bukan penggantian teks. Menerima saran ini belum menyisipkan klausul ke `.docx`; UI perlu memperlakukannya sebagai temuan checklist.

## Field baru di JSON aturan

- `sifat` — `wajib_hukum` / `preferensi_kantor`.
- `dasar_hukum` — array string rujukan; **harus diverifikasi legal officer sebelum diklaim**.
- `day_basis` — `kalender` / `kerja` untuk aturan hari.
- `varian_posisi` — override threshold/deskripsi/usulan per posisi.
- `wajib_ada` — kalau true, ketidakadaan klausul dilaporkan sebagai `missing_clause`.

## Batas yang masih terbuka

- Missing clause baru untuk 5 aturan `wajib_ada`; aturan kondisional seperti PDP tidak diwajibkan hadir.
- Varian posisi baru untuk PB-01, PB-08, PB-15, PB-16, PB-17.
- `missing_clause` belum mengubah `.docx` saat diterima.
- Semua contoh di `dummy v0` adalah warisan playbook v1 (10 aturan). Acuan uji sekarang `simulasi_v1/` (11 skenario).
