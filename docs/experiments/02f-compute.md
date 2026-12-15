# Experiment 02F - Fixed CPU work

Stage 02, 2026-12-15. Direct baseline complete. Proxied comparisons pending.

## Question and prediction

Does spreading independent CPU-bound requests across replicas raise throughput on the shared Optiplex? For one vCPU and four looping clients, predict about 100 requests/s and 40 ms mean HTTP latency.

## Setup and procedure

Three API VMs with one vCPU and 2 GiB each, HAProxy with one vCPU and 1 GiB. API executable SHA-256 541e42bfc40a9bed5273b580fef409211f2cb61359739c795f5c6650e8092f83. GET /compute performs 25000 chained SHA-256 rounds. Three calibration batches of 12 on API 01 averaged 9.92 ms process CPU per hash chain. Windows desktop k6 over direct LAN, VPN state unconfirmed for this run.

```powershell
k6 run --vus 4 --duration 15s --summary-trend-stats "avg,min,med,max,p(90),p(95),p(99)" --summary-export compute-direct-4vu-01.json -e BASE_URL=http://192.168.2.44:8080 compute.js
```

## Evidence and interpretation

PowerShell timestamps 18:57:44.685 to 18:57:59.819 UTC. Learner reported 1485 completed requests at 98.785481/s, zero HTTP failures and all 4455 checks passing (200, iteration count and digest). HTTP mean 40.43 ms, p95 49.41 ms, p99 70.97 ms, max 90.13 ms.

Across 13 interior one-second vmstat samples at 18:57:46-58 UTC from ignored .local/02d-NiDGBTfk, API 01 averaged 96.5% user, 2.6% system, 0.7% idle and 0.2% steal. Host idle averaged 51.6% (minimum 33%). API 02, API 03 and proxy averaged 100%, 99.8% and 99.7% idle respectively.

The guest was close to fully occupied while the host retained headroom. Four clients sharing that vCPU explains the gap between per-request CPU demand and elapsed response time. One short sample does not establish sustained capacity. Next compare the same workload through HAProxy with one active backend.

## Test B - HAProxy with API 01 only

Learner predicted a much smaller difference than the 25.9% observed for /healthz. Same Windows command with BASE_URL=http://192.168.2.56:8080 and export compute-proxy-single-4vu-01.json. API 02 and 03 remained running in HAProxy maintenance. From 18:59:47.338 to 19:00:02.462 UTC, 1479 requests completed at 98.399287/s. HTTP mean 40.59 ms, p95 49.59 ms, p99 71.60 ms, maximum 83.98 ms. Zero HTTP failures and all 4437 checks passed.

API 01 counter rose from 894407 to 895889, matching three probes plus 1479 requests. Other counters stayed at 176086 and 176091. Restored both backends, verified three UP and two full rotations on /compute, cancelled fallback timer.

For 13 samples at 18:59:49-19:00:01 UTC in the same logs, API 01 averaged 97.2% user, 2.6% system, 0% idle and 0.2% steal. HAProxy averaged 96.5% idle. Host idle averaged 50.9% with a 28% minimum. API 02 and 03 averaged 99.8% and 99.9% idle. Throughput was 0.39% below direct with mean latency 0.16 ms higher. The API core stayed busy in both runs. One pair cannot separate a small proxy cost from run variation.

## Test C - HAProxy with three replicas

The learner predicted near-linear scaling to about 300 requests/s because HAProxy had ample idle CPU. Same four looping VUs and 15 seconds as B, export compute-proxy-three-4vu-01.json. Windows command interval 19:03:20.829-19:03:35.993 UTC on 2026-12-15. Learner reported 3820 requests at 254.385445/s, mean HTTP 15.69 ms, median 13.50 ms, p95 28.51 ms, p99 40.50 ms and max 60.33 ms. Zero HTTP failures, all 11460 checks passed.

HAProxy counters before and after the run and mean vmstat values over 13 interior samples at 19:03:22-34 UTC from ignored .local/02d-Ozt5Lke7 follow.

| Machine | Counter before | Counter after | Requests | Idle % | Steal % |
| --- | ---: | ---: | ---: | ---: | ---: |
| API 01 | 895893 | 897167 | 1274 | 4.5 | 8.2 |
| API 02 | 176090 | 177363 | 1273 | 4.4 | 8.3 |
| API 03 | 176095 | 177368 | 1273 | 3.5 | 9.3 |
| HAProxy | | | | 88.5 | 6.4 |
| Physical host | | | | 11.9 | 0 |

The deltas sum to 3820. All backends remained UP at the final check. Holding HAProxy constant, C/B throughput was 2.585x, or 86.2% of linear scaling relative to three times 98.399287/s. Mean HTTP latency fell 61.3%. With four concurrent requests, parallel service can reduce queueing even with the same hash count per request.

Host idle reached 2% in one sample. Guest steal suggests CPU scheduling contention contributed to the gap. The measurements do not isolate its share. HAProxy had substantial idle time. Each path has only one short observation with fixed concurrency, so peak and sustained capacity remain unknown. Hold load here on this shared host. The next question is whether equal request counts imply equal CPU work when request sizes differ.
