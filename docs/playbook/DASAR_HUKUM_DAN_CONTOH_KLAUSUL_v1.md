# Dasar Hukum dan Contoh Klausul — umum-jasa v2.3

**Sumber:** field `dasar_hukum`, `sifat`, `proposed_template`, dan `varian_posisi` di `backend/playbook.json`.

**Status:** 1 Januari 2027. Semua 19 aturan punya rujukan hukum awal, tetapi semuanya belum diverifikasi legal officer dan bukan nasihat hukum.

**Cara baca:** `sifat` menentukan apakah rujukan itu kewajiban hukum langsung (`wajib_hukum`) atau hanya konteks pendukung untuk preferensi/standar netral kantor (`preferensi_kantor`). Jangan menganggap angka pada aturan preferensi (mis. 30 hari, 5%) sebagai batas yang ditetapkan UU. Hanya PB-07 dan PB-12 berstatus `wajib_hukum`.

## Ringkasan dasar_hukum

- PB-01 Pembayaran [preferensi_kantor]: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- PB-02 Denda Keterlambatan [preferensi_kantor]: KUHPerdata Pasal 1249 (ganti rugi yang diperjanjikan)
- PB-03 Batas Tanggung Jawab [preferensi_kantor]: KUHPerdata Pasal 1243-1247 (ganti rugi karena wanprestasi)
- PB-04 Perpanjangan Otomatis [preferensi_kantor]: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- PB-05 Pemberitahuan Terminasi [preferensi_kantor]: KUHPerdata Pasal 1338 (kebebasan berkontrak); KUHPerdata Pasal 1266-1267 (syarat batal dan pengakhiran perjanjian)
- PB-06 Hukum yang Berlaku [preferensi_kantor]: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- PB-07 Perlindungan Data Pribadi [wajib_hukum]: UU No. 27 Tahun 2022 tentang Pelindungan Data Pribadi
- PB-08 Hak Kekayaan Intelektual [preferensi_kantor]: UU No. 28 Tahun 2014 tentang Hak Cipta Pasal 36 (kepemilikan ciptaan yang dibuat dalam hubungan kerja atau pesanan, kecuali diperjanjikan lain)
- PB-09 Keadaan Kahar (Force Majeure) [preferensi_kantor]: KUHPerdata Pasal 1244-1245 (keadaan memaksa/force majeure)
- PB-10 Tanggal Berlaku [preferensi_kantor]: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- PB-11 Ruang Lingkup dan Perubahan Pekerjaan [preferensi_kantor]: KUHPerdata Pasal 1320 (syarat sah perjanjian: objek tertentu); KUHPerdata Pasal 1338 (kebebasan berkontrak)
- PB-12 Legalitas dan Kewenangan Para Pihak [wajib_hukum]: KUHPerdata Pasal 1320 (syarat sah perjanjian: kecakapan para pihak)
- PB-13 Kerahasiaan [preferensi_kantor]: UU No. 30 Tahun 2000 tentang Rahasia Dagang
- PB-14 Pajak dan Pemotongan [preferensi_kantor]: UU No. 7 Tahun 2021 tentang Harmonisasi Peraturan Perpajakan (kerangka PPN, PPh, dan KUP)
- PB-15 Indemnitas dan Tuntutan Pihak Ketiga [preferensi_kantor]: KUHPerdata Pasal 1243-1247 (ganti rugi karena wanprestasi)
- PB-16 Hak Audit dan Pemeriksaan [preferensi_kantor]: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- PB-17 Subkontrak dan Pengalihan [preferensi_kantor]: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- PB-18 Penyelesaian Sengketa [preferensi_kantor]: UU No. 30 Tahun 1999 tentang Arbitrase dan Alternatif Penyelesaian Sengketa; KUHPerdata Pasal 1338 (kebebasan berkontrak)
- PB-19 Wanprestasi dan Masa Perbaikan [preferensi_kantor]: KUHPerdata Pasal 1243 (ganti rugi karena wanprestasi); KUHPerdata Pasal 1266-1267 (pengakhiran perjanjian)

