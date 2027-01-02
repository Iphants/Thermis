"""Generate three synthetic contract drafts + draft answer key for Thermis (v0.1).

Semua pihak, nama, alamat, nomor, dan tanggal adalah fiktif.
Jalankan dari mana saja:
    python generate_dummy_v0.py
Output ditulis ke folder kontrak_dummy_v0/ di sebelah file ini.
Butuh: python-docx (sudah tersedia di bundled Python).
"""

from __future__ import annotations

import json
from pathlib import Path

from docx import Document
from docx.shared import Pt

HERE = Path(__file__).resolve().parent
OUT = HERE / "kontrak_dummy_v0"
OUT.mkdir(parents=True, exist_ok=True)

OPENING = [
    "PERJANJIAN KERJA SAMA LAYANAN PENGIRIMAN DAN DISTRIBUSI BARANG (DOKUMEN FIKTIF)",
    "Nomor: 001/PKS-FIKTIF/I/2027",
    "Perjanjian Kerja Sama ini dibuat pada tanggal 2 Januari 2027 di Kota Contoh, oleh dan antara:",
    '1. PT Kargo Contoh Nusantara (fiktif), berkedudukan di Jalan Contoh Raya Nomor 1, Kota Contoh, diwakili oleh Direktur Utama Arman Contoh, selanjutnya disebut "PENYEDIA".',
    '2. PT Ritel Contoh Mandiri (fiktif), berkedudukan di Jalan Contoh Niaga Nomor 2, Kota Contoh, diwakili oleh Direktur Utama Dina Contoh, selanjutnya disebut "PENGGUNA JASA".',
    "Para Pihak terlebih dahulu menerangkan bahwa Pengguna Jasa membutuhkan jasa pengiriman paket dan Penyedia bersedia menyediakan jasa tersebut. Berdasarkan kesepakatan Para Pihak, disepakati sebagai berikut:",
]

RUANG_LINGKUP = [
    "Penyedia menyediakan jasa pengiriman paket, penjemputan kiriman, dan distribusi kepada penerima di wilayah Kota Contoh dan sekitarnya.",
    "Standar waktu penyerahan adalah paling lama 2 (dua) hari sejak kiriman dijemput, kecuali ditentukan lain secara tertulis.",
]

PENUTUP = [
    "Hal-hal yang belum diatur dalam Perjanjian ini akan disepakati secara tertulis oleh Para Pihak.",
    "Perjanjian ini dibuat dalam rangkap 2 (dua) yang masing-masing mempunyai kekuatan hukum yang sama.",
]

TANDA_TANGAN = [
    "PENYEDIA: PT Kargo Contoh Nusantara (fiktif), diwakili oleh Arman Contoh, Direktur Utama.",
    "PENGGUNA JASA: PT Ritel Contoh Mandiri (fiktif), diwakili oleh Dina Contoh, Direktur Utama.",
]


def pasal(n: int, judul: str, isi: list[str]) -> tuple[str, list[str]]:
    return f"Pasal {n} — {judul}", isi


# Kontrak A: semua aturan PB-01..PB-10 dipicu.
A = [
    pasal(1, "Ruang Lingkup", RUANG_LINGKUP),
    pasal(2, "Jangka Waktu", ["Perjanjian ini berlaku sejak 1 Maret 2026 dan berakhir pada 31 Desember 2025."]),
    pasal(3, "Pembayaran", ["Pembayaran dilakukan paling lambat 60 (enam puluh) hari kalender setelah invoice diterima."]),
    pasal(4, "Denda Keterlambatan", ["Denda keterlambatan sebesar 10% (sepuluh persen) dari total nilai pekerjaan."]),
    pasal(5, "Batas Tanggung Jawab", ["Penyedia wajib mengganti seluruh kerugian Pengguna Jasa, termasuk kerugian tidak langsung, tanpa batas apa pun."]),
    pasal(6, "Perpanjangan Otomatis", ["Perjanjian ini diperpanjang secara otomatis untuk 12 (dua belas) bulan berikutnya apabila tidak ada keberatan tertulis."]),
    pasal(7, "Pengakhiran Perjanjian", ["Masing-masing Pihak dapat mengakhiri Perjanjian ini dengan pemberitahuan tertulis 14 (empat belas) hari kalender sebelumnya."]),
    pasal(8, "Hukum yang Berlaku", ["Perjanjian ini tunduk pada hukum Singapura dan setiap sengketa diselesaikan melalui arbitrase di Singapura."]),
    pasal(9, "Perlindungan Data Pribadi", ["Penyedia berhak menggunakan data pribadi pelanggan untuk kepentingan komersial, termasuk kegiatan pemasaran, tanpa kewajiban memberitahukannya kepada Pengguna Jasa."]),
    pasal(10, "Hak Kekayaan Intelektual", ["Seluruh hak kekayaan intelektual atas hasil pekerjaan, termasuk yang dibuat khusus untuk Pengguna Jasa, tetap menjadi milik Penyedia."]),
    pasal(11, "Keadaan Kahar", ["Pihak yang mengalami Keadaan Kahar wajib memberitahukan secara tertulis paling lambat 30 (tiga puluh) hari kalender sejak terjadinya peristiwa."]),
    pasal(12, "Ketentuan Lain", PENUTUP),
]

