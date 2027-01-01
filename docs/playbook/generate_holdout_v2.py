"""Holdout set v2 — kontrak sintetis baru, dibuat setelah perbaikan hasil holdout v1.
Semua nama, alamat, nomor, tanggal fiktif.
"""

from __future__ import annotations

import json
from pathlib import Path

from docx import Document
from docx.shared import Pt

HERE = Path(__file__).resolve().parent
OUT = HERE / "holdout_v2"
OUT.mkdir(parents=True, exist_ok=True)


def opening(judul: str, kode: str) -> list[str]:
    return [
        f"PERJANJIAN KERJA SAMA JASA {judul} (DOKUMEN FIKTIF — HOLDOUT 2)",
        f"Nomor: HD2-{kode}/I/2027",
        "Perjanjian ini dibuat pada tanggal 6 Januari 2027 di Kota Contoh, oleh dan antara:",
        '1. PT Mitra Contoh Teknologi (fiktif), berkedudukan di Jalan Contoh Lima Nomor 5, Kota Contoh, diwakili oleh Direktur Utama Rudi Contoh, selanjutnya disebut "PENYEDIA".',
        '2. PT Niaga Contoh Abadi (fiktif), berkedudukan di Jalan Contoh Enam Nomor 6, Kota Contoh, diwakili oleh Direktur Utama Wulan Contoh, selanjutnya disebut "PENGGUNA JASA".',
        "Para Pihak sepakat untuk membuat Perjanjian Kerja Sama ini dengan ketentuan sebagai berikut:",
    ]


def clause(n: int, title: str, text: str):
    return (f"Pasal {n} — {title}", [text])


def close():
    return [("Pasal 99 — Ketentuan Lain", ["Hal-hal yang belum diatur disepakati secara tertulis oleh Para Pihak."])]


SCENARIO: list[dict] = []


def add(kode, judul, posisi, pasal, harus, llm_expected, catatan):
    SCENARIO.append({"kode": kode, "file": kode + ".docx", "judul": judul, "posisi_kantor": posisi,
                     "pasal": pasal, "harus_muncul": harus, "llm_expected": llm_expected, "catatan": catatan})


# G01 — pengelolaan parkir, posisi pembayar, baseline bersih (kecuali PB-11 dst yang tidak relevan).
add(
    "G01_pengelolaan_parkir", "PENGELOLAAN AREA PARKIR DAN PENGATURAN KENDARAAN", "pembayar",
    [
        clause(1, "Ruang Lingkup", "Ruang lingkup pekerjaan meliputi pengelolaan area parkir dan pengaturan kendaraan masuk. Perubahan lingkup wajib disetujui tertulis dan disesuaikan tarifnya."),
        clause(2, "Pembayaran", "Tagihan dilunasi paling lambat 30 (tiga puluh) hari kerja setelah invoice diterima lengkap."),
        clause(3, "Denda Keterlambatan", "Apabila kewajiban membayar dilanggar, dikenakan denda 0,5% per hari dengan total tidak melebihi 5% dari nilai kontrak."),
        clause(4, "Kerahasiaan", "Para Pihak menjaga kerahasiaan informasi yang bersifat rahasia selama 2 tahun, kecuali informasi publik atau informasi yang wajib diungkapkan menurut hukum."),
        clause(5, "Legalitas", "Pihak yang menandatangani Perjanjian ini bertindak mewakili badan hukum berdasarkan surat kuasa yang sah."),
        clause(6, "Jangka Waktu", "Perjanjian ini berlaku sejak 1 Agustus 2026 dan berakhir pada 31 Juli 2027."),
        clause(7, "Pajak", "Harga belum termasuk PPN. Faktur pajak diterbitkan oleh Penyedia dan PPh dipotong oleh Pengguna Jasa."),
        clause(8, "Hukum yang Berlaku", "Perjanjian ini diatur berdasarkan hukum Negara Republik Indonesia."),
    ] + close(),
    [], 5,
    "Baseline bersih dengan sinonim: diatur berdasarkan hukum, kerahasiaan 2 tahun, surat kuasa.",
)

# G02 — penulisan konten, posisi penerima pembayaran, pelanggaran posisi.
add(
    "G02_penulisan_konten", "PENULISAN KONTEN DAN ARTIKEL DIGITAL", "penerima_pembayaran",
    [
        clause(1, "Pembayaran", "Pembayaran dilakukan selambat-lambatnya 45 (empat puluh lima) hari kalender setelah invoice diterbitkan."),
        clause(2, "Hak Kekayaan Intelektual", "Seluruh hak kekayaan intelektual atas naskah yang dibuat khusus untuk Pengguna Jasa beralih kepada Pengguna Jasa setelah pelunasan."),
        clause(3, "Hak Audit", "Pengguna Jasa dapat mengaudit Penyedia kapan pun tanpa pemberitahuan."),
        clause(4, "Kerahasiaan", "Penyedia wajib merahasiakan informasi rahasia tanpa batas waktu, termasuk informasi yang telah tersedia untuk umum."),
        clause(5, "Indemnitas dan Tuntutan Pihak Ketiga", "Penyedia wajib membebaskan Pengguna Jasa dari segala tuntutan pihak ketiga tanpa batas."),
        clause(6, "Subkontrak dan Pengalihan", "Penyedia dilarang memakai subkontraktor untuk pekerjaan apa pun."),
    ] + close(),
    ["PB-01", "PB-08", "PB-13", "PB-15", "PB-16", "PB-17"], 5,
    "Varian penerima pembayaran; PB-01 karena 45 hari kalender melebihi maks 30 hari kalender.",
)

