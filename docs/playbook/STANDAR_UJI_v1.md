# Standar Uji Playbook Thermis v1

**Tanggal:** 1 Januari 2027  
**Objek uji:** playbook `umum-jasa` v2.0 (19 aturan) + engine backend  
**Tujuan:** mengukur apakah logika playbook menangkap klausul yang merugikan kantor dan tidak menghukum klausul yang sudah patuh.

Ini uji logika pada data sintetis. Bukan klaim akurasi umum untuk semua kontrak.

## 1. Data uji

- Suite: `docs/playbook/simulasi_v1/` — **9 kontrak fiktif**, 1 skenario per file.
- Kunci: `simulasi_v1/kunci_simulasi_v1.json`.
- Sumber dokumen: generator `generate_simulasi_v1.py`; tidak ada data pribadi nyata.
- Cakupan: semua **19 rule_id** PB-01..PB-19 muncul minimal sekali sebagai label positif.
- S09 menguji klausul ambigu lunak: labelnya adalah **harus muncul sebagai saran `uncertain`**, bukan pelanggaran final.

Setiap skenario punya:

| Field | Arti |
|---|---|
| `posisi_kantor` | `pembayar` (kantor ditagih), `penerima_pembayaran` (kantor menagih), atau kosong = aturan dasar |
| `harus_muncul` | Rule yang wajib muncul minimal sebagai saran (boleh `uncertain=true` untuk kasus ambigu/basis) |
| `tidak_boleh_muncul` | Rule yang tidak boleh muncul |
| `perlu_verifikasi` | Selalu diisi manusia; belum ada di kunci v1 |

## 2. Tingkatan uji

1. **Unit test Go** — `go test ./...`:
   - aturan deterministik (hari, persen, bulan, tanggal),
   - redaksi/restore nama dan email ke LLM,
   - fallback jujur saat LLM mengembalikan non-JSON,
   - pemilihan playbook lewat API,
   - varian posisi PB-01 (hari kerja vs hari kalender).
2. **Uji integrasi server + Gemini** — `qa_gemini_v1.py`:
   - upload `.docx` multipart ke `POST /api/review`,
   - mengirim `playbook_id=umum-jasa` dan `posisi_kantor` sesuai skenario,
   - membaca event NDJSON, menghitung saran + panggilan LLM,
   - jeda otomatis agar tidak melewati 15 request/menit (free tier).

## 3. Kriteria lulus

Berlaku untuk satu kali run bersih (tidak ada 429 / fallback "LLM tidak merespons"):

| Kriteria | Ambang |
|---|---|
| Recall aturan deterministik | **100%** dari `harus_muncul` |
| False alarm aturan deterministik | **0** |
| Recall aturan LLM | **≥ 80%** dari `harus_muncul` |
| Presisi temuan LLM | **≥ 80%** |
| Baseline patuh S02 (14 panggilan LLM) | **0 temuan** |
| Fallback error LLM | **0** |
| Uji posisi PB-01 | S07 harus flag, S08 harus bersih |
| Klausul ambigu tanpa angka (S09) | harus muncul sebagai `uncertain`, bukan hilang tanpa jejak |

`uncertain=true` dihitung sebagai "perlu verifikasi manusia", bukan pelanggaran pasti. Untuk metrik ini ia tetap dihitung sebagai saran yang muncul (benar-tidaknya dinilai dari `rule_id`).

## 4. Rumus

- `TP` = rule ada di `harus_muncul` dan muncul.
- `FN` = rule ada di `harus_muncul` tapi tidak muncul.
- `FP` = rule muncul padahal ada di `tidak_boleh_muncul`.
- `Recall = TP / (TP + FN)`; `Presisi = TP / (TP + FP)`.
- `S09_ambiguitas_lunak` dihitung di TP/FP/FN karena saran `uncertain` adalah luaran yang benar untuk klausul ambigu.

## 5. Cara menjalankan ulang

Di `backend/`, isi `.env` (Gemini key + model), lalu:

```powershell
go test ./...
go build -o ..\research\tools\thermis-test.exe ./cmd
```

Jalankan server lokal dengan env dari `.env` (minimal `PORT=18080`, `LLM_BASE_URL`, `LLM_MODEL`, `LLM_API_KEY`, `PLAYBOOK_PATH=playbook.json`, `PLAYBOOK_DIR=playbooks`), lalu:

```powershell
python docs\playbook\qa_gemini_v1.py --base-url http://127.0.0.1:18080
```

Hasil mentah ditulis ke `simulasi_v1/hasil_uji_v1.json`.

## 6. Aturan main saat menjalankan

- Jangan menjalankan dua uji LLM bersamaan.
- Kalau muncul 429, tunggu >60 detik lalu ulangi skenario dari awal; jangan memasukkan run yang penuh fallback ke hasil.
- Jangan menganggap `berhasil` kalau ada saran `reason` berisi "LLM tidak merespons" — itu kegagalan infrastruktur, bukan hasil model.
- Jangan mengubah `tidak_boleh_muncul` setelah melihat hasil. Kalau ekspektasi berubah, catat sebagai revisi kunci + alasannya.

## 7. Known gap yang tidak disamarkan

- Engine belum mendeteksi **klausul yang tidak ada sama sekali** (missing clause). Ia hanya menilai pasal yang ada.
- Varian posisi baru ada untuk PB-01; aturan lain baru satu arah.
- Uji ini 9 kontrak sintetis, satu model, satu run; belum representatif secara statistik.
- `dasar_hukum` baru rujukan awal; verifikasi pasal oleh role 3.
