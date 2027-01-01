# Standar Uji Playbook Thermis v1

**Tanggal:** 1 Januari 2027  
**Objek uji:** playbook `umum-jasa` v2.3 (19 aturan) + engine backend  
**Tujuan:** mengukur apakah logika playbook menangkap klausul yang merugikan kantor, tidak menghukum klausul yang patuh, dan melaporkan klausul wajib yang tidak ada.

Ini uji logika pada data sintetis. Bukan klaim akurasi umum untuk semua kontrak.

**Status validasi v2.3:** perubahan generalisasi setelah holdout diuji lewat `holdout_v1/` (setelah perbaikan) dan `holdout_v2/` yang fresh. Dev suite `simulasi_v1` valid terakhir dijalankan pada v2.2; v2.3 belum bisa dijalankan ulang karena kuota harian free tier habis. Lihat `HASIL_HOLDOUT_v1.md`.

## 1. Data uji

- Suite: `docs/playbook/simulasi_v1/` — **11 kontrak fiktif**, 1 skenario per file.
- Kunci: `simulasi_v1/kunci_simulasi_v1.json`; hasil mentah: `simulasi_v1/hasil_uji_v1.json`.
- Sumber dokumen: generator `generate_simulasi_v1.py`; tidak ada data pribadi nyata.
- Cakupan: semua **19 rule_id** PB-01..PB-19 muncul minimal sekali sebagai label positif di `harus_muncul`.
- Kunci dihitung dari generator: aturan `wajib_ada` yang keyword-nya tidak muncul di dokumen otomatis masuk `harus_muncul` sebagai temuan `missing_clause`.

Setiap skenario punya:

| Field | Arti |
|---|---|
| `posisi_kantor` | `pembayar` (kantor ditagih), `penerima_pembayaran` (kantor menagih), atau kosong = aturan dasar |
| `harus_muncul` | Rule yang wajib muncul minimal sebagai saran (boleh `uncertain=true` untuk kasus ambigu, kelengkapan, atau basis hari) |
| `tidak_boleh_muncul` | Rule yang tidak boleh muncul |
| `perlu_verifikasi` | Selalu diisi manusia; belum ada di kunci v1 |

## 2. Tingkatan uji

1. **Unit test Go** — `go test ./...`:
   - aturan deterministik (hari, persen, bulan, tanggal), termasuk varian posisi PB-01 dan `day_basis`;
   - gap ambigu (`deterministic_gap`) dan sinonim auto-renewal;
   - temuan kelengkapan (`missing_clause`) untuk PB-01, PB-06, PB-10, PB-11, PB-12;
   - redaksi/restore nama dan email ke LLM;
   - fallback jujur saat LLM mengembalikan non-JSON;
   - pemilihan playbook + posisi kantor lewat API.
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
| Uji posisi PB-08/15/16/17 | S10 (penerima) dan S11 (pembayar) harus sesuai kunci; PB-15 S11 tidak boleh muncul |
| Klausul ambigu tanpa angka (S09) | 6 rule harus muncul sebagai `uncertain`, bukan hilang tanpa jejak |
| Kelengkapan (`missing_clause`) | Setiap rule `wajib_ada` yang absen harus muncul; yang hadir tidak boleh muncul sebagai missing |
| Stabilitas | Run bersih berturut-turut (2 run v2.1 + 1 run v2.2) menghasilkan set `rule_id` yang sama per skenario |

`uncertain=true` dihitung sebagai "perlu verifikasi manusia", bukan pelanggaran pasti. Untuk metrik ini ia tetap dihitung sebagai saran yang muncul (benar-tidaknya dinilai dari `rule_id`).

## 4. Rumus

- `TP` = rule ada di `harus_muncul` dan muncul.
- `FN` = rule ada di `harus_muncul` tapi tidak muncul.
- `FP` = rule muncul padahal ada di `tidak_boleh_muncul`.
- `Recall = TP / (TP + FN)`; `Presisi = TP / (TP + FP)`.
- Missing-clause suggestions ber-`source: missing_clause`, `clause_id: kontrak`, `quote: ""`, `uncertain: true`.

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
- Pastikan sudah lewat **>60 detik** dari panggilan Gemini terakhir sebelum memulai run baru; kuota free tier bergulir per menit.
- Kalau muncul 429, tunggu >60 detik lalu ulangi skenario dari awal; jangan memasukkan run yang penuh fallback ke hasil.
- Jangan menganggap `berhasil` kalau ada saran `reason` berisi "LLM tidak merespons" — itu kegagalan infrastruktur, bukan hasil model.
- Jangan mengubah `tidak_boleh_muncul` setelah melihat hasil. Kalau ekspektasi berubah, catat revisi kunci + alasannya.

## 7. Known gap yang tidak disamarkan

- **Klausul yang tidak ada** sekarang tertangkap untuk 5 rule `wajib_ada` (PB-01, PB-06, PB-10, PB-11, PB-12). Aturan lain belum dijadikan wajib karena kondisional (mis. PDP hanya jika memproses data pribadi).
- **Varian posisi** ada untuk PB-01, PB-08, PB-15, PB-16, PB-17. Aturan lain memakai standar netral/satu arah.
- Saran `missing_clause` berstatus `uncertain=true`; menerima saran itu belum menyisipkan teks baru ke `.docx` — UI perlu menampilkannya sebagai temuan tingkat kontrak (sentinel `clause_id: "kontrak"`).
- Uji ini 11 kontrak sintetis, satu model, tiga run valid dengan set rule identik; v2.3 diuji lewat holdout karena kuota harian habis. Belum representatif secara statistik.
- `dasar_hukum` sudah ada untuk 19 aturan, tetapi semuanya rujukan awal; verifikasi pasal oleh role 3. Hanya PB-07 dan PB-12 berstatus `wajib_hukum`.
- Free tier 15 req/menit; paid tier tetap perlu untuk demo dan klaim privasi.

## 8. Uji generalisasi (holdout)

- `holdout_v1/` — 5 kontrak baru; run pertama mengungkap 9 FP + 2 FN pada v2.2. Setelah perbaikan generalisasi: 15/0/0.
- `holdout_v2/` — 4 kontrak baru yang belum pernah dipakai tuning; hasil fresh: TP 19, FP 0, FN 0, 19 panggilan LLM, 0 fallback.
- Skor holdout mengabaikan `missing_clause` (dicatat terpisah) agar tidak tercampur dengan kegagalan keyword.
- Jalankan: `python qa_holdout_v1.py --base-url http://127.0.0.1:18080` dan `python qa_holdout_v2.py --base-url http://127.0.0.1:18080`.
- Jangan mengutip skor dev 100% sebagai bukti generalisasi. Rujuk `HASIL_HOLDOUT_v1.md`.
