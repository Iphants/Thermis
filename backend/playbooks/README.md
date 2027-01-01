# Playbook kustom Thermis

Folder ini berisi playbook tambahan (`*.json`). Playbook default tetap
`backend/playbook.json` (`id: umum-jasa`). Semua playbook yang valid di folder ini
akan didaftarkan lewat `GET /api/playbooks` dan bisa dipilih saat review.

## Bentuk file

```json
{
  "id": "sewa-gedung-v1",
  "title": "Perjanjian Sewa Menyewa Gedung",
  "description": "Playbook contoh untuk bisnis properti.",
  "version": "1.0",
  "rules": [
    {
      "rule_id": "SEWA-01",
      "topic": "Jangka Waktu Sewa",
      "mode": "deterministic_days",
      "keywords": ["jangka waktu", "masa sewa"],
      "max_days": 730,
      "severity": "medium",
      "sifat": "preferensi_kantor",
      "dasar_hukum": [],
      "description": "Masa sewa tidak boleh lebih dari 2 tahun tanpa persetujuan khusus.",
      "proposed_template": "Masa sewa adalah 24 (dua puluh empat) bulan sejak tanggal serah terima."
    }
  ]
}
```

Format lama (array aturan saja) tetap didukung; `id` dan `title` diambil dari nama file.

## Mode aturan

- `deterministic_days`: `max_days` atau `min_days`.
- `deterministic_percent`: `max_percent`.
- `deterministic_months`: `max_months: 0` untuk mendeteksi perpanjangan otomatis.
- `deterministic_date`: urutan tanggal terbalik.
- `llm`: dinilai Gemini berdasarkan `description` + `proposed_template` (+ `sifat`/`dasar_hukum` bila ada).

Field opsional yang dibaca engine:

- `sifat`: `wajib_hukum` atau `preferensi_kantor` — memengaruhi cara LLM menjelaskan alasan.
- `dasar_hukum`: array string rujukan; isi hanya setelah diverifikasi.
- `day_basis`: `kalender` atau `kerja`. Kalau diisi, engine menandai `uncertain=true` bila
  klausul memakai basis hari yang berbeda dari preferensi.
- `varian_posisi`: map posisi (`pembayar` / `penerima_pembayaran`) ke override
  `max_days`/`min_days`/`max_percent`/`max_months`/`day_basis`/`severity`/`description`/`proposed_template`.
  Contoh lengkap ada di PB-01 pada `backend/playbook.json`.

## Memilih playbook saat review

- `POST /api/review` (multipart): field form `playbook_id` dan `posisi_kantor`.
- `POST /api/review/text`: body JSON: `{"filename":"...","text":"...","playbook_id":"sewa-gedung-v1","posisi_kantor":"pembayar"}`.
- `POST /api/review/gdocs-url`: body JSON: `{"url":"...","playbook_id":"sewa-gedung-v1","posisi_kantor":"pembayar"}`.
- Tanpa `playbook_id`, dipakai `DEFAULT_PLAYBOOK_ID` (default: playbook utama).
- `posisi_kantor`: `pembayar` (kantor ditagih), `penerima_pembayaran` (kantor menagih), atau kosong = aturan dasar.

Daftar playbook: `GET /api/playbooks`.

## Hal yang perlu diingat

- Varian posisi baru ada untuk PB-01. Aturan lain masih satu arah.
- Engine menilai pasal yang ada; klausul yang tidak ada (missing clause) belum terdeteksi.
- Ubah `playbook.json`/file di folder ini, restart server. Tidak ada training model.
