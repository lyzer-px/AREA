# Back-end benchmark tools

| | |
|---|---|
| **Status** | Used for the run of 2026-12-02 |
| **Last updated** | 2026-12-02 |
| **Owner** | Jean-Marc |
| **Results** | [benchmark](../benchmark.md) |

The tools that produced the [benchmark](../benchmark.md) of the three back-end spikes.

| File | What it does |
|---|---|
| `main.go` | `loadgen`: sends `GET` requests to one URL from a number of workers for a duration, over keep-alive connections. It checks the status and the body of every response, then prints a JSON summary: requests, requests per second, mean, median, p99 and maximum latency. Standard library only |
| `run.sh` | Starts the three spike images on the host network, warms each up for 5 s, then runs 3 rounds of 30 s per server with 50 connections, rotating the order. It also reads each container's memory and CPU 20 s into each run. Results go to `results/`, which is not committed |

## How to run

```sh
# from docs/selection/studies/back-end/bench/
# build spike-rust, spike-python and spike-go first (see each spike's README)
./run.sh
```

It takes about 5 minutes, and needs ports 9201 to 9203 free.

`run.sh` pins the servers to CPUs 0 and 2 and `loadgen` to CPUs 1 and 3, the two physical cores of the machine it was written for (`lscpu -e`). Adjust the CPU lists on another machine.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-02 | `loadgen` and `run.sh` written for the benchmark of the three spikes. | Jean-Marc |
| 2026-12-02 | `run.sh` moved to the host network, with rotated rounds and memory readings. | Jean-Marc |
