# Bank Klausul Thermis — v0.1 (draf internal)

> **Catatan 1 Jan 2027:** dokumen ini adalah bank awal untuk playbook v1 (PB-01..PB-10).
> Playbook sekarang v2.0 dengan 19 aturan; lihat `PLAYBOOK_v2_RINGKASAN.md`, `STANDAR_UJI_v1.md`,
> dan `HASIL_UJI_v1.md`. Bank ini tetap berguna sebagai contoh kalimat; aturan baru belum
> semuanya punya padanan contoh di sini.

**Tanggal:** 1 Januari 2027  
**Status:** bahan mentah untuk playbook; **belum final, belum diverifikasi legal officer**  
**Aturan angka:** mengikuti `backend/playbook.json` versi commit `c90e94c` (PB-01 s.d. PB-10)

> Gunakan sebagai bahan uji dan contoh kalimat. Ini bukan nasihat hukum. Setiap dasar
> hukum dan contoh kasus harus dicek ke sumber primer oleh legal officer sebelum masuk
> proposal, poster, atau video.

Cara baca label:

- **PELANGGARAN** — seharusnya memicu temuan `rule_id` tersebut.
- **PATUH** — seharusnya tidak memicu temuan.
- **AMBIGU** — belum tentu melanggar angka, tapi multitafsir; idealnya masuk daftar cek manual.
- **UNTUNG-KANTOR** — varian diksi yang menguntungkan kantor tanpa mengubah fakta bisnis.

---

## PB-01 — Jangka Waktu Pembayaran

**Aturan sekarang:** `deterministic_days`, `max_days: 30`, severity `high`.  
**Catatan:** backend saat ini mengambil angka pertama berpola `N hari` dan **belum
membedakan** "hari kalender" vs "hari kerja". Dua kalimat di bawah sama-sama terbaca
"30 hari" oleh versi sekarang.

| Label | Kalimat contoh |
|---|---|
| PELANGGARAN | Pembayaran dilakukan paling lambat 45 (empat puluh lima) hari kalender setelah invoice diterima. |
| PATUH | Pembayaran dilakukan paling lambat 30 (tiga puluh) hari kalender setelah invoice lengkap dan benar diterima. |
| AMBIGU | Pembayaran dilakukan segera setelah invoice diterima. |
| UNTUNG-KANTOR — kantor sebagai **penerima pembayaran** | Pembayaran dilakukan dalam 30 (tiga puluh) hari kalender termasuk Sabtu, Minggu, dan hari libur nasional, terhitung sejak tanggal invoice diterbitkan. |
| UNTUNG-KANTOR — kantor sebagai **pembayar** | Pembayaran dilakukan paling lambat 30 (tiga puluh) Hari Kerja setelah invoice lengkap dan benar diterima. Hari Kerja adalah hari Senin sampai dengan Jumat, tidak termasuk hari libur nasional. |

**Ide dari:** PKS PT Pos Indonesia–KPU Kabupaten Klaten 2025 memakai "15 (lima belas) hari kalender setelah invoice diterima atau paling lambat tanggal 25", dan mendefinisikan "Hari Kerja" serta "Hari Kalender" secara eksplisit. Contoh kita memakai dua definisi terpisah sesuai arah kepentingan kantor.

**Jebakan:** kalau klausul menyebut "30 hari kerja", regex sekarang tetap menganggapnya 30 hari (lolos). Kalau ingin engine memilih varian berdasar posisi kantor, perlu perubahan kode (`posisi_kantor` + `hari_kerja`).

## PB-02 — Denda Keterlambatan

**Aturan sekarang:** `deterministic_percent`, `max_percent: 5`, severity `medium`.

| Label | Kalimat contoh |
|---|---|
| PELANGGARAN (persen di atas batas) | Denda keterlambatan sebesar 10% (sepuluh persen) dari total nilai pekerjaan. |
| PELANGGARAN (harian tanpa plafon) | Denda keterlambatan sebesar 1% (satu persen) per hari dari nilai tagihan yang terlambat. |
| PATUH | Denda keterlambatan sebesar 0,5% (nol koma lima persen) per hari dari nilai bagian pekerjaan yang terlambat, dengan ketentuan total denda tidak melebihi 5% (lima persen) dari nilai kontrak. |
| AMBIGU | Denda keterlambatan dikenakan sesuai kebijakan Penyedia. |