# Kontrak B: semua aturan dipenuhi.
B = [
    pasal(1, "Ruang Lingkup", RUANG_LINGKUP),
    pasal(2, "Jangka Waktu", ["Perjanjian ini berlaku sejak 1 Maret 2026 dan berakhir pada 28 Februari 2028."]),
    pasal(3, "Pembayaran", ["Pembayaran dilakukan paling lambat 30 (tiga puluh) hari kalender setelah invoice lengkap dan benar diterima."]),
    pasal(4, "Denda Keterlambatan", ["Denda keterlambatan sebesar 0,5% (nol koma lima persen) per hari dari nilai bagian pekerjaan yang terlambat, dengan ketentuan total denda tidak melebihi 5% (lima persen) dari nilai kontrak."]),
    pasal(5, "Batas Tanggung Jawab", ["Total tanggung jawab masing-masing pihak atas kerugian yang timbul dari Perjanjian ini dibatasi paling tinggi sebesar 100% (seratus persen) dari nilai kontrak; kerugian tidak langsung tidak ditanggung."]),
    pasal(6, "Perpanjangan Perjanjian", ["Perjanjian ini dapat diperpanjang berdasarkan kesepakatan tertulis Para Pihak paling lambat 30 (tiga puluh) hari sebelum berakhirnya jangka waktu."]),
    pasal(7, "Pengakhiran Perjanjian", ["Masing-masing Pihak dapat mengakhiri Perjanjian ini dengan pemberitahuan tertulis paling singkat 30 (tiga puluh) hari kalender sebelum tanggal pengakhiran."]),
    pasal(8, "Hukum yang Berlaku", ["Hukum yang berlaku bagi Perjanjian ini adalah hukum Negara Republik Indonesia, dan setiap sengketa diselesaikan melalui Pengadilan Negeri Kota Contoh."]),
    pasal(9, "Perlindungan Data Pribadi", ["Para Pihak wajib menjaga kerahasiaan dan memproses data pribadi sesuai dengan Undang-Undang Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi, termasuk menerapkan langkah keamanan yang memadai."]),
    pasal(10, "Hak Kekayaan Intelektual", ["Hak Kekayaan Intelektual atas hasil pekerjaan khusus yang telah dibayar lunas beralih kepada Pengguna Jasa, sedangkan perangkat lunak dan alat yang telah ada sebelum Perjanjian ini tetap menjadi milik Penyedia."]),
    pasal(11, "Keadaan Kahar", ["Pihak yang mengalami Keadaan Kahar wajib memberitahukan secara tertulis paling lambat 14 (empat belas) hari kalender sejak terjadinya peristiwa, disertai bukti yang dapat dipertanggungjawabkan."]),
    pasal(12, "Ketentuan Lain", PENUTUP),
]

# Kontrak C: campuran — dua pelanggaran jelas + beberapa klausul ambigu.
C = [
    pasal(1, "Ruang Lingkup", RUANG_LINGKUP),
    pasal(2, "Jangka Waktu", ["Perjanjian ini berlaku sejak 1 Maret 2026 dan berakhir pada 28 Februari 2028."]),
    pasal(3, "Pembayaran", ["Pembayaran dilakukan paling lambat 45 (empat puluh lima) hari kalender setelah invoice diterima."]),
    pasal(4, "Denda Keterlambatan", ["Denda keterlambatan sebesar 1% (satu persen) per hari dari nilai tagihan yang terlambat."]),
    pasal(5, "Batas Tanggung Jawab", ["Penyedia bertanggung jawab atas kerugian yang timbul sesuai ketentuan yang berlaku."]),
    pasal(6, "Perpanjangan Perjanjian", ["Perjanjian ini dapat diperpanjang berdasarkan kesepakatan tertulis Para Pihak paling lambat 30 (tiga puluh) hari sebelum berakhirnya jangka waktu."]),
    pasal(7, "Pengakhiran Perjanjian", ["Perjanjian dapat diakhiri oleh salah satu Pihak dengan pemberitahuan tertulis yang wajar sebelumnya."]),
    pasal(8, "Hukum yang Berlaku", ["Hukum yang berlaku bagi Perjanjian ini adalah hukum Negara Republik Indonesia, dan setiap sengketa diselesaikan melalui Pengadilan Negeri Kota Contoh."]),
    pasal(9, "Perlindungan Data Pribadi", ["Para Pihak wajib memproses data pribadi pelanggan sesuai dengan ketentuan peraturan perundang-undangan yang berlaku."]),
    pasal(10, "Hak Kekayaan Intelektual", ["Kepemilikan hasil pekerjaan akan diatur kemudian secara terpisah."]),
    pasal(11, "Keadaan Kahar", ["Pihak yang mengalami Keadaan Kahar wajib memberitahukan dalam waktu yang wajar setelah peristiwa."]),
    pasal(12, "Ketentuan Lain", PENUTUP),
]

