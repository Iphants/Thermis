"""Jalankan simulasi_v1 terhadap server Thermis lokal + Gemini.

Contoh:
    python qa_gemini_v1.py --base-url http://127.0.0.1:18080

Script:
- mengirim tiap .docx sebagai multipart ke POST /api/review,
- membaca event NDJSON, mencatat saran dan pemanggilan LLM,
- mengatur jeda agar tidak melewati batas free tier 15 request/menit,
- menulis hasil mentah ke simulasi_v1/hasil_uji_v1.json.
"""

from __future__ import annotations

import argparse
import json
import time
import uuid
from collections import deque
from datetime import datetime, timezone
from pathlib import Path
from urllib.request import Request, urlopen

HERE = Path(__file__).resolve().parent
OUT = HERE / "simulasi_v1"

# Jumlah panggilan LLM yang diharapkan dari keyword matching (playbook v2.0).
LLM_CALLS = {
    "S01_jasa_ti_pelanggaran": 5,
    "S02_konsultan_patuh_semua": 14,
    "S03_kebersihan_deterministik": 0,
    "S04_agen_pemasaran": 4,
    "S05_event_organizer": 4,
    "S06_penerima_pembayaran_patuh": 0,
    "S07_penerima_salah_basis": 0,
    "S08_pembayar_30_hari_kerja": 0,
    "S09_ambiguitas_lunak": 0,
    "S10_penerima_konflik_kepentingan": 4,
    "S11_pembayar_varian": 4,
}


def multipart(fields: dict[str, str], file_path: Path) -> tuple[bytes, str]:
    boundary = "----ThermisQA" + uuid.uuid4().hex
    lines: list[bytes] = []
    for name, value in fields.items():
        lines += [
            f"--{boundary}".encode(),
            f'Content-Disposition: form-data; name="{name}"'.encode(),
            b"",
            value.encode("utf-8"),
        ]
    lines += [
        f"--{boundary}".encode(),
        f'Content-Disposition: form-data; name="file"; filename="{file_path.name}"'.encode(),
        b"Content-Type: application/vnd.openxmlformats-officedocument.wordprocessingml.document",
        b"",
        file_path.read_bytes(),
        f"--{boundary}--".encode(),
        b"",
    ]
    return b"\r\n".join(lines), f"multipart/form-data; boundary={boundary}"


def review(base_url: str, file_path: Path, posisi: str, timeout: int = 300) -> dict:
    fields = {"playbook_id": "umum-jasa"}
    if posisi:
        fields["posisi_kantor"] = posisi
    body, content_type = multipart(fields, file_path)
    req = Request(
        base_url.rstrip("/") + "/api/review",
        data=body,
        headers={"Content-Type": content_type},
        method="POST",
    )
    started = time.time()
    start_iso = datetime.now(timezone.utc).isoformat()
    suggestions: list[dict] = []
    llm_calls = 0
    errors: list[str] = []
    steps = 0
    done = None
    with urlopen(req, timeout=timeout) as resp:
        for raw in resp:
            line = raw.decode("utf-8", errors="replace").strip()
            if not line:
                continue
            try:
                ev = json.loads(line)
            except Exception:
                errors.append("non-JSON stream line: " + line[:200])
                continue
            typ = ev.get("type")
            data = ev.get("data")
            if typ == "suggestion":
                suggestions.append({
                    "rule_id": data.get("rule_id"),
                    "topic": data.get("topic"),
                    "title": data.get("title"),
                    "severity": data.get("severity"),
                    "uncertain": data.get("uncertain", False),
                    "source": data.get("source"),
                    "quote": data.get("quote"),
                    "reason": data.get("reason"),
                    "proposed_text": data.get("proposed_text"),
                    "clause_id": data.get("clause_id"),
                })
            elif typ == "agent_step":
                steps += 1
                if data.get("tool_name") == "cek_playbook" and data.get("status") == "running":
                    llm_calls += 1
            elif typ == "error":
                errors.append(str(data))
            elif typ == "done":
                done = data
    return {
        "started_at": start_iso,
        "duration_s": round(time.time() - started, 2),
        "suggestions": suggestions,
        "llm_calls_observed": llm_calls,
        "agent_steps": steps,
        "errors": errors,
        "done": done,
    }


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-url", default="http://127.0.0.1:18080")
    ap.add_argument("--only", default="", help="comma-separated kode")
    args = ap.parse_args()
    key = json.loads((OUT / "kunci_simulasi_v1.json").read_text(encoding="utf-8"))
    only = {x.strip() for x in args.only.split(",") if x.strip()}
    scenarios = key["skenario"]
    # Deterministik dulu (0 panggilan LLM), lalu yang memakai LLM.
    scenarios.sort(key=lambda x: LLM_CALLS.get(x["kode"], 0))
    # Untuk skenario LLM, urutkan dari yang paling sedikit agar mudah dijadwalkan.
    results_path = OUT / "hasil_uji_v1.json"
    if results_path.exists():
        payload = json.loads(results_path.read_text(encoding="utf-8"))
        results = payload.get("hasil", {})
    else:
        payload = {"versi": "1.0", "model": "menunggu-run", "mulai": None, "hasil": {}}
        results = {}
    window: deque[float] = deque()
    for sk in scenarios:
        code = sk["kode"]
        if only and code not in only:
            continue
        n = LLM_CALLS.get(code, 0)
        if n:
            now = time.time()
            while window and now - window[0] > 61:
                window.popleft()
            # Sisakan ruang; batas free tier 15 request/menit. Pakai 14 agar aman.
            while len(window) + n > 14:
                wait = 61 - (time.time() - window[0]) + 1
                if wait > 0:
                    print(f"  [rate-limit] tunggu {wait:.0f}s sebelum {code} (butuh {n} panggilan)...", flush=True)
                    time.sleep(wait)
                now = time.time()
                while window and now - window[0] > 61:
                    window.popleft()
        print(f"[run] {code} posisi={sk.get('posisi_kantor') or '-'} target_llm={n} ...", flush=True)
        try:
            res = review(args.base_url, OUT / sk["file"], sk.get("posisi_kantor", ""))
        except Exception as e:  # noqa: BLE001
            print("  ERROR:", repr(e))
            results[code] = {"error": repr(e)}
            continue
        if res["llm_calls_observed"]:
            now = time.time()
            for _ in range(res["llm_calls_observed"]):
                window.append(now)
        results[code] = res
        got = sorted({s["rule_id"] for s in res["suggestions"] if s.get("rule_id")})
        expected = sorted(set(sk["harap_muncul"] if "harap_muncul" in sk else sk["harus_muncul"]))
        print(f"  durasi={res['duration_s']}s llm={res['llm_calls_observed']} saran={len(res['suggestions'])} errors={len(res['errors'])}")
        print("  detected:", ",".join(got) or "-")
        print("  expected:", ",".join(expected) or "-")
        if res["errors"]:
            print("  errors:", res["errors"][:2])
        payload["hasil"] = results
        OUT.joinpath("hasil_uji_v1.json").write_text(json.dumps(payload, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print("selesai. hasil:", results_path)


if __name__ == "__main__":
    main()