**Ide dari:** Pasal 9 PKS Pos–KPU Klaten 2025 memakai denda berjenjang 1%–2% dengan ambang 5%; contoh di atas tidak menyalin kalimatnya.

**Jebakan:** kalimat "denda 1% per hari **tanpa batas maksimum**" malah lolos karena kata "maksimum" dianggap penanda plafon oleh pemeriksa saat ini. Untuk menguji jalur "harian tanpa plafon", jangan memakai kata maksimal/maksimum/plafon/tidak melebihi.

## PB-03 — Batas Tanggung Jawab

**Aturan sekarang:** `llm`, severity `high`.

| Label | Kalimat contoh |
|---|---|
| PELANGGARAN | Penyedia wajib mengganti seluruh kerugian Pengguna Jasa, termasuk kerugian tidak langsung, tanpa batas apa pun. |
| PATUH | Total tanggung jawab masing-masing pihak atas kerugian yang timbul dari Perjanjian ini dibatasi paling tinggi sebesar 100% (seratus persen) dari nilai kontrak; kerugian tidak langsung tidak ditanggung. |
| AMBIGU | Penyedia bertanggung jawab atas kerugian yang timbul sesuai ketentuan yang berlaku. |

**Status:** contoh negatif dan positif ini harus diuji ke LLM; belum ada klaim akurasi.

**Jebakan keyword:** kalau kalimat ambiguous-nya memakai frasa "hukum yang berlaku", aturan PB-06 akan ikut terpanggil karena keyword-nya terlalu umum. Lebih aman tidak memakai frasa itu di klausul tanggung jawab.

## PB-04 — Perpanjangan Otomatis

**Aturan sekarang:** `deterministic_months`, `max_months: 0`, severity `medium`.

| Label | Kalimat contoh |
|---|---|
| PELANGGARAN | Perjanjian ini diperpanjang secara otomatis untuk 12 (dua belas) bulan berikutnya apabila tidak ada keberatan tertulis. |
| PATUH | Perjanjian ini dapat diperpanjang berdasarkan kesepakatan tertulis Para Pihak paling lambat 30 (tiga puluh) hari sebelum berakhirnya jangka waktu. |
| AMBIGU | Perjanjian akan diperbarui dengan sendirinya tanpa pemberitahuan. |

**Jebakan:** "diperbarui dengan sendirinya" belum cocok dengan keyword mana pun. Perlu daftar sinonim atau aturan LLM kalau mau tertangkap.

## PB-05 — Pemberitahuan Pengakhiran

**Aturan sekarang:** `deterministic_days`, `min_days: 30`, severity `medium`.

| Label | Kalimat contoh |
|---|---|
| PELANGGARAN | Masing-masing Pihak dapat mengakhiri Perjanjian ini dengan pemberitahuan tertulis 14 (empat belas) hari kalender sebelumnya. |
| PATUH | Masing-masing Pihak dapat mengakhiri Perjanjian ini dengan pemberitahuan tertulis paling singkat 30 (tiga puluh) hari kalender sebelum tanggal pengakhiran. |
| AMBIGU | Perjanjian dapat diakhiri oleh salah satu Pihak dengan pemberitahuan tertulis yang wajar sebelumnya. |

**Ide dari:** Pasal 12 PKS Pos–KPU Klaten 2025 mensyaratkan pemberitahuan tertulis minimal 1 bulan sebelum berakhir. Angka 30 hari pada playbook adalah kebijakan internal, bukan kutipan aturan.

## PB-06 — Hukum yang Berlaku

**Aturan sekarang:** `llm`, severity `high`.

| Label | Kalimat contoh |
|---|---|
| PELANGGARAN | Perjanjian ini tunduk pada hukum Singapura dan setiap sengketa diselesaikan melalui arbitrase di Singapura. |
| PATUH | Hukum yang berlaku bagi Perjanjian ini adalah hukum Negara Republik Indonesia, dan setiap sengketa diselesaikan melalui Pengadilan Negeri Kota Contoh. |
| AMBIGU | Perjanjian ini tunduk pada hukum yang berlaku secara internasional. |

## PB-07 — Perlindungan Data Pribadi

