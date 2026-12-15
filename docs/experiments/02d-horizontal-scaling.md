# Experiment 02D - Eight virtual users through HAProxy

**Status** First observation, 2026-12-15. Stage 02 working tree with instance headers, three independent API VMs and round-robin HAProxy.

## Question and prediction

Would three replicas outperform the historical direct health baseline? The learner predicted an increase below 3x, with possible proxy CPU limits.

## Architecture and procedure

Windows k6 2.4.0, VPN reported off, direct LAN to 192.168.2.56:8080. Shared four-core Optiplex, one vCPU per VM, 2 GiB each API and 1 GiB proxy. The desktop script requested GET /healthz with a five-second timeout, checking 200, membership in the three API names and JSON status ok. Desktop file not independently inspected.

```powershell
k6 run --vus 8 --duration 30s --summary-trend-stats "avg,min,med,max,p(90),p(95),p(99)" --summary-export stage02-8vu-01.json health-replicas.js
```

## Observations and evidence

Learner summary: 284258 requests, 9475.137836/s, HTTP mean 794.38 µs, p95 1.56 ms, p99 2.50 ms, max 315.55 ms, zero HTTP failures, 852774/852774 checks passed. All Stage 01 criteria passed. [Historical eight-VU direct run](01i-direct-lan-baseline.md) delivered 17170.106393/s at p95 0.65683 ms.

Post-run timestamp 16:43:37.530 UTC only. Simultaneous activity in all four VM logs around 16:42:46-16:43:16 UTC suggests the run window. Means over 26 interior one-second vmstat samples at 16:42:50-16:43:15 UTC inclusive from ignored .local/02d-Z65XEw7c logs:

| Machine | Idle % | Steal % |
| --- | ---: | ---: |
| Host | 9.4 | 0 |
| HAProxy | 28.7 | 12.7 |
| API 01 | 49.1 | 20.4 |
| API 02 | 50.7 | 17.5 |
| API 03 | 48.7 | 20.0 |

## Analysis and limitations

Throughput was 44.8% lower at eight looping VUs. The extra hop and host scheduling contention may both add latency. Guest steal indicates scheduling delays. These samples do not isolate HAProxy CPU or establish capacity. Host idle reached 5%. No matched current direct run, exact run timestamps, Windows CPU samples or repeats. The instance check alone cannot establish an even traffic split.

## Conclusion and next question

Hold load steady to protect shared services. How does the current direct endpoint compare at the same concurrency?

## Same-session direct baseline

On 2026-12-15 the learner ran health-single.js on Windows with the same 8 looping VUs, 30 seconds and trend stats, exporting stage02-single-8vu-01.json. The supplied script-copy command changed the destination to 192.168.2.44:8080 while retaining the three-name check. All four VMs stayed running. VPN was previously reported off, not rechecked separately.

PowerShell bracketed the command at 16:47:41.595 to 16:48:11.722 UTC. The learner reported 456094 requests at 15202.963719/s, mean HTTP 448.27 µs, p95 1 ms, p99 1.06 ms, maximum 312.46 ms, zero HTTP failures and all 1368282 checks passing. The 1.01 s maximum was iteration duration.

Mean vmstat idle / steal percentages over 28 one-second samples stamped 16:47:43 through 16:48:10 UTC inclusive, local logs .local/02d-lifkWXZc. API 01 activity ramped up during the first sample. Machine clocks were not independently synchronized.

| Machine | Idle % | Steal % |
| --- | ---: | ---: |
| Host | 47.9 | 0 |
| API 01 | 12.2 | 1.0 |
| API 02 | 99.9 | 0.1 |
| API 03 | 99.9 | 0.1 |
| HAProxy | 99.8 | 0.1 |

Direct throughput was 11.5% below the historical sample. Today's proxied throughput was 37.7% below today's direct sample. Higher guest steal and lower host idle accompanied the proxied run. These single observations at fixed concurrency cannot establish a lasting regression, isolate proxy overhead from contention or determine peak capacity. Repeat paired observations before attributing causes.

## Paired repeat after closing desktop applications

2026-12-15, Windows k6, same 8 VUs for 30 seconds per path. Learner reported closing unnecessary applications. Exact processes, fresh VPN confirmation and Windows CPU readings were unavailable. All HTTP and application checks passed.

| Path and UTC command interval | Requests | req/s | HTTP mean / p95 / p99 / max (ms) | Checks |
| --- | ---: | ---: | --- | ---: |
| Direct 18:43:02.423-18:43:32.539 | 495567 | 16518.372128 | 0.43516 / 0.7551 / 1.12 / 6 | 1486701 |
| Proxy, three replicas 18:44:01.244-18:44:31.347 | 243645 | 8121.202953 | 0.93675 / 2.03 / 3.12 / 9.33 | 730935 |

Mean vmstat idle / steal percentages from .local/02d-22xotvAw, 28 samples each at 18:43:04-31 and 18:44:03-30 UTC.

| Machine | Direct | Three backends |
| --- | --- | --- |
| Host | 45.2 / 0 | 7.3 / 0 |
| API 01 | 10.0 / 1.2 | 46.9 / 23.3 |
| API 02 | 99.8 / 0.1 | 47.1 / 23.0 |
| API 03 | 99.9 / 0.1 | 48.2 / 22.8 |
| HAProxy | 99.8 / 0.1 | 23.8 / 23.1 |

Proxy throughput was 50.8% lower than direct. Minimum host idle reached 1% during the proxy sample. All four VMs experienced substantial scheduling delays. Both maxima fell, but changes in host activity and missing desktop telemetry prevent attributing this to any particular application. Avoid increasing load.
