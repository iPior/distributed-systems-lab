# 01 · Single server

[Cheat sheet](README.md) · [Glossary](glossary.md) · [Next chapter](02-horizontal-scaling.md)

**How do I prove the intended version is running and doing the right thing?** Follow the request all the way to the data.

```text
Windows k6 → LAN → guest TCP port 8080 → Go handler → process-local task map
                       systemd manages the Go process
```

Think of the task map as a whiteboard in a room. The executable describes how to use the whiteboard. Restarting the process gives you a blank one.

## Four different checks

| Question | Evidence | What can still be wrong? |
| --- | --- | --- |
| Can a client reach the listener? | Request from the actual client | A loopback test can pass while remote access fails. |
| Is the process running? | systemd status, PID and invocation ID | The endpoint can return incorrect JSON. |
| Is it the intended build? | Compare the built and running executable checksums | A matching binary can run with different configuration. |
| Is the data correct? | Create a task, read its ID and compare its title | A healthy process can have lost earlier data. |

**Binding.** `127.0.0.1` accepts guest-local IPv4 traffic. `0.0.0.0` listens on all local IPv4 interfaces. Remote access still depends on routing and firewall policy. [Listener experiment](../experiments/01-single-api.md)

**Supervision.** You predicted that disconnecting SSH would leave the service running. The HTTP checks confirmed it. A running service today says little about the next boot. Our unit was static and needed an explicit start after reboot. [systemd experiment](../experiments/01b-service-supervision.md)

**Deployment.** Editing Go source leaves the running executable unchanged. Build, deploy, restart when needed, then verify. Ansible handlers let a changed file trigger a restart. The first deployment reported two changes, the unchanged repeat zero and no restart. Even changing only the unit description triggered our configured handler. [Deployment evidence](../experiments/01c-ansible-deployment.md)

**Concurrency and persistence.** A mutex protects the shared map and ID counter against overlapping goroutines in one process. A restart discards both. Task 1 returned 404 after restart even with an identical executable. [Task experiment](../experiments/01d-in-memory-tasks.md)

## Reading a k6 summary

| Field | What to read |
| --- | --- |
| `vus` | Concurrent client loops. With no pause, a faster response lets each loop send more requests. |
| `http_reqs` | Total requests and throughput per second. A request can have several checks. |
| `http_req_duration` | HTTP sending, waiting and receiving time. p95 means roughly 95% finished within that value. |
| `iteration_duration` | Time for the entire script iteration, including work outside the HTTP request. |
| `http_req_failed` and checks | Track HTTP failures separately from assertions about status, identity and content. |

**Your lab limits.** A run fails if HTTP p95 exceeds 500 ms, HTTP p99 exceeds 1,000 ms, or HTTP errors exceed 1%. Equality passes. Missing p99 can sometimes be bounded by the HTTP maximum. An iteration maximum cannot supply that bound.

You predicted that adding clients would eventually stop increasing throughput. [Direct LAN observations](../experiments/01i-direct-lan-baseline.md) illustrate three distinct questions.

| Question | Observed answer for 30-second health runs |
| --- | --- |
| Highest passing throughput observed? | 23,132 req/s at 512 VUs |
| Highest concurrency that passed? | 7,500 VUs twice, with p95 around 421 and 431 ms |
| Lowest tested concurrency that failed? | 7,750 VUs, p95 about 550 ms despite zero HTTP failures |

These samples do not establish sustained capacity or a count of ordinary users. Keep the [SSH tunnel](../experiments/01e-http-baseline.md), [host-local generator](../experiments/01g-host-local-k6.md) and direct LAN results separate. The tunnel added timing effects and generating load on the host competed with the VM for CPU.

## Quick self-test

<details><summary>Can 100% HTTP success still fail our benchmark?</summary>

Yes. The 7,750-VU sample exceeded the p95 limit. A wrong response body can also fail a correctness check independently.
</details>

<details><summary>Why did 7,500 VUs complete fewer requests per second than 512?</summary>

In a closed loop, throughput is approximately active VUs divided by mean iteration time in seconds. The longer waits outweighed the extra concurrency. That relationship alone cannot identify the bottleneck.
</details>

<details><summary>How do I distinguish a restart from losing an SSH session?</summary>

Compare the systemd invocation ID and process identity before and after reconnecting, then check HTTP. A new session alone need not change the service.
</details>
