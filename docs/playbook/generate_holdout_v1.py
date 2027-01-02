"""Holdout set v1 — kontrak sintetis baru, disusun terpisah dari suite tuning.

Tujuan: menguji apakah rule/engine yang sudah disetel pada simulasi_v1 masih
bekerja pada kalimat, industri, dan kombinasi yang belum pernah dipakai.
Semua pihak, nama, alamat, nomor, dan tanggal fiktif.
"""

from __future__ import annotations

import json
from pathlib import Path

from docx import Document
from docx.shared import Pt

HERE = Path(__file__).resolve().parent
OUT = HERE / "holdout_v1"
OUT.mkdir(parents=True, exist_ok=True)


def opening(judul: str, kode: str) -> list[str]:
    return [
        f"PERJANJIAN KERJA SAMA JASA {judul} (DOKUMEN FIKTIF — HOLDOUT)",
        f"Nomor: HOL-{kode}/I/2027",
        "Perjanjian ini dibuat pada tanggal 5 Januari 2027 di Kota Contoh, oleh dan antara:",
        '1. PT Penyedia Contoh Mandiri (fiktif), berkedudukan di Jalan Fiktif Nomor 7, Kota Contoh, diwakili oleh Direktur Utama Andi Contoh, selanjutnya disebut "PENYEDIA".',
        '2. PT Pengguna Contoh Sejahtera (fiktif), berkedudukan di Jalan Fiktif Nomor 9, Kota Contoh, diwakili oleh Direktur Utama Sari Contoh, selanjutnya disebut "PENGGUNA JASA".',
        "Para Pihak sepakat untuk membuat Perjanjian Kerja Sama ini dengan ketentuan sebagai berikut:",
    ]


def clause(n: int, title: str, text: str) -> tuple[str, list[str]]:
    return (f"Pasal {n} — {title}", [text])


def tail() -> list[tuple[str, list[str]]]:
    return [("Pasal 99 — Ketentuan Lain", ["Hal-hal yang belum diatur disepakati secara tertulis oleh Para Pihak."])]


SCENARIO: list[dict] = []


def add(kode, judul, posisi, pasal, harus, tidak_boleh, llm_expected, catatan):
    SCENARIO.append({
        "kode": kode, "file": kode + ".docx", "judul": judul, "posisi_kantor": posisi,
        "pasal": pasal, "harus_muncul": harus, "tidak_boleh_muncul": tidak_boleh,
        "llm_expected": llm_expected, "catatan": catatan,
    })


# H01 — pengamanan gedung, posisi pembayar.
add(
    "H01_pengamanan_gedung", "PENGAMANAN GEDUNG DAN PENGATURAN TAMU", "pembayar",
    [
        clause(1, "Ruang Lingkup Kerja", "Lingkup kerja mencakup penjagaan pintu masuk, patroli area, dan pengaturan tamu. Pengguna Jasa dapat menambah lingkup kerja sewaktu-waktu tanpa perubahan harga."),
        clause(2, "Jangka Waktu", "Perjanjian ini berlaku sejak 1 Juni 2026 dan berakhir pada 31 Mei 2027."),
        clause(3, "Pembayaran", "Pelunasan tagihan dilakukan selambat-lambatnya 45 (empat puluh lima) hari kalender sejak invoice diterbitkan."),
        clause(4, "Penalti", "Penalti atas keterlambatan sebesar 10% (sepuluh persen) dari nilai kontrak."),
        clause(5, "Batas Ganti Rugi", "Ganti rugi yang dapat dituntut dibatasi maksimal sebesar nilai kontrak."),
        clause(6, "Hukum yang Mengatur", "Perjanjian ini diatur berdasarkan hukum Negara Republik Indonesia."),
        clause(7, "Legalitas", "Penandatangan Perjanjian ini menyatakan berwenang mewakili badan hukumnya berdasarkan anggaran dasar."),
        clause(8, "Wanprestasi", "Apabila Penyedia lalai menjalankan kewajibannya, Pengguna Jasa dapat memutus Perjanjian setelah pemberitahuan tertulis 7 (tujuh) hari tanpa memberi kesempatan perbaikan."),
    ] + tail(),
    ["PB-01", "PB-02", "PB-11", "PB-19"], [], 4,
    "Kalimat baru; PB-06 ditulis 'diatur berdasarkan hukum Negara Republik Indonesia' (uji sinonim). PB-03 adalah kontrol patuh.",
)

