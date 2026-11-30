import json
import os
import statistics
import sys

OUT = os.environ.get("OUT", os.path.join(os.path.dirname(os.path.abspath(__file__)), "results"))
RUNS = {"fastapi": [], "actix": [], "gin": []}

for name in RUNS:
    for run in (1, 2, 3):
        with open(f"{OUT}/{name}_run{run}.json") as fh:
            data = json.load(fh)
        summary = data.get("summary")
        if summary is None or "requestsPerSec" not in summary:
            print("unexpected oha JSON keys:", list(data.keys()), file=sys.stderr)
            sys.exit(1)
        RUNS[name].append({
            "rps": summary["requestsPerSec"],
            "success": summary["successRate"],
            "avg_ms": summary["average"] * 1000,
            "total": summary["total"],
        })

result = {}
for name, runs in RUNS.items():
    rps = [r["rps"] for r in runs]
    result[name] = {
        "runs_rps": [round(x, 1) for x in rps],
        "median_rps": round(statistics.median(rps), 1),
        "median_avg_ms": round(statistics.median(r["avg_ms"] for r in runs), 3),
        "success_rate": min(r["success"] for r in runs),
    }

with open(f"{OUT}/summary.json", "w") as fh:
    json.dump(result, fh, indent=2)

print(json.dumps(result, indent=2))
