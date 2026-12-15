# Experiment 02B - Same ID, different tasks

**Status** Completed 2026-12-15, 16:02 UTC

**Architecture stage** 02, working tree with instance headers and round-robin HAProxy

## Concept and research question

Can a client that created alpha trust a successful GET for its returned ID?

## Hypothesis

The learner predicted that the first backend matters. Before running the test we clarified that an empty replica should return 404. Independent counters should let two replicas return different titles for ID 1.

## Architecture and controls

One Optiplex hosted three 1-vCPU, 2 GiB API VMs and one 1-vCPU, 1 GiB HAProxy VM. The host sent sequential LAN requests, recording X-Instance-ID and body. Each API stored tasks in process memory.

## Procedure

Alpha had already been created through HAProxy on API 02 with ID 1. Direct GETs at 16:02:48 UTC confirmed 404 on API 01 and 03 and 200 with alpha on API 02. Starting from that state, run the POST once. Repeating it advances the local counter.

```bash
curl -si http://192.168.2.44:8080/tasks -H 'Content-Type: application/json' -d '{"title":"beta"}'
for i in {1..9}; do curl -si http://192.168.2.56:8080/tasks/1; done
```

## Observations and evidence

At 16:02:52 UTC dsl-node-01 returned 201 with {"id":1,"title":"beta"}.

| Read numbers | X-Instance-ID | HTTP | Body |
| --- | --- | --- | --- |
| 1, 4, 7 | dsl-node-03 | 404 | task not found |
| 2, 5, 8 | dsl-node-01 | 200 | {"id":1,"title":"beta"} |
| 3, 6, 9 | dsl-node-02 | 200 | {"id":1,"title":"alpha"} |

## Analysis

Three reads failed at the HTTP level. Three more returned beta with 200. Only three returned the original task.

## Trade-offs and limitations

The direct write deliberately forced placement. Nine reads demonstrate a collision, without establishing long-term frequencies or an access-control breach.

## Conclusion and next question

HTTP success alone missed half of the incorrect outcomes. Would globally unique IDs also make alpha readable on every replica?
