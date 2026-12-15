locals {
  nodes = {
    "dsl-node-01" = {
      vcpu   = 1
      memory = 2048
      mac    = "52:54:00:56:8a:8a"
    }
    "dsl-node-02" = {
      vcpu   = 1
      memory = 2048
      mac    = "52:54:00:56:8a:8b"
    }
    "dsl-node-03" = {
      vcpu   = 1
      memory = 2048
      mac    = "52:54:00:56:8a:8c"
    }
    "dsl-haproxy-01" = {
      vcpu   = 1
      memory = 1024
      mac    = "52:54:00:56:8a:8d"
    }
  }
}
