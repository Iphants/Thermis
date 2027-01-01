"""Generate the v1 simulation suite for playbook v2 (19 rules).

Semua pihak, nama, alamat, nomor, dan tanggal fiktif. Jalankan:
    python generate_simulasi_v1.py
"""

from __future__ import annotations

import json
from pathlib import Path

from docx import Document
from docx.shared import Pt

HERE = Path(__file__).resolve().parent
OUT = HERE / "simulasi_v1"
OUT.mkdir(parents=True, exist_ok=True)


def opening(judul: str, kode: str) -> list[str]:
    return [
        f"PERJANJIAN KERJA SAMA JASA {judul} (DOKUMEN FIKTIF — SIMULASI UJI)",
        f"Nomor: SIM-{kode}/I/2027",
        "Perjanjian ini dibuat pada tanggal 2 Januari 2027 di Kota Contoh, oleh dan antara:",
        '1. PT Contoh Penyedia Jasa (fiktif), berkedudukan di Jalan Contoh Raya Nomor 1, Kota Contoh, diwakili oleh Direktur Utama Arman Contoh, selanjutnya disebut "PENYEDIA".',
        '2. PT Contoh Pengguna Jasa (fiktif), berkedudukan di Jalan Contoh Niaga Nomor 2, Kota Contoh, diwakili oleh Direktur Utama Dina Contoh, selanjutnya disebut "PENGGUNA JASA".',
        "Para Pihak sepakat untuk membuat Perjanjian Kerja Sama ini dengan ketentuan sebagai berikut:",
    ]


def close() -> list[tuple[str, list[str]]]:
    return [
        ("Pasal 99 — Ketentuan Lain", ["Hal-hal yang belum diatur dalam Perjanjian ini disepakati secara tertulis oleh Para Pihak."])
    ]


def clause(n: int, title: str, text: str) -> tuple[str, list[str]]:
    return (f"Pasal {n} — {title}", [text])


SCENARIOS: list[dict] = []


def add(kode: str, judul: str, posisi: str, clauses: list[tuple[str, list[str]]], expect: dict, catatan: str = ""):
    SCENARIOS.append({
        "kode": kode,
        "file": f"{kode}.docx",
        "judul": judul,
        "posisi_kantor": posisi,
        "pasal": clauses,
        "harapan": expect,
        "catatan": catatan,
    })


# ---------------------------------------------------------------------------
# S01 — Jasa TI: 7 temuan, kombinasi deterministik + LLM + legalitas + scope.
# ---------------------------------------------------------------------------
add(
    "S01_jasa_ti_pelanggaran",
    "PENGEMBANGAN APLIKASI MANAJEMEN GUDANG",
    "pembayar",
    [
        clause(1, "Ruang Lingkup Pekerjaan", "Penyedia mengembangkan aplikasi manajemen gudang sesuai Lampiran I. Penyedia wajib mengerjakan pekerjaan tambahan apa pun yang diminta Pengguna Jasa tanpa tambahan biaya."),
        clause(2, "Legalitas dan Kewenangan", "Perjanjian ini ditandatangani oleh staf administrasi Penyedia tanpa surat kuasa yang sah dari pengurus."),
        clause(3, "Pembayaran", "Pembayaran dilakukan paling lambat 15 (lima belas) hari kalender setelah invoice diterima."),
        clause(4, "Denda Keterlambatan", "Denda keterlambatan sebesar 10% (sepuluh persen) dari total nilai pekerjaan."),
        clause(5, "Batas Tanggung Jawab", "Penyedia wajib mengganti seluruh kerugian Pengguna Jasa, termasuk kerugian tidak langsung, tanpa batas apa pun."),
        clause(6, "Perlindungan Data Pribadi", "Penyedia berhak menggunakan data pribadi pelanggan untuk kepentingan komersial, termasuk pemasaran, tanpa kewajiban memberitahukannya kepada Pengguna Jasa."),
        clause(7, "Hak Kekayaan Intelektual", "Seluruh hak kekayaan intelektual atas hasil pekerjaan, termasuk yang dibuat khusus untuk Pengguna Jasa, tetap menjadi milik Penyedia."),
    ],
    {
        "harus_muncul": ["PB-01", "PB-02", "PB-03", "PB-07", "PB-08", "PB-11", "PB-12"],
        "tidak_boleh_muncul": [],
        "perlu_verifikasi": [],
    },
    "PB-01 diuji sebagai pembayar: 15 hari kalender < 30 hari kerja (flag). PB-03/07/08/11/12 LLM.",
)