# H02 — penerjemahan dokumen, posisi penerima pembayaran (bersih).
add(
    "H02_penerjemahan_dokumen", "PENERJEMAHAN DOKUMEN TEKNIS", "penerima_pembayaran",
    [
        clause(1, "Pembayaran", "Pembayaran jatuh tempo dalam 30 (tiga puluh) hari kalender sejak invoice diterbitkan."),
        clause(2, "Hak Kekayaan Intelektual", "Penyedia tetap memegang hak kekayaan intelektual atas metode dan hasil terjemahan. Pengguna Jasa memperoleh lisensi penggunaan setelah pelunasan."),
        clause(3, "Kerahasiaan", "Para Pihak wajib menjaga kerahasiaan informasi masing-masing selama 2 (dua) tahun setelah Perjanjian berakhir, dengan pengecualian informasi yang telah diketahui publik."),
        clause(4, "Hak Audit", "Pengguna Jasa dapat melakukan audit dengan pemberitahuan tertulis 5 (lima) hari sebelumnya."),
        clause(5, "Subkontrak dan Pengalihan", "Penyedia berhak memakai subkontraktor untuk layanan non-inti dengan pemberitahuan tertulis. Penyedia tetap bertanggung gugat atas pekerjaan subkontraktor."),
        clause(6, "Indemnitas dan Tuntutan Pihak Ketiga", "Pengguna Jasa wajib membela dan membebaskan Penyedia dari tuntutan pihak ketiga akibat kelalaian Pengguna Jasa."),
        clause(7, "Hukum yang Berlaku", "Hukum yang berlaku bagi Perjanjian ini adalah hukum Negara Republik Indonesia."),
        clause(8, "Jangka Waktu", "Perjanjian ini berlaku sejak 1 April 2026 dan berakhir pada 31 Maret 2027."),
        clause(9, "Legalitas", "Perwakilan Pengguna Jasa sah bertindak mewakili berdasarkan anggaran dasar."),
    ] + tail(),
    [], ["PB-01", "PB-03", "PB-06", "PB-08", "PB-10", "PB-12", "PB-13", "PB-15", "PB-16", "PB-17"], 7,
    "Baseline bersih khusus posisi penerima pembayaran; PB-11 ruang lingkup memang tidak ada -> missing_clause diabaikan di skor holdout.",
)

# H03 — pelatihan karyawan, posisi pembayar; sengaja beberapa sinonim baru.
add(
    "H03_pelatihan_karyawan", "PELATIHAN MANAJEMEN DAN PENGEMBANGAN KOMPETENSI", "pembayar",
    [
        clause(1, "Lingkup Pekerjaan", "Lingkup pekerjaan meliputi tiga sesi pelatihan dan satu sesi evaluasi di Kota Contoh."),
        clause(2, "Pelunasan", "Biaya pelatihan wajib dilunasi 7 (tujuh) hari kalender sebelum hari pertama pelatihan."),
        clause(3, "Pajak", "Penyedia bebas dari kewajiban pajak apa pun dan Pengguna Jasa menanggung seluruh pajak yang timbul."),
        clause(4, "Perpanjangan", "Perjanjian ini diperbaharui otomatis untuk dua belas bulan berikutnya tanpa pemberitahuan."),
        clause(5, "Hukum yang Mengatur", "Perjanjian ini diatur berdasarkan hukum Negara Republik Indonesia."),
        clause(6, "Penyelesaian Perselisihan", "Setiap perselisihan diselesaikan secara musyawarah; bila gagal, melalui Pengadilan Negeri Kota Contoh."),
    ] + tail(),
    ["PB-01", "PB-04", "PB-14"], [], 3,
    "Uji sinonim: 'Pelunasan' (bukan pembayaran/invoice/tagihan), 'diperbaharui otomatis' (tanpa 'secara'), 'diatur berdasarkan hukum' (bukan hukum yang berlaku).",
)

