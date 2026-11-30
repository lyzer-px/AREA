# Benchmark results

These are the results of the benchmarks described in [testing](testing.md#performance-benchmarks). Each row records the date, the machine, the command, and the number. No pass mark is set. Each new row is compared with the previous one.

| Date | Benchmark | Machine | Command | Result |
| --- | --- | --- | --- | --- |
| 2026-11-30 (run 1) | Back-end: `GET /rows/{id}`, FastAPI | 2 vCPU Intel Xeon @ 2.30 GHz, 7.8 GiB RAM, PostgreSQL 17.9 | `oha -z 30s -c 50 http://127.0.0.1:8001/rows/1` (median of 3 runs, 5 s warm-up) | 2 803 req/s |
| 2026-11-30 (run 1) | Back-end: `GET /rows/{id}`, Actix Web | Same as above | `oha -z 30s -c 50 http://127.0.0.1:8003/rows/1` (median of 3 runs, 5 s warm-up) | 14 602 req/s |
| 2026-11-30 (run 2) | Back-end: `GET /rows/{id}`, Gin | Same as above | `oha -z 30s -c 50 http://127.0.0.1:8002/rows/1` (median of 3 runs, 5 s warm-up) | 23 265 req/s |
| 2026-11-30 (run 2) | Back-end: `GET /rows/{id}`, FastAPI | Same as above | `oha -z 30s -c 50 http://127.0.0.1:8001/rows/1` (median of 3 runs, 5 s warm-up) | 2 651 req/s |
| 2026-11-30 (run 2) | Back-end: `GET /rows/{id}`, Actix Web | Same as above | `oha -z 30s -c 50 http://127.0.0.1:8003/rows/1` (median of 3 runs, 5 s warm-up) | 14 226 req/s |