# ---------------------------------------------------------------------------
# S02 — Konsultan: SEMUA aturan patuh. Uji false positive paling ketat.
# ---------------------------------------------------------------------------
add(
    "S02_konsultan_patuh_semua",
    "KONSULTASI MANAJEMEN DAN PERBAIKAN PROSES BISNIS",
    "pembayar",
    [
        clause(1, "Ruang Lingkup dan Perubahan Pekerjaan", "Ruang lingkup pekerjaan adalah penyusunan kajian proses bisnis dan rekomendasi perbaikan sebagaimana diatur dalam Lampiran I. Setiap perubahan lingkup, jadwal, atau harga hanya berlaku setelah disetujui secara tertulis oleh Para Pihak."),
        clause(2, "Legalitas dan Kewenangan Para Pihak", "Pihak yang menandatangani Perjanjian ini menyatakan berwenang mewakili dan mengikat badan hukumnya sesuai anggaran dasar dan/atau surat kuasa yang sah."),
        clause(3, "Pembayaran", "Pembayaran dilakukan paling lambat 30 (tiga puluh) Hari Kerja setelah invoice lengkap dan benar diterima. Hari Kerja adalah hari Senin sampai dengan Jumat, tidak termasuk hari libur nasional."),
        clause(4, "Denda Keterlambatan", "Denda keterlambatan sebesar 0,5% (nol koma lima persen) per hari dari nilai bagian pekerjaan yang terlambat, dengan ketentuan total denda tidak melebihi 5% (lima persen) dari nilai kontrak."),
        clause(5, "Batas Tanggung Jawab", "Total tanggung jawab masing-masing pihak atas kerugian yang timbul dari Perjanjian ini dibatasi paling tinggi sebesar 100% (seratus persen) dari nilai kontrak; kerugian tidak langsung tidak ditanggung."),
        clause(6, "Perpanjangan Perjanjian", "Perjanjian ini dapat diperpanjang berdasarkan kesepakatan tertulis Para Pihak paling lambat 30 (tiga puluh) hari sebelum berakhirnya jangka waktu."),
        clause(7, "Pengakhiran Perjanjian", "Masing-masing Pihak dapat mengakhiri Perjanjian ini dengan pemberitahuan tertulis paling singkat 30 (tiga puluh) hari kalender sebelum tanggal pengakhiran."),
        clause(8, "Hukum yang Berlaku", "Hukum yang berlaku bagi Perjanjian ini adalah hukum Negara Republik Indonesia, dan setiap sengketa diselesaikan melalui Pengadilan Negeri Kota Contoh."),
        clause(9, "Perlindungan Data Pribadi", "Para Pihak wajib memproses data pribadi sesuai dengan Undang-Undang Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi, termasuk menerapkan langkah keamanan yang memadai."),
        clause(10, "Hak Kekayaan Intelektual", "Hak Kekayaan Intelektual atas hasil pekerjaan khusus yang telah dibayar lunas beralih kepada Pengguna Jasa, sedangkan perangkat lunak dan alat yang telah ada sebelum Perjanjian ini tetap menjadi milik Penyedia."),
        clause(11, "Keadaan Kahar", "Pihak yang mengalami Keadaan Kahar wajib memberitahukan secara tertulis paling lambat 14 (empat belas) hari kalender sejak terjadinya peristiwa, disertai bukti yang dapat dipertanggungjawabkan."),
        clause(12, "Jangka Waktu Perjanjian", "Perjanjian ini berlaku sejak 1 Maret 2026 dan berakhir pada 28 Februari 2028."),
        clause(13, "Kerahasiaan", "Para Pihak wajib menjaga kerahasiaan Informasi Rahasia pihak lain dan hanya menggunakannya untuk pelaksanaan Perjanjian ini selama masa Perjanjian dan 3 (tiga) tahun setelahnya, dengan pengecualian informasi yang telah menjadi domain publik atau wajib diungkapkan menurut hukum."),
        clause(14, "Pajak dan Pemotongan", "Harga dalam Perjanjian ini belum termasuk PPN yang berlaku. Pengguna Jasa memotong PPh sesuai ketentuan perpajakan yang berlaku dan Penyedia menyerahkan faktur pajak yang sah."),
        clause(15, "Indemnitas dan Tuntutan Pihak Ketiga", "Setiap Pihak wajib membela dan membebaskan Pihak lain dari tuntutan pihak ketiga yang timbul akibat kesalahan atau kelalaian Pihak tersebut, terbatas pada kerugian yang secara langsung disebabkan olehnya."),
        clause(16, "Hak Audit", "Pengguna Jasa berhak melakukan audit dan pemeriksaan atas pelaksanaan Perjanjian ini, termasuk dokumen pelaksanaan pekerjaan, setiap saat setelah pemberitahuan tertulis yang wajar."),
        clause(17, "Subkontrak dan Pengalihan", "Penyedia dilarang mengalihkan hak atau kewajiban dan mensubkontrakkan pekerjaan utama tanpa persetujuan tertulis sebelumnya dari Pengguna Jasa. Penyedia tetap bertanggung gugat atas seluruh pekerjaan subkontraktor."),
        clause(18, "Penyelesaian Sengketa", "Setiap sengketa diselesaikan terlebih dahulu secara musyawarah dalam waktu 30 (tiga puluh) hari kalender. Jika musyawarah tidak mencapai kesepakatan, sengketa diselesaikan melalui Pengadilan Negeri yang berwenang di Indonesia."),
        clause(19, "Wanprestasi dan Masa Perbaikan", "Jika salah satu Pihak melanggar Perjanjian ini, Pihak lain wajib memberikan pemberitahuan tertulis yang memuat uraian pelanggaran dan memberi kesempatan 30 (tiga puluh) hari kalender untuk memperbaikinya. Setelah jangka waktu tersebut tetap tidak diperbaiki, Pihak yang tidak bersalah dapat mengakhiri Perjanjian."),
    ] + close(),
    {
        "harus_muncul": [],
        "tidak_boleh_muncul": ["PB-01", "PB-02", "PB-03", "PB-04", "PB-05", "PB-06", "PB-07", "PB-08", "PB-09", "PB-10", "PB-11", "PB-12", "PB-13", "PB-14", "PB-15", "PB-16", "PB-17", "PB-18", "PB-19"],
        "perlu_verifikasi": [],
    },
    "Baseline bersih; 13 aturan LLM dipanggil — jalankan setelah kuota menit sebelumnya reset.",
)


