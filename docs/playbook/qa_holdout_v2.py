"""Runner holdout v2 (mirror qa_holdout_v1)."""

from __future__ import annotations

import argparse
import json
import time
from collections import deque
from pathlib import Path

from qa_gemini_v1 import review

HERE = Path(__file__).resolve().parent
OUT = HERE / "holdout_v2"


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-url", default="http://127.0.0.1:18080")
    ap.add_argument("--only", default="")
    args = ap.parse_args()
    only = {x.strip() for x in args.only.split(",") if x.strip()}
    key = json.loads((OUT / "kunci_holdout_v2.json").read_text(encoding="utf-8"))
    results = {}
    if (OUT / "hasil_holdout_v2.json").exists():
        results = json.loads((OUT / "hasil_holdout_v2.json").read_text(encoding="utf-8")).get("hasil", {})
    window: deque[float] = deque()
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
        print(f"[holdout2] {code} posisi={sk['posisi_kantor'] or '-'} ...", flush=True)
        res = review(args.base_url, OUT / sk["file"], sk.get("posisi_kantor", ""))
        if res["llm_calls_observed"]:
            now = time.time()
            for _ in range(res["llm_calls_observed"]):
                window.append(now)
        substantive = [s for s in res["suggestions"] if s.get("source") != "missing_clause"]
        missing = [s for s in res["suggestions"] if s.get("source") == "missing_clause"]
        actual = {s["rule_id"] for s in substantive}
        expected = set(sk["harus_muncul"])
        res["actual_substantive"] = sorted(actual)
        res["expected_holdout"] = sorted(expected)
        res["tp"] = sorted(actual & expected)
        res["fp"] = sorted(actual - expected)
        res["fn"] = sorted(expected - actual)
        res["missing_clause"] = sorted({s["rule_id"] for s in missing})
        results[code] = res
        print(f"  durasi={res['duration_s']} llm={res['llm_calls_observed']} substantive={sorted(actual)}")
        print("  expected:", sorted(expected))
        print(f"  TP={res['tp']} FP={res['fp']} FN={res['fn']} missing(not scored)={res['missing_clause']}")
        (OUT / "hasil_holdout_v2.json").write_text(
            json.dumps({"key": key, "hasil": results}, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
        )
    tp = sum(len(v.get("tp", [])) for v in results.values()); fp = sum(len(v.get("fp", [])) for v in results.values()); fn = sum(len(v.get("fn", [])) for v in results.values())
    print(f"TOTAL TP={tp} FP={fp} FN={fn}")


if __name__ == "__main__":
    main()
