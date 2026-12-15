# Experiment 02E - HAProxy with one active backend

## Question and prediction

Would one backend outperform three at eight looping VUs? The learner predicted it might, given shared host contention.

## Setup and procedure

Stage 02 configuration as in [02D](02d-horizontal-scaling.md). All VMs and services stayed running. Using HAProxy's master runtime socket, temporarily disable api_servers/dsl-node-02 and dsl-node-03 with a timed restoration fallback. Verify six frontend reads reach API 01. Sample vmstat each second on all five machines. Windows command supplied by learner:

```powershell
k6 run --vus 8 --duration 30s --summary-trend-stats "avg,min,med,max,p(90),p(95),p(99)" --summary-export stage02-proxy-single-8vu-01.json health-replicas.js
```

## Observations and evidence

2026-12-15 16:52:44.605 to 16:53:14.744 UTC. 350939 requests at 11697.598348/s, HTTP mean 615.38 µs, p95 1 ms, p99 2 ms, maximum 11.16 ms. Zero HTTP failures, all 1052817 checks passed. API 01 counter rose from 94869 to 445814, exactly six probes plus the run. API 02 and 03 remained at 94863 and 94868. Restored both immediately after measurement, verified three UP and two full rotations, then left no pending fallback timer.

Mean idle / steal percentages over 28 samples, 16:52:46-16:53:13 UTC inclusive, local logs .local/02d-EFEJsARQ.

| Machine | Idle % | Steal % |
| --- | ---: | ---: |
| Host | 25.5 | 0 |
| HAProxy | 17.1 | 6.5 |
| API 01 | 25.8 | 5.6 |
| API 02 | 99.9 | 0.1 |
| API 03 | 99.8 | 0.1 |

## Analysis and limitations

23.5% higher throughput than the three-backend sample and 23.1% lower than direct. Lower scheduling contention coincided with higher throughput. One sample per path cannot isolate causes. Learner reported k6 alone last time and raised concurrent Rocket League as a possible confounder. Exact game state per run unconfirmed. Repeat under matched client conditions before tuning.

## Repeat after closing desktop applications

On 2026-12-15 the learner repeated the same 8-VU, 30-second command with export stage02-proxy-single-8vu-02.json. Start 18:45:50.329 UTC, end approximately 18:46:20.443 UTC (end offset truncated, inferred from start). API 01 rose from 527033 to 894403, matching three probes plus 367367 benchmark requests. API 02 and 03 remained at 176082 and 176087. Both were restored and six probes showed two complete rotations. The fallback timer was cancelled.

Windows k6 reported 12245.449233 req/s, mean HTTP 600.38 µs, p95 1.07 ms, p99 1.64 ms, maximum 303.99 ms, zero HTTP failures and 1102101/1102101 checks passed. The return of a 300 ms outlier leaves its cause unresolved.

Mean idle / steal percentages over 28 one-second vmstat samples from 18:45:52 to 18:46:19 UTC in .local/02d-22xotvAw were host 21.1 / 0, HAProxy 15.6 / 7.5, API 01 26.2 / 5.1, API 02 and 03 each 99.9 / 0.1. Minimum host idle was 6%.

Compared with [the paired repeat](02d-horizontal-scaling.md), one proxied backend delivered 25.9% fewer requests per second than direct and 50.8% more than three proxied backends. Both rounds ranked the paths in the same order. This is a fixed-concurrency comparison of a lightweight health endpoint on one shared host. Neither peak capacity nor a single limiting component was established.