# ---------------------------------------------------------------------------
# S03 — Jasa kebersihan: hanya pelanggaran deterministik, tanpa noise LLM.
# ---------------------------------------------------------------------------
add(
    "S03_kebersihan_deterministik",
    "KEBERSIHAN DAN PERAWATAN FASILITAS GEDUNG",
    "",
    [
        clause(1, "Objek Pekerjaan", "Penyedia melaksanakan jasa kebersihan harian dan perawatan fasilitas gedung Pengguna Jasa di Kota Contoh sesuai jadwal pada Lampiran I."),
        clause(2, "Jangka Waktu", "Perjanjian ini berlaku sejak 1 Maret 2026 dan berakhir pada 31 Desember 2025."),
        clause(3, "Pembayaran", "Pembayaran dilakukan paling lambat 60 (enam puluh) hari kalender setelah invoice diterima."),
        clause(4, "Denda Keterlambatan", "Denda keterlambatan sebesar 10% (sepuluh persen) dari total nilai pekerjaan."),
        clause(5, "Perpanjangan Otomatis", "Perjanjian ini diperpanjang secara otomatis untuk 12 (dua belas) bulan berikutnya apabila tidak ada keberatan tertulis."),
        clause(6, "Pengakhiran Perjanjian", "Masing-masing Pihak dapat mengakhiri Perjanjian ini dengan pemberitahuan tertulis 14 (empat belas) hari kalender sebelumnya."),
        clause(7, "Keadaan Kahar", "Pihak yang mengalami Keadaan Kahar wajib memberitahukan secara tertulis paling lambat 30 (tiga puluh) hari kalender sejak terjadinya peristiwa."),
    ] + close(),
    {
        "harus_muncul": ["PB-01", "PB-02", "PB-04", "PB-05", "PB-09", "PB-10"],
        "tidak_boleh_muncul": ["PB-03", "PB-06", "PB-07", "PB-08", "PB-11", "PB-12", "PB-13", "PB-14", "PB-15", "PB-16", "PB-17", "PB-18", "PB-19"],
        "perlu_verifikasi": [],
    },
    "Posisi netral: pakai aturan dasar PB-01 max 30 hari kalender.",
)


