# Lab glossary

[Cheat sheet](README.md) · [Infrastructure](00-infrastructure.md) · [Single server](01-single-server.md) · [Horizontal scaling](02-horizontal-scaling.md)

## Machines and deployment

| Term | Remember it this way |
| --- | --- |
| Host / guest | The physical Optiplex and a virtual machine running on it. |
| Hypervisor / vCPU | The virtualization layer schedules virtual processors on physical CPU resources. A vCPU need not own a whole core. |
| Domain | Libvirt's name for a managed VM. A persistent domain can be shut off and still exist. |
| qcow2 / overlay | A disk image format and a writable layer that can depend on a backing image. |
| Bridge / NAT | A bridge connects interfaces on a network segment. NAT rewrites addresses as traffic crosses networks. |
| MAC / DHCP | An interface identifier and a protocol for leasing network configuration such as an IP address. |
| SSH host key | The identity a server presents. Your client key separately proves who you are to the server. |
| Drift | A difference between declared infrastructure and the real environment. |
| Terraform state | The mapping between configuration addresses and managed objects. |
| cloud-init | Guest bootstrap software that consumes configuration such as initial users, keys and hostname. |
| Inventory / playbook / handler | Ansible's targets, desired tasks and actions triggered by notifications, typically when a task changes something. |
| Idempotency | Repeating an operation leaves the desired state unchanged once reached. |
| systemd unit | A definition of how a service runs. Running now, starting on boot and restarting after failure are separate properties. |
| Checksum | A content fingerprint used here to compare builds and running executables. |

## Requests and state

| Term | Remember it this way |
| --- | --- |
| Endpoint | An HTTP method and path such as GET /healthz. |
| Middleware | Code wrapping a handler, such as the layer adding X-Instance-ID. |
| Goroutine / mutex | A concurrent unit of Go execution and a lock that protects a critical section. |
| Replica | Another running instance of the service. Its data may be independent. |
| Stateful / stateless API | A stateful replica remembers data needed later. A stateless one can handle the next request using its inputs and external state. |
| Read-your-writes | A client can observe its own successful writes on subsequent reads. |
| ID collision / UUID | Two records share an identifier. A properly generated UUID makes accidental collisions highly unlikely. |
| Durability | Whether acknowledged data survives failures covered by the storage system's guarantees. |
| Failure domain | Components that can fail together, such as all four VMs if their host loses power. |
| Health check / fall / rise | A probe and the consecutive failures or successes required to mark a backend down or up. |
| Retry / redispatch | Another attempt versus selecting another backend. Repeating a write can duplicate effects. |
| Round robin / leastconn | Rotate across eligible servers or prefer fewer active connections, subject to weights and other routing rules. |

## Performance

| Term | Remember it this way |
| --- | --- |
| Latency / throughput | Time to finish one request versus requests completed per second. |
| VU / concurrency | A virtual user runs a loop. Concurrency describes how much work is in progress at once. |
| p95 / p99 | About 95% or 99% of observed values are at or below the reported value. |
| Tail latency | The slower end of the distribution, often summarized by high percentiles. |
| CPU-bound / I/O-bound | Progress depends mainly on processor time or waiting for operations such as network or disk access. |
| CPU steal | Guest time lost while the hypervisor schedules other work. |
| Workload granularity | Amount of work per unit, such as hash rounds per request. |
| Horizontal / vertical scaling | Add instances or give an instance more resources. |
| Scaling efficiency | Measured throughput speedup divided by the factor by which replica count increased. |
| Bottleneck | The resource or dependency that limits progress for a particular workload. |
| Confounder | Another changing factor that could explain an observed difference, such as competing desktop or host activity. |