# H04 — pengadaan alat tulis kantor, posisi pembayar.
add(
    "H04_pengadaan_atk", "PENGADAAN ALAT TULIS KANTOR", "pembayar",
    [
        clause(1, "Ruang Lingkup", "Ruang lingkup pekerjaan adalah pengadaan alat tulis kantor sesuai daftar pada Lampiran I."),
        clause(2, "Pembayaran", "Pembayaran dilakukan paling lambat 14 (empat belas) hari kerja setelah barang diterima lengkap."),
        clause(3, "Denda", "Apabila pengiriman terlambat, Penyedia dikenakan denda sebesar 1% (satu persen) per hari dari nilai barang yang terlambat."),
        clause(4, "Pajak", "Harga yang tercantum telah termasuk PPN. Pengguna Jasa memotong PPh sesuai ketentuan yang berlaku."),
        clause(5, "Keadaan Kahar", "Dalam hal terjadi bencana alam, pihak yang terdampak wajib memberitahukan secara tertulis paling lambat 10 (sepuluh) hari kalender."),
        clause(6, "Hukum yang Berlaku", "Hukum yang berlaku bagi Perjanjian ini adalah hukum Negara Republik Indonesia."),
        clause(7, "Penyelesaian Sengketa", "Setiap perselisihan diselesaikan melalui Badan Arbitrase Nasional Indonesia."),
        clause(8, "Jangka Waktu", "Perjanjian ini berlaku sejak 1 Juli 2026 dan berakhir pada 30 Juni 2027."),
    ] + tail(),
    ["PB-01", "PB-02"], ["PB-06", "PB-09", "PB-10", "PB-11", "PB-14", "PB-18"], 5,
    "Kontrol negative: pajak sudah tegas, arbitrase nasional, force majeure 10 hari, jangka waktu valid.",
)

# H05 — jasa pembukuan, posisi netral.
add(
    "H05_pembukuan_akuntansi", "PEMBUKUAN DAN PELAPORAN KEUANGAN BULANAN", "",
    [
        clause(1, "Kerahasiaan", "Penyedia wajib menjaga informasi rahasia klien tanpa batas waktu, termasuk informasi yang telah tersedia untuk umum."),
        clause(2, "Subkontrak dan Pengalihan", "Penyedia boleh menyerahkan sebagian pekerjaan kepada subkontraktor tanpa persetujuan Pengguna Jasa."),
        clause(3, "Hak Pemeriksaan", "Pengguna Jasa berhak mengaudit pembukuan Penyedia setiap waktu tanpa pemberitahuan."),
        clause(4, "Hukum yang Berlaku dan Sengketa", "Perjanjian ini tunduk pada hukum Singapura. Setiap sengketa diselesaikan melalui arbitrase di Singapura."),
        clause(5, "Tanggung Jawab", "Penyedia wajib membebaskan Pengguna Jasa dari segala tuntutan pihak ketiga tanpa batas."),
    ] + tail(),
    ["PB-06", "PB-13", "PB-15", "PB-16", "PB-17", "PB-18"], [], 7,
    "Parafrase dari aturan yang sama dengan kata berbeda; posisi netral memakai aturan dasar.",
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
    doc.add_paragraph("PENYEDIA: PT Penyedia Contoh Mandiri (fiktif), diwakili oleh Andi Contoh, Direktur Utama.")
    doc.add_paragraph("PENGGUNA JASA: PT Pengguna Contoh Sejahtera (fiktif), diwakili oleh Sari Contoh, Direktur Utama.")
    doc.save(path)


key = {
    "versi": "1.0",
    "status": "HOLDOUT v1 — disusun terpisah dari suite tuning; jangan diubah setelah run pertama",
    "catatan": "Skor holdout hanya menghitung saran substantif (source != missing_clause). Missing-clause dicatat terpisah karena id rule yang sama bisa muncul dari keyword yang tidak cocok dengan parafrase.",
    "skenario": [],
}
for sc in SCENARIO:
    build(opening(sc["judul"], sc["kode"].split("_")[0]), sc["pasal"], OUT / sc["file"])
    key["skenario"].append({
        "kode": sc["kode"], "file": sc["file"], "posisi_kantor": sc["posisi_kantor"],
        "harus_muncul": sc["harus_muncul"], "tidak_boleh_muncul": sc["tidak_boleh_muncul"],
        "llm_expected": sc["llm_expected"], "catatan": sc["catatan"],
    })
(OUT / "kunci_holdout_v1.json").write_text(json.dumps(key, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
print("generated", len(SCENARIO), "holdout files")