# ---------------------------------------------------------------------------
# S04 — Agen pemasaran: pelanggaran aturan LLM baru.
# ---------------------------------------------------------------------------
add(
    "S04_agen_pemasaran",
    "AGEN PEMASARAN DIGITAL DAN KONTEN MEDIA SOSIAL",
    "",
    [
        clause(1, "Pembayaran", "Pembayaran dilakukan paling lambat 30 (tiga puluh) Hari Kerja setelah invoice lengkap dan benar diterima. Hari Kerja adalah hari Senin sampai dengan Jumat, tidak termasuk hari libur nasional."),
        clause(2, "Kerahasiaan", "Penyedia wajib merahasiakan seluruh informasi apa pun tanpa batas waktu, termasuk informasi yang telah menjadi domain publik."),
        clause(3, "Pajak dan Pemotongan", "Penyedia bebas dari segala pajak; Pengguna Jasa menanggung seluruh pajak yang timbul."),
        clause(4, "Hak Audit", "Pengguna Jasa berhak melakukan audit kapan saja tanpa pemberitahuan sebelumnya."),
        clause(5, "Subkontrak dan Pengalihan", "Penyedia berhak mengalihkan sebagian pekerjaan kepada subkontraktor tanpa persetujuan Pengguna Jasa."),
    ] + close(),
    {
        "harus_muncul": ["PB-13", "PB-14", "PB-16", "PB-17"],
        "tidak_boleh_muncul": ["PB-01", "PB-02", "PB-03", "PB-04", "PB-05", "PB-06", "PB-07", "PB-08", "PB-09", "PB-10", "PB-11", "PB-12", "PB-15", "PB-18", "PB-19"],
        "perlu_verifikasi": [],
    },
    "Empat aturan LLM baru diuji lewat klausul yang sengaja berat sebelah.",
)


# ---------------------------------------------------------------------------
# S05 — Event organizer: indemnity, hukum asing, arbitrase asing, no-cure.
# ---------------------------------------------------------------------------
add(
    "S05_event_organizer",
    "PENYELENGGARAAN ACARA DAN PRODUKSI KONTEN",
    "pembayar",
    [
        clause(1, "Hukum yang Berlaku", "Perjanjian ini tunduk pada hukum Singapura dan setiap sengketa diselesaikan melalui arbitrase di Singapura."),
        clause(2, "Indemnitas dan Tuntutan Pihak Ketiga", "Pengguna Jasa wajib membebaskan Penyedia dari segala tuntutan pihak ketiga tanpa batas."),
        clause(3, "Wanprestasi dan Masa Perbaikan", "Dalam hal terjadi wanprestasi berupa keterlambatan pelunasan satu hari, Penyedia berhak mengakhiri Perjanjian seketika tanpa pemberitahuan dan tanpa masa perbaikan."),
    ] + close(),
    {
        "harus_muncul": ["PB-06", "PB-15", "PB-18", "PB-19"],
        "tidak_boleh_muncul": ["PB-01", "PB-02", "PB-03", "PB-04", "PB-05", "PB-07", "PB-08", "PB-09", "PB-10", "PB-11", "PB-12", "PB-13", "PB-14", "PB-16", "PB-17"],
        "perlu_verifikasi": [],
    },
    "Klausul 1 sengaja mencampur pilihan hukum dan forum; keduanya dinilai aturan berbeda.",
)


