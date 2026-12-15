# Experiment 02C - API 02 failure and recovery

**Status** Completed 2026-12-15 at 16:23:56 UTC

**Architecture stage** 02, working tree with inventory-generated HAProxy configuration

## Concept and research question

How long does HAProxy take to remove and readmit one stopped API, and what do clients observe?

## Hypothesis

With 2-second checks, three failures and two successes, expect 4-6 seconds to detect failure and 2-4 seconds to recover. Expect some failed requests, an even split between surviving replicas, then roughly equal traffic across three. Restart should erase alpha.

## Architecture and controls

One Optiplex hosted three 1-vCPU, 2 GiB API VMs and one 1-vCPU, 1 GiB HAProxy VM. Equal-weight HTTP round robin, GET /healthz expecting 200. Only dsl-api.service on dsl-node-02 was stopped with explicit approval. No VM or network changes.

## Procedure

1. Check GET /tasks/1 directly on each VM and verify the proxy configuration and target identity. Stopping the service discards its memory.
2. From the host, schedule independent GET /healthz requests every 100 ms for 24 seconds to both 192.168.2.56:8080 (proxy) and 192.168.2.57:8080 (direct probe), using fresh connections and a six-second timeout. Record monotonic start and finish times, status and X-Instance-ID. Check successful JSON against the header.
3. Poll HAProxy's local stats socket with show stat about every 50 ms over SSH. Record API 02 status, check results, retries and redispatches on change.
4. At +3 seconds issue systemctl stop dsl-api.service on API 02. Wait 11 seconds after command completion and issue systemctl start dsl-api.service. Recheck tasks afterward.

## Observations and evidence

Elapsed seconds from host start, rounded. Local trace in ignored .local/02c/events.

| Seconds | Event |
| ---: | --- |
| 3.400 | First direct connection refusal |
| 3.726, 5.742, 7.743 | Three failed checks, then DOWN |
| 10.706 | Last in-flight 503 completed |
| 14.803 | First direct 200 after start |
| 15.736, 17.781 | Two successful checks, then UP |
| 18.000 | First new proxied request served by API 02 after recovery |

Proxy requests grouped by start time, using first observed refusal and HAProxy transitions as boundaries.

| Phase | API 01 | API 02 | API 03 | 503 |
| --- | ---: | ---: | ---: | ---: |
| Before refusal | 11 | 11 | 12 | 0 |
| Detection | 15 | 0 | 14 | 15 |
| DOWN | 50 | 0 | 50 | 0 |
| After UP | 21 | 20 | 21 | 0 |

Direct GET /tasks/1 on API 02 changed from 200 alpha to 404. API 01 retained beta and API 03 remained empty for ID 1.

## Analysis

Observed detection took 4.34 s and recovery took 2.98 s. Of 240 frontend requests, 225 returned 200 and 15 returned 503 (6.25%). All failures began before DOWN, taking about three seconds each. API 02 counters increased by 45 retries and zero redispatches, consistent with retries against the same failed server. No new request started during DOWN failed.

## Trade-offs and limitations

One controlled service stop with immediate refusal, not a network timeout or capacity test. Polling intervals and SSH transport limit timing precision. The surviving replicas kept serving health checks while the restarted replica lost its tasks.

## Conclusion and next question

Both timing predictions held. How could retrying a safe read on another replica affect latency and correctness when stores differ?