## Contoh klausul per aturan

### PB-01 — Pembayaran
- Sifat: `preferensi_kantor` | Mode: `deterministic_days` | Severity: `high`
- Dasar hukum: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- Contoh klausul usulan (base):
  > Pembayaran dilakukan paling lambat 30 (tiga puluh) hari kalender setelah invoice lengkap dan benar diterima.
- Contoh klausul usulan (posisi `pembayar`):
  > Pembayaran dilakukan paling lambat 30 (tiga puluh) Hari Kerja setelah invoice lengkap dan benar diterima. Hari Kerja adalah hari Senin sampai dengan Jumat, tidak termasuk hari libur nasional.
- Contoh klausul usulan (posisi `penerima_pembayaran`):
  > Pembayaran dilakukan dalam 30 (tiga puluh) hari kalender termasuk Sabtu, Minggu, dan hari libur nasional, terhitung sejak tanggal invoice diterbitkan.

### PB-02 — Denda Keterlambatan
- Sifat: `preferensi_kantor` | Mode: `deterministic_percent` | Severity: `medium`
- Dasar hukum: KUHPerdata Pasal 1249 (ganti rugi yang diperjanjikan)
- Contoh klausul usulan (base):
  > Denda keterlambatan dibatasi maksimal 5% (lima persen) dari total nilai pekerjaan yang terlambat.

### PB-03 — Batas Tanggung Jawab
- Sifat: `preferensi_kantor` | Mode: `llm` | Severity: `high`
- Dasar hukum: KUHPerdata Pasal 1243-1247 (ganti rugi karena wanprestasi)
- Contoh klausul usulan (base):
  > Total tanggung jawab ganti rugi masing-masing pihak dibatasi maksimal sebesar 100% dari nilai kontrak yang dibayarkan dalam 12 bulan terakhir.

### PB-04 — Perpanjangan Otomatis
- Sifat: `preferensi_kantor` | Mode: `deterministic_months` | Severity: `medium`
- Dasar hukum: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- Contoh klausul usulan (base):
  > Perpanjangan perjanjian dilakukan berdasarkan kesepakatan tertulis Para Pihak paling lambat 30 hari sebelum berakhirnya jangka waktu.

### PB-05 — Pemberitahuan Terminasi
- Sifat: `preferensi_kantor` | Mode: `deterministic_days` | Severity: `medium`
- Dasar hukum: KUHPerdata Pasal 1338 (kebebasan berkontrak); KUHPerdata Pasal 1266-1267 (syarat batal dan pengakhiran perjanjian)
- Contoh klausul usulan (base):
  > Masing-masing Pihak dapat mengakhiri perjanjian dengan pemberitahuan tertulis minimal 30 (tiga puluh) hari kalender sebelumnya.

### PB-06 — Hukum yang Berlaku
- Sifat: `preferensi_kantor` | Mode: `llm` | Severity: `high`
- Dasar hukum: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- Contoh klausul usulan (base):
  > Perjanjian ini tunduk pada dan ditafsirkan berdasarkan Hukum Negara Republik Indonesia.

### PB-07 — Perlindungan Data Pribadi
- Sifat: `wajib_hukum` | Mode: `llm` | Severity: `high`
- Dasar hukum: UU No. 27 Tahun 2022 tentang Pelindungan Data Pribadi
- Contoh klausul usulan (base):
  > Para Pihak wajib menjaga kerahasiaan dan memproses data pribadi sesuai ketentuan Undang-Undang Pelindungan Data Pribadi (UU No. 27 Tahun 2022).

### PB-08 — Hak Kekayaan Intelektual
- Sifat: `preferensi_kantor` | Mode: `llm` | Severity: `medium`
- Dasar hukum: UU No. 28 Tahun 2014 tentang Hak Cipta Pasal 36 (kepemilikan ciptaan yang dibuat dalam hubungan kerja atau pesanan, kecuali diperjanjikan lain)
- Contoh klausul usulan (base):
  > Hak Kekayaan Intelektual atas hasil pekerjaan khusus yang telah dibayar lunas beralih kepada Pengguna Jasa, sedangkan perangkat lunak/alat yang sudah ada sebelumnya tetap milik Penyedia.