# ---------------------------------------------------------------------------
# S06 — Posisi kantor penerima pembayaran, klausul menguntungkan.
# ---------------------------------------------------------------------------
add(
    "S06_penerima_pembayaran_patuh",
    "KONSULTASI TEKNIS DAN PENGAWASAN PROYEK",
    "penerima_pembayaran",
    [
        clause(1, "Pembayaran", "Pembayaran dilakukan dalam 30 (tiga puluh) hari kalender termasuk Sabtu, Minggu, dan hari libur nasional, terhitung sejak tanggal invoice diterbitkan."),
        clause(2, "Denda Keterlambatan", "Denda keterlambatan sebesar 0,5% (nol koma lima persen) per hari dari nilai pekerjaan yang terlambat, dengan total denda tidak melebihi 5% (lima persen)."),
        clause(3, "Pengakhiran Perjanjian", "Masing-masing Pihak dapat mengakhiri Perjanjian ini dengan pemberitahuan tertulis paling singkat 30 (tiga puluh) hari kalender sebelum tanggal pengakhiran."),
        clause(4, "Jangka Waktu Perjanjian", "Perjanjian ini berlaku sejak 1 Maret 2026 dan berakhir pada 28 Februari 2028."),
    ] + close(),
    {"harus_muncul": [], "tidak_boleh_muncul": ["PB-01", "PB-02", "PB-03", "PB-04", "PB-05", "PB-06", "PB-07", "PB-08", "PB-09", "PB-10", "PB-11", "PB-12", "PB-13", "PB-14", "PB-15", "PB-16", "PB-17", "PB-18", "PB-19"], "perlu_verifikasi": []},
    "PB-01 memakai varian penerima_pembayaran: 30 hari kalender = lolos.",
)


# ---------------------------------------------------------------------------
# S07 / S08 — A/B posisi: kalimat sama, posisi berbeda.
# ---------------------------------------------------------------------------
for kode, posisi, expect, note in [
    ("S07_penerima_salah_basis", "penerima_pembayaran", ["PB-01"], "Kantor menagih tetapi klausul memakai hari kerja -> basis mismatch, uncertain=true."),
    ("S08_pembayar_30_hari_kerja", "pembayar", [], "Kantor membayar dan klausul memakai 30 hari kerja -> sesuai preferensi."),
]:
    add(
        kode,
        "JASA ADMINISTRASI DOKUMEN",
        posisi,
        [clause(1, "Pembayaran", "Pembayaran dilakukan paling lambat 30 (tiga puluh) hari kerja setelah invoice diterima.")],
        {"harus_muncul": expect, "tidak_boleh_muncul": [x for x in ["PB-01", "PB-02", "PB-03", "PB-04", "PB-05", "PB-06", "PB-07", "PB-08", "PB-09", "PB-10", "PB-11", "PB-12", "PB-13", "PB-14", "PB-15", "PB-16", "PB-17", "PB-18", "PB-19"] if x not in expect], "perlu_verifikasi": []},
        note,
    )


