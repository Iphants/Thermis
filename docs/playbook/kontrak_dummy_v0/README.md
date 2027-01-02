# Kontrak Dummy v0.1 — Draf untuk Pengujian

> **Warisan (legacy) playbook v1 (10 aturan).** Untuk pengujian playbook v2.0 (19 aturan)
> gunakan `../simulasi_v1/`, `../STANDAR_UJI_v1.md`, dan `../HASIL_UJI_v1.md`.

Dibuat 1 Januari 2027 sebagai bahan awal role 3. **Semua pihak, nama, alamat, nomor,
dan tanggal fiktif.** Jangan menambahkan data pribadi nyata.

| File | Profil | Ringkasan |
|---|---|---|
| `kontrak_a_pelanggaran.docx` | Semua 10 aturan dipicu | 12 pasal; 1 pelanggaran untuk tiap PB-01..PB-10 |
| `kontrak_b_patuh.docx` | Semua aturan dipenuhi | Jebakan false positive; 12 pasal |
| `kontrak_c_campuran.docx` | Campuran | 2 pelanggaran jelas (PB-01, PB-02) + beberapa klausul ambigu |
| `kunci_temuan_v0.json` | Kunci draf | Ekspektasi tiap kontrak; **bukan kunci final** |

## Cara edit dan regenerate

Ubah isi di `../generate_dummy_v0.py` lalu jalankan:

```
python ../generate_dummy_v0.py
```

File `.docx` di folder ini akan tertimpa. Kalau role 3 menyunting langsung lewat Word,
simpan versi itu dan jangan jalankan generator lagi tanpa backup.

## Yang perlu diputuskan role 3

1. Review kalimat tiap pasal dan status pelanggarannya.
2. Empat aturan `llm` (PB-03, PB-06, PB-07, PB-08) belum diuji ke Gemini; ekspektasi
   di kunci masih ideal, belum hasil pengukuran.
3. Jalankan ketiga kontrak lewat backend setelah API key Gemini tersedia, lalu isi:
   temuan benar, temuan terlewat, salah alarm, dan keputusan manusia.
4. Kontrak A sengaja "terlalu lengkap" (semua aturan melanggar) — bagus untuk uji
   cakupan, tapi kurang natural untuk video. Kontrak C lebih mirip kasus nyata.

## Batasan versi backend saat ini

- Pemeriksa angka mengambil angka pertama `N hari`; "hari kerja" dan "hari kalender"
  belum dibedakan. "30 Hari Kerja" akan terbaca 30 dan lolos.
- Klausul ambigu tanpa angka tidak memicu aturan deterministik; itulah kenapa
  Pasal 5, 7, 10, 11 di Kontrak C ditaruh di `perlu_keputusan_manusia`.
- Mode `llm` mengirim potongan pasal (setelah redaksi lokal) ke API. Tanpa API key,
  agen akan menandai "perlu cek manual", bukan mengarang temuan.