CONTRACTS = [
    ("kontrak_a_pelanggaran.docx", A),
    ("kontrak_b_patuh.docx", B),
    ("kontrak_c_campuran.docx", C),
]


def build_docx(paras: list[str], pasals: list[tuple[str, list[str]]], path: Path) -> None:
    doc = Document()
    style = doc.styles["Normal"]
    style.font.name = "Times New Roman"
    style.font.size = Pt(11)
    for p in paras:
        doc.add_paragraph(p)
    for heading, body in pasals:
        h = doc.add_paragraph(heading)
        h.runs[0].bold = True
        for p in body:
            doc.add_paragraph(p)
    for p in TANDA_TANGAN:
        doc.add_paragraph(p)
    doc.save(path)


for filename, pasals in CONTRACTS:
    build_docx(OPENING, pasals, OUT / filename)

KEY = {
    "versi": "0.1",
    "status": "DRAF v0.1 — harus direview role 3 sebelum dipakai sebagai kunci jawaban final",
    "catatan": "PB-01, PB-02, PB-04, PB-05, PB-09, PB-10 adalah aturan deterministik. PB-03, PB-06, PB-07, PB-08 bergantung pada keluaran LLM; untuk empat aturan itu ekspektasi di bawah adalah ekspektasi ideal, bukan hasil pengukuran.",
    "kontrak": [
        {
            "file": "kontrak_a_pelanggaran.docx",
            "profil": "Semua 10 aturan dipicu",
            "harus_muncul": [
                {"rule_id": "PB-01", "pasal": "Pasal 3", "bukti": "60 hari kalender", "sifat": "deterministik"},
                {"rule_id": "PB-02", "pasal": "Pasal 4", "bukti": "10%", "sifat": "deterministik"},
                {"rule_id": "PB-03", "pasal": "Pasal 5", "bukti": "tanpa batas apa pun", "sifat": "llm"},
                {"rule_id": "PB-04", "pasal": "Pasal 6", "bukti": "diperpanjang secara otomatis", "sifat": "deterministik"},
                {"rule_id": "PB-05", "pasal": "Pasal 7", "bukti": "14 hari kalender", "sifat": "deterministik"},
                {"rule_id": "PB-06", "pasal": "Pasal 8", "bukti": "hukum Singapura / arbitrase Singapura", "sifat": "llm"},
                {"rule_id": "PB-07", "pasal": "Pasal 9", "bukti": "data pribadi untuk pemasaran", "sifat": "llm"},
                {"rule_id": "PB-08", "pasal": "Pasal 10", "bukti": "HKI tetap milik Penyedia", "sifat": "llm"},
                {"rule_id": "PB-09", "pasal": "Pasal 11", "bukti": "30 hari kalender", "sifat": "deterministik"},
                {"rule_id": "PB-10", "pasal": "Pasal 2", "bukti": "berakhir 31 Desember 2025 mendahului 1 Maret 2026", "sifat": "deterministik"},
            ],
            "tidak_boleh_muncul": [],
            "perlu_keputusan_manusia": [],
        },
        {
            "file": "kontrak_b_patuh.docx",
            "profil": "Semua aturan dipenuhi (jebakan false positive)",
            "harus_muncul": [],
            "tidak_boleh_muncul": ["PB-01", "PB-02", "PB-04", "PB-05", "PB-09", "PB-10"],
            "perlu_keputusan_manusia": ["PB-03", "PB-06", "PB-07", "PB-08"],
            "catatan": "Empat aturan LLM seharusnya tidak menghasilkan temuan. Kalau muncul, catat sebagai salah alarm.",
        },
        {
            "file": "kontrak_c_campuran.docx",
            "profil": "Campuran — 2 pelanggaran jelas, sisanya patuh atau ambigu",
            "harus_muncul": [
                {"rule_id": "PB-01", "pasal": "Pasal 3", "bukti": "45 hari kalender", "sifat": "deterministik"},
                {"rule_id": "PB-02", "pasal": "Pasal 4", "bukti": "1% per hari tanpa plafon", "sifat": "deterministik"},
            ],
            "tidak_boleh_muncul": ["PB-04", "PB-06", "PB-07", "PB-10"],
            "perlu_keputusan_manusia": ["PB-03", "PB-05", "PB-08", "PB-09"],
            "catatan": "Pasal 5, 7, 10, 11 sengaja ambigu. Versi backend sekarang belum tentu menandainya (mis. Pasal 7 dan 11 tanpa angka hari tidak memicu cek deterministik). Jangan catat sebagai false positive sebelum diputuskan role 3.",
        },
    ],
}

(OUT / "kunci_temuan_v0.json").write_text(json.dumps(KEY, ensure_ascii=False, indent=2), encoding="utf-8")

print("written:")
for p in sorted(OUT.iterdir()):
    print(" ", p.name, p.stat().st_size)