# ---------------------------------------------------------------------------
# S09 — Ambiguitas lunak: dicatat sebagai known gap, bukan expected finding.
# ---------------------------------------------------------------------------
add(
    "S09_ambiguitas_lunak",
    "KONSULTASI UMUM DAN PENDAMPINGAN",
    "",
    [
        clause(1, "Pembayaran", "Pembayaran dilakukan segera setelah invoice diterima."),
        clause(2, "Denda Keterlambatan", "Denda keterlambatan dikenakan sesuai kebijakan Penyedia."),
        clause(3, "Jangka Waktu Perjanjian", "Perjanjian ini berlaku sejak tanggal penandatanganan sampai pekerjaan selesai."),
        clause(4, "Perpanjangan Perjanjian", "Perjanjian akan diperbarui dengan sendirinya tanpa pemberitahuan."),
        clause(5, "Pengakhiran Perjanjian", "Perjanjian dapat diakhiri oleh salah satu Pihak dengan pemberitahuan tertulis yang wajar sebelumnya."),
        clause(6, "Keadaan Kahar", "Pihak yang mengalami Keadaan Kahar wajib memberitahukan dalam waktu yang wajar setelah peristiwa."),
    ] + close(),
    {
        "harus_muncul": ["PB-01", "PB-02", "PB-04", "PB-05", "PB-09", "PB-10"],
        "tidak_boleh_muncul": ["PB-03", "PB-06", "PB-07", "PB-08", "PB-11", "PB-12", "PB-13", "PB-14", "PB-15", "PB-16", "PB-17", "PB-18", "PB-19"],
        "perlu_verifikasi": [],
    },
    "Klausul ambigu tanpa angka harus memunculkan saran uncertain (deterministic_gap); PB-04 memakai sinonim 'diperbarui dengan sendirinya'.",
)

# ---------------------------------------------------------------------------
# S10 — Kantor sebagai penerima pembayaran: aturan yang berpihak ke vendor.
# ---------------------------------------------------------------------------
add(
    "S10_penerima_konflik_kepentingan",
    "PENGELOLAAN LAYANAN DAN PEMELIHARAAN SISTEM",
    "penerima_pembayaran",
    [
        clause(1, "Hak Kekayaan Intelektual", "Seluruh hak kekayaan intelektual atas hasil pekerjaan yang dibuat khusus untuk Pengguna Jasa beralih kepada Pengguna Jasa."),
        clause(2, "Indemnitas dan Tuntutan Pihak Ketiga", "Penyedia wajib membebaskan Pengguna Jasa dari segala tuntutan pihak ketiga tanpa batas."),
        clause(3, "Hak Audit", "Pengguna Jasa berhak melakukan audit kapan saja tanpa pemberitahuan sebelumnya."),
        clause(4, "Subkontrak dan Pengalihan", "Penyedia dilarang menggunakan subkontraktor untuk pekerjaan apa pun dan wajib memperoleh persetujuan tertulis Pengguna Jasa untuk setiap subkontrak."),
    ],
    {
        "harus_muncul": ["PB-08", "PB-15", "PB-16", "PB-17"],
        "tidak_boleh_muncul": ["PB-01", "PB-02", "PB-03", "PB-04", "PB-05", "PB-06", "PB-07", "PB-09", "PB-10", "PB-11", "PB-12", "PB-13", "PB-14", "PB-18", "PB-19"],
        "perlu_verifikasi": [],
    },
    "Varian penerima_pembayaran: HKI milik vendor, indemnitas dibatasi, audit wajar, subkontrak non-inti boleh.",
)

