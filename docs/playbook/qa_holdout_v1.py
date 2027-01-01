"""Jalankan holdout v1 terhadap server Thermis lokal.

Skor utama = saran substantif (mengabaikan source missing_clause).
Temuan missing_clause dicatat terpisah karena bisa muncul saat parafrase
tidak cocok dengan keyword, padahal klausulnya ada.
"""

from __future__ import annotations

import argparse
import json
import time
from collections import deque
from pathlib import Path

from qa_gemini_v1 import review

HERE = Path(__file__).resolve().parent
OUT = HERE / "holdout_v1"


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-url", default="http://127.0.0.1:18080")
    ap.add_argument("--only", default="")
    args = ap.parse_args()
    only = {x.strip() for x in args.only.split(",") if x.strip()}
    key = json.loads((OUT / "kunci_holdout_v1.json").read_text(encoding="utf-8"))
    results = {}
    window: deque[float] = deque()
    total_tp = total_fp = total_fn = 0
    for sk in key["skenario"]:
        code, n = sk["kode"], sk["llm_expected"]
        if only and code not in only:
            continue
        if n:
            now = time.time()
            while window and now - window[0] > 61:
                window.popleft()
            while len(window) + n > 14:
                wait = 61 - (time.time() - window[0]) + 1
                if wait > 0:
                    print(f"  [rate-limit] tunggu {wait:.0f}s sebelum {code}", flush=True)
                    time.sleep(wait)
                now = time.time()
                while window and now - window[0] > 61:
                    window.popleft()
        print(f"[holdout] {code} posisi={sk['posisi_kantor'] or '-'} ...", flush=True)
        res = review(args.base_url, OUT / sk["file"], sk.get("posisi_kantor", ""))
        if res["llm_calls_observed"]:
            now = time.time()
            for _ in range(res["llm_calls_observed"]):
                window.append(now)
        substantive = [s for s in res["suggestions"] if s.get("source") != "missing_clause"]
        missing = [s for s in res["suggestions"] if s.get("source") == "missing_clause"]
        actual = {s["rule_id"] for s in substantive}
        expected = set(sk["harus_muncul"])
        tp, fp, fn = actual & expected, actual - expected, expected - actual
        total_tp += len(tp); total_fp += len(fp); total_fn += len(fn)
        res["actual_substantive"] = sorted(actual)
        res["expected_holdout"] = sorted(expected)
        res["tp"] = sorted(tp); res["fp"] = sorted(fp); res["fn"] = sorted(fn)
        res["missing_clause"] = sorted({s["rule_id"] for s in missing})
        results[code] = res
        print(f"  durasi={res['duration_s']} llm={res['llm_calls_observed']} substantive={sorted(actual)}")
        print("  expected:", sorted(expected))
        print(f"  TP={sorted(tp)} FP={sorted(fp)} FN={sorted(fn)}")
        print(f"  missing_clause (dicatat, tidak discore): {res['missing_clause']}")
        (OUT / "hasil_holdout_v1.json").write_text(
            json.dumps({"key": key, "hasil": results}, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
        )
    print(f"TOTAL TP={total_tp} FP={total_fp} FN={total_fn}")


if __name__ == "__main__":
    main()
