terraform {
  required_providers {
    limentin = {
      source = "limentin/limentin"
    }
  }
}

# The key comes from LIMENTIN_KEY in the environment.
provider "limentin" {
  address = "https://gateway.example.com/api"
}

resource "limentin_pool" "web" {
  name    = "web"
  servers = ["10.0.0.11:8000", "10.0.0.12:8000"]
  health  = { path = "/health" }
}

resource "limentin_virtual_server" "shop" {
  name   = "shop"
  listen = "0.0.0.0:443"
  hosts  = ["shop.example.com"]
  routes = [{ path = "/", pool = limentin_pool.web.name }]
}

resource "limentin_certificate" "shop" {
  name        = "shop"
  certificate = "/etc/limentin/shop.pem"
  key         = "/etc/limentin/shop.key"
}

resource "limentin_listener" "https" {
  address = limentin_virtual_server.shop.listen
  tls     = { certificates = [limentin_certificate.shop.name] }
}