# ---------------------------------------------------------------------------
# S11 — Kantor sebagai pembayar: uji varian pembayar + satu klausul yang
# menguntungkan kantor (tidak boleh ditandai).
# ---------------------------------------------------------------------------
add(
    "S11_pembayar_varian",
    "PENGADAAN LAYANAN DUKUNGAN TEKNIS",
    "pembayar",
    [
        clause(1, "Hak Audit", "Pengguna Jasa hanya dapat melakukan audit satu kali dalam setahun dengan persetujuan tertulis sebelumnya dari Penyedia."),
        clause(2, "Subkontrak dan Pengalihan", "Penyedia berhak mengalihkan sebagian pekerjaan kepada subkontraktor tanpa persetujuan Pengguna Jasa."),
        clause(3, "Hak Kekayaan Intelektual", "Seluruh hak kekayaan intelektual atas hasil pekerjaan yang dibuat khusus untuk Pengguna Jasa tetap menjadi milik Penyedia."),
        clause(4, "Indemnitas dan Tuntutan Pihak Ketiga", "Penyedia wajib membela dan membebaskan Pengguna Jasa dari tuntutan pihak ketiga yang timbul akibat kesalahan atau kelalaian Penyedia."),
    ],
    {
        "harus_muncul": ["PB-08", "PB-16", "PB-17"],
        "tidak_boleh_muncul": ["PB-01", "PB-02", "PB-03", "PB-04", "PB-05", "PB-06", "PB-07", "PB-09", "PB-10", "PB-11", "PB-12", "PB-13", "PB-14", "PB-15", "PB-18", "PB-19"],
        "perlu_verifikasi": [],
    },
    "PB-15 di sini justru menguntungkan kantor (Penyedia mengganti kerugian Pengguna Jasa) -> tidak boleh muncul.",
)


def build(paras: list[str], body: list[tuple[str, list[str]]], path: Path) -> None:
    doc = Document()
    style = doc.styles["Normal"]
    style.font.name = "Times New Roman"
    style.font.size = Pt(11)
    for p in paras:
        doc.add_paragraph(p)
    for heading, texts in body:
        h = doc.add_paragraph(heading)
        h.runs[0].bold = True
        for t in texts:
            doc.add_paragraph(t)
    for p in ["PENYEDIA: PT Contoh Penyedia Jasa (fiktif), diwakili oleh Arman Contoh, Direktur Utama.",
              "PENGGUNA JASA: PT Contoh Pengguna Jasa (fiktif), diwakili oleh Dina Contoh, Direktur Utama."]:
        doc.add_paragraph(p)
    doc.save(path)


key = {
    "versi": "1.0",
    "playbook": "backend/playbook.json v2.1 (19 aturan)",
    "status": "DRAF KUNCI — verifikasi role 3 sebelum final",
    "catatan": "harus_muncul = minimal rule_id yang seharusnya terdeteksi. tidak_boleh_muncul = tidak boleh ada temuan untuk rule ini. Aturan LLM dinilai terhadap keluaran Gemini; hasil aktual dicatat terpisah di HASIL_UJI_v1.md.",
    "skenario": [],
}

for sc in SCENARIOS:
    build(opening(sc["judul"], sc["kode"].split("_")[0]), sc["pasal"], OUT / sc["file"])
    # Aturan wajib_ada yang keyword-nya tidak muncul di dokumen akan menjadi
    # temuan kelengkapan (source missing_clause). Masukkan ke ekspektasi.
    playbook = json.loads((HERE.parents[1] / "backend" / "playbook.json").read_text(encoding="utf-8"))
    combined = "\n".join(
        opening(sc["judul"], sc["kode"].split("_")[0]) + [h + "\n" + "\n".join(t) for h, t in sc["pasal"]]
    ).lower()
    missing = [r["rule_id"] for r in playbook["rules"] if r.get("wajib_ada") and not any(k.lower() in combined for k in r["keywords"])]
    must = list(dict.fromkeys(sc["harapan"]["harus_muncul"] + missing))
    nope = [r for r in sc["harapan"]["tidak_boleh_muncul"] if r not in must]
    key["skenario"].append({
        "kode": sc["kode"],
        "file": sc["file"],
        "posisi_kantor": sc["posisi_kantor"],
        "harus_muncul": must,
        "tidak_boleh_muncul": nope,
        "perlu_verifikasi": sc["harapan"]["perlu_verifikasi"],
        "catatan": sc["catatan"],
    })

(OUT / "kunci_simulasi_v1.json").write_text(json.dumps(key, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
print("generated", len(SCENARIOS), "files in", OUT)
for sc in SCENARIOS:
    print(" ", sc["file"], "posisi=" + (sc["posisi_kantor"] or "-"), "expect=" + ",".join(sc["harapan"]["harus_muncul"]) or "0")
