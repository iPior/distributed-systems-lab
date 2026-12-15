resource "libvirt_cloudinit_disk" "seed" {
  for_each = local.nodes

  name           = "${each.key}-seed.iso"
  pool           = libvirt_pool.lab.name
  user_data      = templatefile("${path.module}/../cloud-init/user-data.yaml", { node_name = each.key })
  network_config = file("${path.module}/../cloud-init/network-config.yaml")
  meta_data      = templatefile("${path.module}/../cloud-init/meta-data.yaml", { node_name = each.key })
}