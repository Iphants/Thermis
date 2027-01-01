# Playbook `umum-jasa` v2.0 — Ringkasan

**Status:** draf kerja 1 Januari 2027. Bukan nasihat hukum.

Playbook default sekarang **19 aturan** untuk perjanjian jasa/pengadaan umum — bukan khusus kurir. Tiap aturan punya `sifat`:

- `wajib_hukum` — ada dasar hukum yang perlu dipatuhi (mis. UU PDP).
- `preferensi_kantor` — kebijakan/posisi negosiasi kantor, bukan kewajiban UU.

## Daftar aturan

| ID | Topik | Mode | Severity | Sifat |
|---|---|---|---|---|
| PB-01 | Pembayaran | deterministic_days | high | preferensi_kantor |
| PB-02 | Denda Keterlambatan | deterministic_percent | medium | preferensi_kantor |
| PB-03 | Batas Tanggung Jawab | llm | high | preferensi_kantor |
| PB-04 | Perpanjangan Otomatis | deterministic_months | medium | preferensi_kantor |
| PB-05 | Pemberitahuan Terminasi | deterministic_days | medium | preferensi_kantor |
| PB-06 | Hukum yang Berlaku | llm | high | preferensi_kantor |
| PB-07 | Perlindungan Data Pribadi | llm | high | wajib_hukum |
| PB-08 | Hak Kekayaan Intelektual | llm | medium | preferensi_kantor |
| PB-09 | Keadaan Kahar (Force Majeure) | deterministic_days | low | preferensi_kantor |
| PB-10 | Tanggal Berlaku | deterministic_date | low | preferensi_kantor |
| PB-11 | Ruang Lingkup dan Perubahan Pekerjaan | llm | high | preferensi_kantor |
| PB-12 | Legalitas dan Kewenangan Para Pihak | llm | high | wajib_hukum |
| PB-13 | Kerahasiaan | llm | medium | preferensi_kantor |
| PB-14 | Pajak dan Pemotongan | llm | medium | preferensi_kantor |
| PB-15 | Indemnitas dan Tuntutan Pihak Ketiga | llm | high | preferensi_kantor |
| PB-16 | Hak Audit dan Pemeriksaan | llm | medium | preferensi_kantor |
| PB-17 | Subkontrak dan Pengalihan | llm | medium | preferensi_kantor |
| PB-18 | Penyelesaian Sengketa | llm | medium | preferensi_kantor |
| PB-19 | Wanprestasi dan Masa Perbaikan | llm | medium | preferensi_kantor |

## Varian posisi kantor (PB-01)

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
- Kosong/tidak dikenal → aturan dasar (max 30 hari kalender) untuk kompatibilitas.

Untuk upload multipart `.docx`, kirim field `posisi_kantor`; untuk Google Docs URL/teks, taruh di body JSON. Untuk semua pemanggilan, `playbook_id` opsional (default `umum-jasa`).

## Perilaku baru untuk klausul ambigu

Kalau keyword aturan deterministik cocok tetapi angka/persen/tanggal tidak ditemukan (mis. "pembayaran segera", "pemberitahuan yang wajar"), engine sekarang mengeluarkan saran `uncertain=true` dengan source `deterministic_gap` dan alasan "Perlu verifikasi manual". Jadi klausul ambigu tidak lagi hilang tanpa jejak. Auto-renewal juga mengenali sinonim seperti "diperbarui dengan sendirinya".

## Field baru di JSON aturan

- `sifat` — `wajib_hukum` / `preferensi_kantor`.
- `dasar_hukum` — array string rujukan; **harus diverifikasi legal officer sebelum diklaim**.
- `day_basis` — `kalender` / `kerja` untuk aturan hari.
- `varian_posisi` — override threshold/deskripsi/usulan per posisi (dipakai PB-01).

## Batas yang masih terbuka

- Engine menilai pasal yang ada; klausul yang tidak ada (missing clause) belum terdeteksi.
- Baru PB-01 yang punya varian posisi.
- Semua contoh di `dummy v0` adalah warisan playbook v1 (10 aturan). Acuan uji sekarang `simulasi_v1/`.