- Contoh klausul usulan (posisi `penerima_pembayaran`):
  > Hak Kekayaan Intelektual atas hasil pekerjaan tetap milik Penyedia. Pengguna Jasa memperoleh lisensi non-eksklusif dan tidak dapat dialihkan untuk menggunakan hasil pekerjaan setelah pembayaran lunas.

### PB-09 — Keadaan Kahar (Force Majeure)
- Sifat: `preferensi_kantor` | Mode: `deterministic_days` | Severity: `low`
- Dasar hukum: KUHPerdata Pasal 1244-1245 (keadaan memaksa/force majeure)
- Contoh klausul usulan (base):
  > Pihak yang mengalami Keadaan Kahar wajib memberitahukan secara tertulis paling lambat 14 (empat belas) hari kalender sejak terjadinya peristiwa.

### PB-10 — Tanggal Berlaku
- Sifat: `preferensi_kantor` | Mode: `deterministic_date` | Severity: `low`
- Dasar hukum: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- Contoh klausul usulan (base):
  > Perjanjian berlaku sejak Tanggal Efektif dan berakhir sesuai jangka waktu yang disepakati secara tertulis oleh Para Pihak.

### PB-11 — Ruang Lingkup dan Perubahan Pekerjaan
- Sifat: `preferensi_kantor` | Mode: `llm` | Severity: `high`
- Dasar hukum: KUHPerdata Pasal 1320 (syarat sah perjanjian: objek tertentu); KUHPerdata Pasal 1338 (kebebasan berkontrak)
- Contoh klausul usulan (base):
  > Ruang lingkup pekerjaan diatur dalam Lampiran I yang menjadi bagian tidak terpisahkan dari Perjanjian ini. Setiap perubahan lingkup, jadwal, atau harga hanya berlaku setelah disetujui secara tertulis oleh Para Pihak.

### PB-12 — Legalitas dan Kewenangan Para Pihak
- Sifat: `wajib_hukum` | Mode: `llm` | Severity: `high`
- Dasar hukum: KUHPerdata Pasal 1320 (syarat sah perjanjian: kecakapan para pihak)
- Contoh klausul usulan (base):
  > Masing-masing Pihak menyatakan bahwa pihak yang menandatangani Perjanjian ini berwenang mewakili dan mengikat badan hukumnya sesuai anggaran dasar dan/atau surat kuasa yang sah.

### PB-13 — Kerahasiaan
- Sifat: `preferensi_kantor` | Mode: `llm` | Severity: `medium`
- Dasar hukum: UU No. 30 Tahun 2000 tentang Rahasia Dagang
- Contoh klausul usulan (base):
  > Para Pihak wajib menjaga kerahasiaan Informasi Rahasia pihak lain dan hanya menggunakannya untuk pelaksanaan Perjanjian ini selama masa Perjanjian dan 2 (dua) tahun setelahnya, dengan pengecualian informasi yang telah menjadi domain publik.

### PB-14 — Pajak dan Pemotongan
- Sifat: `preferensi_kantor` | Mode: `llm` | Severity: `medium`
- Dasar hukum: UU No. 7 Tahun 2021 tentang Harmonisasi Peraturan Perpajakan (kerangka PPN, PPh, dan KUP)
- Contoh klausul usulan (base):
  > Harga dalam Perjanjian ini dinyatakan dengan tegas sudah termasuk atau belum termasuk PPN yang berlaku. Pengguna Jasa memotong PPh sesuai ketentuan perpajakan yang berlaku dan Penyedia menyerahkan faktur pajak yang sah.

### PB-15 — Indemnitas dan Tuntutan Pihak Ketiga
- Sifat: `preferensi_kantor` | Mode: `llm` | Severity: `high`
- Dasar hukum: KUHPerdata Pasal 1243-1247 (ganti rugi karena wanprestasi)
- Contoh klausul usulan (base):
  > Setiap Pihak wajib membela dan membebaskan Pihak lain dari tuntutan pihak ketiga yang timbul akibat kesalahan atau kelalaian Pihak tersebut, terbatas pada kerugian yang secara langsung disebabkan olehnya.
