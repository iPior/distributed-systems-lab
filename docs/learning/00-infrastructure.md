# 00 · Infrastructure

[Cheat sheet](README.md) · [Glossary](glossary.md) · [Next chapter](01-single-server.md)

**What would I need to rebuild this VM tomorrow?** Keep the source image, configuration and access material separate from the disposable guest. Protect Terraform state and private keys outside Git.

## Who does what?

```text
Terraform configuration → libvirt → VM, disk and NIC
                                      ↓ first boot
                             cloud-init → SSH access
                                            ↓
                                  Ansible → packages and services
```

Think of a new apartment. Terraform arranges the space, cloud-init hands over the first key, and Ansible checks that the contents match your list each time it visits.

| Layer | Job | How we checked it |
| --- | --- | --- |
| KVM, QEMU and libvirt | The kernel accelerates virtualization, QEMU provides virtual hardware, libvirt manages the VM | Inspect the domain, attached disks and network interfaces |
| Terraform | Describe desired infrastructure and track which real objects belong to it | Review a plan, apply approved changes, then plan again |
| cloud-init | Read seed data for initial identity, network and authorized keys | Check the guest hostname and cloud-init status |
| Ansible | Use inventory and SSH to converge guest configuration | Check connectivity, then repeat the playbook and inspect changes |

## What survives?

| Event | What remains |
| --- | --- |
| Stop a persistent VM normally | Saved definition and disks. Running processes end. |
| Plain `virsh destroy` | Abrupt power-off. A persistent definition and disks ordinarily remain. Unsaved writes are at risk. |
| Remove a persistent domain definition | Separate disk files can remain. Storage removal depends on the operation and options. |
| Lose Terraform state | Real objects can still exist. Terraform loses the mapping needed to manage them safely. |

**Your prediction.** You expected shutdown to keep the VM and disk, and initially expected a clean plan. The first part held. With `running = true`, Terraform proposed **0 additions, 1 change, 0 destructions**. The plan left the VM stopped. [Lifecycle evidence](../experiments/00-learning-run.md)

## Common mix-ups

- **Configuration, lock file, state.** Configuration states the goal. The provider lock file pins provider selections and checksums. State connects resource addresses to real objects. A plan previews changes. Apply executes the reviewed changes.
- **Capacity and space used.** Our base image exposed 3 GiB of virtual capacity while occupying about 326 MiB. Enlarging a virtual disk can still leave a smaller partition or filesystem inside the guest.
- **Copy-on-write.** Each VM writes changes into its own overlay and reads unchanged blocks from the shared base. That saves space but makes the backing image a dependency.
- **Route, firewall, listener.** A route gets traffic to a destination, a firewall can allow or block it, and a process must listen there. Opening a firewall rule cannot create a missing route.
- **NAT and bridging.** Our private guest could initiate outbound traffic through NAT. Moving its NIC onto the LAN bridge later let Windows reach it directly. DHCP addresses may change. Check the MAC, UUID and trusted SSH key before reusing an address. [LAN migration](../experiments/01h-lan-access.md)

## Quick self-test

<details><summary>Why did two consecutive Terraform plans propose the same addition?</summary>

Neither plan created the object. The desired resource was still missing.
</details>

<details><summary>Both Ansible runs reported zero changes. Did we prove the playbook installed curl?</summary>

No. The guest already met the requirement. You correctly predicted the unchanged repeat. Proving installation from scratch would require evidence of an initially missing package.
</details>

<details><summary>Does Ansible ping prove that the web API is healthy?</summary>

It demonstrates remote module execution over the configured connection, including working Python in our lab. Test HTTP and the response body separately.
</details>
