variable "workers" {
  type    = list(string)
  default = ["10.0.0.11", "10.0.0.12", "10.0.0.13"]
}

resource "limentin_pool" "web" {
  name    = "web"
  servers = [for ip in var.workers : { address = "${ip}:8000", connections = 100 }]
  balance = "least-connections"
  health  = { path = "/health", interval_seconds = 5 }
}
