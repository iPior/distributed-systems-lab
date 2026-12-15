# Experiment 02G - Round robin and least connections

**Stage 02** One paired comparison complete.

## Question and prediction

Does leastconn distribute mixed CPU work more evenly than round robin? The learner predicted it would. Compare per-replica SHA-256 rounds against 6.4 million each, alongside throughput, errors and latency by size.

## Architecture and procedure

Three one-vCPU API VMs behind one HAProxy VM on the shared Optiplex. Windows k6 over LAN to 192.168.2.56:8080. Four VUs shared 1200 iterations using load-tests/compute-mixed.js. Each seeded block of 20 includes 14 small, 5 medium and 1 large. The schedule fixes work by iteration index. Concurrent arrival order can vary.

```powershell
k6 run --summary-export mixed-roundrobin-01.json compute-mixed.js
```

## Round-robin observations

2026-12-15 19:11:02.758-19:11:07.131 UTC command interval. Learner reported 280.813134 req/s, zero HTTP failures and 3600/3600 checks passed. All three backends reported UP before and after.

| API | HAProxy before | After | k6 requests | Hash rounds | Deviation from equal share |
| --- | ---: | ---: | ---: | ---: | ---: |
| 01 | 897174 | 897574 | 400 | 6180000 | -3.44% |
| 02 | 177370 | 177770 | 400 | 6480000 | +1.25% |
| 03 | 177375 | 177775 | 400 | 6540000 | +2.19% |

| HTTP latency (ms) | Mean | Median | p95 | p99 | Max |
| --- | ---: | ---: | ---: | ---: | ---: |
| All | 14.18 | 8.86 | 59.31 | 95.65 | 133.4 |
| Small | 8.11 | 3.53 | 25.39 | 35.11 | 72.17 |
| Medium | 17.89 | 12.94 | 39.18 | 58.35 | 70.55 |
| Large | 80.56 | 75.42 | 117.8 | 126 | 133.4 |

Three interior vmstat samples at 19:11:05-07 UTC from .local/02d-oAlNAx6U averaged 36% host idle and 89.7% proxy idle. API 01/02/03 mean idle was 37.3/33.0/29.0%, with 3.0/4.3/2.7% steal. Activity extended into the guest sample stamped 19:11:08. Clock alignment and short duration limit precision.

## Interpretation and limitations

All 19.2 million expected rounds were accounted for. Equal request counts gave a 360000-round spread. Hash counts measure assigned computation, not elapsed CPU time. Aggregate balance can hide short-lived queues. Only 60 large requests, one run, no matched Windows CPU or fresh VPN observation.

## Least connections and paired comparison

Ansible validated and gracefully reloaded the single change from roundrobin to leastconn. The runtime reported leastconn and three healthy backends. The learner ran the same script with export mixed-leastconn-01.json from 19:13:33.853 to 19:13:37.298 UTC. All 3600 checks passed, with zero HTTP failures in 1200 requests. Post-reload counter deltas agree with k6.

| API | Before | After | Requests | Hash rounds | Deviation from equal share |
| --- | ---: | ---: | ---: | ---: | ---: |
| 01 | 1 | 380 | 379 | 6475000 | +1.17% |
| 02 | 0 | 437 | 437 | 6245000 | -2.42% |
| 03 | 0 | 384 | 384 | 6480000 | +1.25% |

| HTTP latency (ms) | Mean | Median | p95 | p99 | Max |
| --- | ---: | ---: | ---: | ---: | ---: |
| All | 11.05 | 4.96 | 40.38 | 80.76 | 126.62 |
| Small | 5.25 | 3.17 | 15.17 | 21.10 | 37.21 |
| Medium | 15.08 | 12.49 | 27.37 | 35.62 | 39.69 |
| Large | 72.06 | 68.18 | 96.78 | 125.08 | 126.62 |

Throughput reached 360.381096 req/s (+28.3%). Overall p95 fell 31.9%. The spread between the largest and smallest hash totals fell from 360000 to 235000 rounds (34.7%). API 02 handled the most requests and the fewest rounds. This supports the prediction for this sample.

Host idle at 19:13:35-37 UTC was 5%, 4%, 2%. The three busiest guest samples at 19:13:36-38 averaged 6.3%, 7.0%, 6.7% idle and 14.0%, 17.0%, 14.3% steal for APIs 01-03. Proxy idle averaged 82.3%. The apparent timestamp offset and very short runs limit attribution. The algorithm comparison does not establish sustainable capacity or isolate queueing effects. Avoid increasing load on this shared host. HAProxy remains configured for leastconn.