**Aturan sekarang:** `llm`, severity `high`.  
**Dasar hukum yang perlu dicek:** UU No. 27 Tahun 2022 tentang Pelindungan Data Pribadi (cek pasal dan kutipannya ke sumber resmi sebelum ditulis di playbook).

| Label | Kalimat contoh |
|---|---|
| PELANGGARAN | Penyedia berhak menggunakan data pribadi pelanggan untuk kepentingan komersial, termasuk kegiatan pemasaran, tanpa kewajiban memberitahukannya kepada Pengguna Jasa. |
| PATUH | Para Pihak wajib menjaga kerahasiaan dan memproses data pribadi sesuai dengan Undang-Undang Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi, termasuk menerapkan langkah keamanan yang memadai. |
| AMBIGU | Para Pihak akan menjaga data pribadi pelanggan sesuai ketentuan yang berlaku. |

## PB-08 — Hak Kekayaan Intelektual

**Aturan sekarang:** `llm`, severity `medium`.

| Label | Kalimat contoh |
|---|---|
| PELANGGARAN | Seluruh hak kekayaan intelektual atas hasil pekerjaan, termasuk yang dibuat khusus untuk Pengguna Jasa, tetap menjadi milik Penyedia. |
| PATUH | Hak Kekayaan Intelektual atas hasil pekerjaan khusus yang telah dibayar lunas beralih kepada Pengguna Jasa, sedangkan perangkat lunak dan alat yang telah ada sebelum Perjanjian ini tetap menjadi milik Penyedia. |
| AMBIGU | Kepemilikan hasil pekerjaan akan diatur kemudian secara terpisah. |

## PB-09 — Keadaan Kahar

**Aturan sekarang:** `deterministic_days`, `max_days: 14`, severity `low`.

| Label | Kalimat contoh |
|---|---|
| PELANGGARAN | Pihak yang mengalami Keadaan Kahar wajib memberitahukan secara tertulis paling lambat 30 (tiga puluh) hari kalender sejak terjadinya peristiwa. |
| PATUH | Pihak yang mengalami Keadaan Kahar wajib memberitahukan secara tertulis paling lambat 14 (empat belas) hari kalender sejak terjadinya peristiwa, disertai bukti yang dapat dipertanggungjawabkan. |
| AMBIGU | Pihak yang mengalami Keadaan Kahar wajib memberitahukan dalam waktu yang wajar setelah peristiwa. |

**Ide dari:** Pasal 16 PKS Pos–KPU Klaten 2025 memakai pemberitahuan 7 hari kalender dan perpanjangan 30 hari. Angka 14 hari pada playbook adalah pilihan kebijakan, bukan batas hukum.

## PB-10 — Tanggal Berlaku

**Aturan sekarang:** `deterministic_date`, severity `low`.

| Label | Kalimat contoh |
|---|---|
| PELANGGARAN | Perjanjian ini berlaku sejak 1 Maret 2026 dan berakhir pada 31 Desember 2025. |
| PATUH | Perjanjian ini berlaku sejak 1 Maret 2026 dan berakhir pada 28 Februari 2028. |
| AMBIGU | Perjanjian ini berlaku sejak tanggal penandatanganan sampai pekerjaan selesai. |

---

## Peta ke sumber

| Sumber | Dipakai untuk |
|---|---|
| [Peraturan LKPP No. 4 Tahun 2024](https://anri.go.id/storage/attachment/Peraturan%20Lembaga%20Nomor%204%20Tahun%202024.pdf) | Rujukan kerangka Syarat-Syarat Umum Kontrak (SSUK), istilah dan struktur klausul pengadaan. Teks SSUK ada di dalam lampiran PDF; belum dikutip ke bank ini. |
| [PKS PT Pos Indonesia–KPU Kabupaten Klaten 2025](https://jdih.kpu.go.id/perjanjian_kerjasama/download/540?v=1766243651) | Contoh publik PKS layanan pengiriman: definisi Hari Kerja/Hari Kalender, tata cara pembayaran, denda, pengakhiran, hukum yang berlaku, force majeure, kerahasiaan. **Dokumen memuat data pribadi; tidak disalin ke repo.** |

Catatan: link sumber dapat berubah. Simpan URL dan tanggal akses di `SUMBER_REFERENSI.md`.
