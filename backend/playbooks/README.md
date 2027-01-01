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
- `llm`: dinilai Gemini berdasarkan `description` + `proposed_template`.

## Memilih playbook saat review

- `POST /api/review` (multipart): field form `playbook_id`, atau query `?playbook_id=...`.
- `POST /api/review/text`: body JSON: `{"filename":"...","text":"...","playbook_id":"sewa-gedung-v1"}`.
- `POST /api/review/gdocs-url`: body JSON: `{"url":"...","playbook_id":"sewa-gedung-v1"}`.
- Tanpa `playbook_id`, dipakai `DEFAULT_PLAYBOOK_ID` (default: playbook utama).

Daftar playbook: `GET /api/playbooks`.

## Hal yang perlu diingat

- Aturan `deterministic_*` masih single-perspective; varian "untung-kantor"
  (mis. penerima pembayaran vs pembayar) baru ada di bank klausul
  (`docs/playbook/BANK_KLAUSUL_v0.md`) dan belum dipilih otomatis oleh engine.
- Ubah `playbook.json`/file di folder ini, restart server. Tidak ada training model.
