resource "limentin_pool" "app" {
  name    = "app"
  servers = ["127.0.0.1:3000"]
}

resource "limentin_virtual_server" "shop" {
  name   = "shop"
  listen = "127.0.0.1:18473"
  hosts  = ["shop.example.com"]
  rules = [
    { when = "client in ['192.0.2.0/24']", answer = { status = 403 } },
  ]
  routes = [
    { path = "/", pool = limentin_pool.app.name },
    { path = "/old", rules = [{ redirect = "/new" }] },
  ]
}