# G03 — perawatan AC, posisi netral, uji deterministik + sinonim.
add(
    "G03_perawatan_ac", "PERAWATAN DAN PERBAIKAN BERKALA PENDINGIN UDARA", "",
    [
        clause(1, "Pembayaran", "Pembayaran wajib dilakukan 100% di muka sebelum pekerjaan dimulai."),
        clause(2, "Denda Keterlambatan", "Keterlambatan Penyedia dikenakan denda 2% per hari tanpa batas."),
        clause(3, "Perpanjangan", "Perjanjian diperbaharui otomatis 12 bulan."),
        clause(4, "Pengakhiran Perjanjian", "Perjanjian dapat diputus oleh Penyedia dengan pemberitahuan tertulis 3 (tiga) hari."),
        clause(5, "Keadaan Kahar", "Bencana alam yang membuat pekerjaan terhenti harus diberitahukan paling lambat 30 hari sejak kejadian."),
        clause(6, "Jangka Waktu Perjanjian", "Perjanjian ini berlaku sejak 31 Desember 2026 dan berakhir pada 1 Januari 2026."),
        clause(7, "Hukum yang Berlaku", "Perjanjian ini tunduk pada hukum Singapura."),
        clause(8, "Penyelesaian Sengketa", "Setiap sengketa diselesaikan melalui arbitrase di Jakarta."),
    ] + close(),
    ["PB-01", "PB-02", "PB-04", "PB-05", "PB-06", "PB-09", "PB-10"], 2,
    "PB-01 diharapkan uncertain (tidak ada angka hari); PB-18 seharusnya lolos karena arbitrase Indonesia.",
)

# G04 — pengelolaan arsip, posisi pembayar, aturan baru + PDP.
add(
    "G04_pengelolaan_arsip", "PENGELOLAAN ARSIP DAN DOKUMEN ELEKTRONIK", "pembayar",
    [
        clause(1, "Perlindungan Data Pribadi", "Penyedia dapat memindahkan data pribadi pelanggan ke negara lain tanpa pemberitahuan."),
        clause(2, "Batas Tanggung Jawab", "Tanggung jawab Penyedia atas kerugian langsung Pengguna Jasa tidak dibatasi."),
        clause(3, "Hak Kekayaan Intelektual", "Kepemilikan perangkat lunak yang dibuat khusus untuk Pengguna Jasa tetap pada Penyedia."),
        clause(4, "Wanprestasi", "Penyedia dapat mengakhiri Perjanjian seketika tanpa pemberitahuan bila terjadi cidera janji oleh Pengguna Jasa."),
        clause(5, "Pajak", "Semua pajak yang timbul menjadi tanggungan Pengguna Jasa."),
        clause(6, "Subkontrak dan Pengalihan", "Penyedia boleh mengalihkan pekerjaan kepada subkontraktor tanpa persetujuan tertulis Pengguna Jasa."),
        clause(7, "Hak Audit", "Pengguna Jasa berhak memeriksa catatan Penyedia setiap saat tanpa pemberitahuan."),
    ] + close(),
    ["PB-03", "PB-07", "PB-08", "PB-14", "PB-17", "PB-19"], 7,
    "PB-16 adalah kontrol negatif untuk posisi pembayar: hak audit luas tidak boleh ditandai.",
)


def build(paras, body, path):
    doc = Document()
    st = doc.styles["Normal"]
    st.font.name = "Times New Roman"
    st.font.size = Pt(11)
    for p in paras:
        doc.add_paragraph(p)
    for heading, texts in body:
        h = doc.add_paragraph(heading)
        h.runs[0].bold = True
        for t in texts:
            doc.add_paragraph(t)
    doc.save(path)


key = {"versi": "1.0", "status": "HOLDOUT v2 — dibuat setelah perbaikan holdout v1; jalankan sekali", "catatan": "Skor substantif mengabaikan missing_clause; missing dicatat terpisah.", "skenario": []}
for sc in SCENARIO:
    build(opening(sc["judul"], sc["kode"].split("_")[0]), sc["pasal"], OUT / sc["file"])
    key["skenario"].append({k: sc[k] for k in ["kode", "file", "posisi_kantor", "harus_muncul", "llm_expected", "catatan"]})
(OUT / "kunci_holdout_v2.json").write_text(json.dumps(key, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
print("generated", len(SCENARIO), "holdout v2 files")
