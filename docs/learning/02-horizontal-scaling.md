# 02 · Horizontal scaling

[Cheat sheet](README.md) · [Glossary](glossary.md) · [Previous chapter](01-single-server.md)

**When does adding replicas help?** Look at where the data lives, how much work each request requires and whether the host has spare CPU.

```text
Windows k6 → HAProxy frontend → backend pool
                                ├─ API 01 → own map and ID counter
                                ├─ API 02 → own map and ID counter
                                └─ API 03 → own map and ID counter
```

All four VMs shared one four-core Optiplex. Each API had one vCPU and 2 GiB. HAProxy had one vCPU and 1 GiB. Separate VMs still share physical resources and can fail together.

## How we built observable replicas

- Terraform's `for_each` used hostnames as stable keys. Each VM got its own disk, seed ISO and MAC. A `moved` block told Terraform that the old single VM now belonged at `libvirt_domain.node["dsl-node-01"]`. We also moved its disk and seed addresses. The apply added nine resources, started the original VM and destroyed none.
- You chose **one binary with a required environment variable**. Ansible renders the inventory hostname into systemd's `INSTANCE_ID`. A blank ID fails startup. Go middleware adds `X-Instance-ID` before routing, including on error responses. [Code](../../api/main.go) · [Service template](../../infrastructure/systemd/dsl-api.service.j2)
- A **frontend** accepts the client connection. A **backend** selects a server. Inspect the returned identity to learn which replica answered. Even a known round-robin configuration cannot prove which server received a particular request.

## Why task 1 meant three things

You predicted that API 02 could only read its own map. We created alpha on API 02 and beta on API 01. Each counter started at 1. [Nine reads through HAProxy](../experiments/02b-id-collisions.md) gave these results.

| Replica | GET /tasks/1 | From the perspective of alpha's creator |
| --- | --- | --- |
| 01 | 200 beta, three times | Wrong task despite HTTP success |
| 02 | 200 alpha, three times | Correct |
| 03 | 404, three times | Missing |

**Read-your-writes** means a client can observe its own completed write on a subsequent read. Here only 3 of 9 reads returned alpha. Remember that 201 signals creation, 200 a successful read, 403 refusal and 404 a missing resource in this API.

Think of three clerks with separate notebooks, each starting on page 1. Unique page numbers prevent collisions. The other clerks still lack the entry. You recognized that a UUID lookup on the wrong server could still return 404.

| Approach | What it buys | Remaining trade-off |
| --- | --- | --- |
| Sticky sessions | Often returns one client to the same replica | Restart, failover and other clients can expose missing state |
| Replicate data | Multiple copies can serve reads | Ordering, lag and conflicting writes need a policy |
| Shared store, your preference | Any replica can look up the same committed record | Availability, consistency and capacity depend on the store |

These are design options. Tasks still lived in local memory at this checkpoint.

## Failure detection takes time

You estimated six seconds down and four seconds back up. With a check every two seconds, three consecutive failures and two consecutive successes, those estimates describe the upper end when checks respond immediately. Timeouts can add delay.

| Event | Expected | [Measured](../experiments/02c-failure-recovery.md) |
| --- | --- | --- |
| First observed refusal to DOWN | About 4–6 s | 4.34 s |
| First direct success to UP | About 2–4 s | 2.98 s |

Of 240 requests, 15 returned 503. They all **started** before DOWN. Some finished afterward as retries continued. HAProxy recorded 45 retries and zero redispatches. The 100 requests initiated during DOWN split 50/50 between survivors and succeeded. When API 02 returned, alpha was gone. A successful health check proves little about data recovery.

## Why our scaling result reversed

**Workload granularity** is how much work one request carries. Picture a manager assigning kitchen orders. Dispatch takes a meaningful fraction of the time needed to hand out water. For a pizza, several independent ovens can work in parallel while dispatch takes relatively little time.

| Workload | Direct | Proxy + 1 | Proxy + 3 | Effect of adding replicas behind HAProxy |
| --- | ---: | ---: | ---: | ---: |
| Health, 8 VUs, 30 s, second round | 16,518 | 12,245 | 8,121 | 33.7% fewer req/s |
| Compute, 4 VUs, 15 s | 98.79 | 98.40 | 254.39 | 158.5% more req/s |

All throughput values are requests per second. Compare **within each row**. The rows use different concurrency, durations and endpoints. [Health results](../experiments/02d-horizontal-scaling.md) · [One-backend control](../experiments/02e-proxy-single.md) · [Compute results](../experiments/02f-compute.md)

- **Your first hypothesis** was that HAProxy might limit scaling. It was the busiest lab VM in the first proxied health run. In the repeat with three APIs, all four guests lost about 23% of vCPU time to scheduling delays. The host averaged 7.3% idle. The measurements cannot isolate a single cause.
- **Sleep versus computation.** You suggested varying work to model real clients. We first fixed the hash count so every replica did comparable work. Sleeping yields the processor. Hashing consumes CPU. We then tested your variable-workload idea separately.
- **Your compute prediction** was close to 300 req/s. With three replicas we observed 254.39 req/s and 86.2% scaling efficiency. HAProxy averaged 88.5% idle. The APIs experienced 8–9% steal. Mean latency fell from 40.59 to 15.69 ms as more requests could run at once. Each still took 25,000 hashes.
- **Measurement discipline.** Record the client, VPN, other applications, timestamps and background load. A 304 ms outlier returned after desktop cleanup. We could not attribute the earlier spikes to Rocket League.

## Should every replica get the same number of requests?

You spotted a trap. A repeating small, medium, large sequence aligned with round robin can send every large job to one replica. Our actual test shuffled 840 small, 300 medium and 60 large jobs. The 5% large jobs accounted for **39.1% of the hash rounds**.

| [Mixed workload](../experiments/02g-variable-workloads.md) | Round robin | Least connections |
| --- | ---: | ---: |
| Requests on API 01 / 02 / 03 | 400 / 400 / 400 | 379 / 437 / 384 |
| Hash rounds per API, millions | 6.18 / 6.48 / 6.54 | 6.475 / 6.245 / 6.48 |
| Throughput | 280.81 req/s | 360.38 req/s |
| Small request p95 | 25.39 ms | 15.17 ms |

Your prediction held in this sample. With `leastconn`, API 02 took the most requests but did the fewest hashes. The gap between highest and lowest hash counts shrank by 34.7%. Active connections are a proxy for unfinished work. HAProxy cannot see how many hashes remain.

**Your rule of thumb.** Start with round robin for similarly priced requests. Try least connections when durations vary. Check tail latency and work distribution. These short runs lasted about four seconds each and cannot establish a universal winner.

## Quick self-test

<details><summary>Would a mutex, UUID or sticky session make every replica see alpha?</summary>

No. They address concurrent access, naming and routing respectively. Sharing or replicating the data addresses visibility.
</details>

<details><summary>Why use one proxied API as the scaling baseline?</summary>

It keeps the proxy in both paths. Comparing direct with three proxied replicas changes two things at once.
</details>

<details><summary>Why can small jobs have a 25 ms p95 if each needs about 2 ms of CPU?</summary>

A job can wait behind another request or for its VM to be scheduled. Network time also contributes. A percentile alone cannot tell us which delay dominated.
</details>
