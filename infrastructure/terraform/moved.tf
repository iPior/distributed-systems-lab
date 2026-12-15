moved {
  from = libvirt_domain.node
  to   = libvirt_domain.node["dsl-node-01"]
}

moved {
  from = libvirt_volume.guest
  to   = libvirt_volume.guest["dsl-node-01"]
}

moved {
  from = libvirt_cloudinit_disk.seed
  to   = libvirt_cloudinit_disk.seed["dsl-node-01"]
}
