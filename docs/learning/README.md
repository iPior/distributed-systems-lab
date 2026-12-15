# Distributed systems cheat sheet

Start with the question you have. Each chapter links to the measurements and ends with questions you can answer from memory.

| I want to remember… | Go to |
| --- | --- |
| What survives a shutdown, who creates the VM, and what Terraform tracks | [00 · Infrastructure](00-infrastructure.md) |
| How to tell if the API works, why tasks disappear, and how to read k6 | [01 · Single server](01-single-server.md) |
| How replicas disagree, why scaling can slow things down, and when least connections helps | [02 · Horizontal scaling](02-horizontal-scaling.md) |
| What a term means in one sentence | [Glossary](glossary.md) |

## Five things worth remembering

1. **Ask where state lives.** A VM disk survives a normal shutdown. A Go map disappears with its process. Each replica owns a different map.
2. **Check the answer as well as the status.** In our collision test, six reads returned HTTP 200. Only three contained the expected task.
3. **Separate waiting from work.** Four clients sharing one core each needed about 10 ms of computation and experienced about 40 ms of elapsed time.
4. **Keep the comparison fair.** To measure the effect of adding replicas, keep HAProxy in both paths. Record client activity, concurrency, data mix and host contention.
5. **Count the work.** In our mixed run, the replica with the most requests completed the fewest hash rounds.

## Three calculations

| Question | Shortcut | Example from our lab |
| --- | --- | --- |
| How many requests per second can one core ideally finish? | 1,000 ÷ CPU milliseconds per request | 1,000 ÷ 10 ≈ 100 |
| How much faster did we go? | New throughput ÷ baseline throughput | 254.39 ÷ 98.40 ≈ 2.59× |
| How close did we get to linear scaling? | Speedup ÷ replica count increase × 100% | 2.585 ÷ 3 × 100% ≈ 86.2% |

These are observations and estimates for this lab. See the [roadmap](../ROADMAP.md) for future topics and [experiment records](../experiments/) for the evidence.