- Contoh klausul usulan (posisi `pembayar`):
  > Penyedia wajib membela dan membebaskan Pengguna Jasa dari tuntutan pihak ketiga yang timbul akibat kesalahan atau kelalaian Penyedia dalam pelaksanaan Perjanjian ini.
- Contoh klausul usulan (posisi `penerima_pembayaran`):
  > Pengguna Jasa wajib membela dan membebaskan Penyedia dari tuntutan pihak ketiga yang timbul akibat kesalahan atau kelalaian Pengguna Jasa dalam pelaksanaan Perjanjian ini.

### PB-16 — Hak Audit dan Pemeriksaan
- Sifat: `preferensi_kantor` | Mode: `llm` | Severity: `medium`
- Dasar hukum: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- Contoh klausul usulan (base):
  > Pengguna Jasa berhak melakukan audit atas pelaksanaan Perjanjian ini dengan pemberitahuan tertulis paling lambat 7 (tujuh) hari sebelumnya, pada jam kerja, dan terbatas pada dokumen yang relevan.
- Contoh klausul usulan (posisi `pembayar`):
  > Pengguna Jasa berhak melakukan audit dan pemeriksaan atas pelaksanaan Perjanjian ini, termasuk dokumen pelaksanaan pekerjaan, setiap saat setelah pemberitahuan tertulis yang wajar.
- Contoh klausul usulan (posisi `penerima_pembayaran`):
  > Pengguna Jasa berhak melakukan audit atas pelaksanaan Perjanjian ini dengan pemberitahuan tertulis paling lambat 7 (tujuh) hari sebelumnya, pada jam kerja, dan terbatas pada dokumen yang relevan.

### PB-17 — Subkontrak dan Pengalihan
- Sifat: `preferensi_kantor` | Mode: `llm` | Severity: `medium`
- Dasar hukum: KUHPerdata Pasal 1338 (kebebasan berkontrak)
- Contoh klausul usulan (base):
  > Penyedia dilarang mengalihkan hak atau kewajiban dan mensubkontrakkan pekerjaan utama tanpa persetujuan tertulis sebelumnya dari Pengguna Jasa. Penyedia tetap bertanggung jawab atas seluruh pekerjaan subkontraktor.
- Contoh klausul usulan (posisi `penerima_pembayaran`):
  > Penyedia berhak menggunakan subkontraktor untuk pekerjaan non-inti dengan pemberitahuan tertulis kepada Pengguna Jasa. Penyedia tetap bertanggung jawab atas seluruh pekerjaan subkontraktor.

### PB-18 — Penyelesaian Sengketa
- Sifat: `preferensi_kantor` | Mode: `llm` | Severity: `medium`
- Dasar hukum: UU No. 30 Tahun 1999 tentang Arbitrase dan Alternatif Penyelesaian Sengketa; KUHPerdata Pasal 1338 (kebebasan berkontrak)
- Contoh klausul usulan (base):
  > Setiap sengketa diselesaikan melalui Pengadilan Negeri yang berwenang di Indonesia.

### PB-19 — Wanprestasi dan Masa Perbaikan
- Sifat: `preferensi_kantor` | Mode: `llm` | Severity: `medium`
- Dasar hukum: KUHPerdata Pasal 1243 (ganti rugi karena wanprestasi); KUHPerdata Pasal 1266-1267 (pengakhiran perjanjian)
- Contoh klausul usulan (base):
  > Jika salah satu Pihak melanggar Perjanjian ini, Pihak lain wajib memberikan pemberitahuan tertulis yang memuat uraian pelanggaran dan memberi kesempatan 30 (tiga puluh) hari kalender untuk memperbaikinya. Setelah jangka waktu tersebut tetap tidak diperbaiki, Pihak yang tidak bersalah dapat mengakhiri Perjanjian.

