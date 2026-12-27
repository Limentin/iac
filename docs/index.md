---
page_title: "Limentin"
description: "The config of a Limentin gateway, over its config API."
---

# Limentin

The config of a Limentin gateway, over its config API.

## Example

```terraform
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
```

## Options

- `address` (optional): Where the config API is: `https://gateway.example.com/api`, or `unix:/run/limentin/admin.sock` on the gateway's own computer. Without it: `LIMENTIN_ADDRESS` in the environment.
- `ca_file` (optional): The certificate of a private authority, as PEM, if one signed the certificate of the API.
- `key` (optional): The API key of a user with the role `admin`. Better in the environment, as `LIMENTIN_KEY`. A Unix socket needs none.
- `save` (optional): Writes the config into the file of the gateway after each change, so that it survives a restart. Without it: `true`.

## How it works

- **One resource for each entry of the config,** with the same options and the same names as in the config file. The [reference of the gateway](https://github.com/Limentin/engine/tree/main/guide) describes them at length.
- **Terraform only touches what it made or imported.** Everything else in the file stays, comments too. So a file written by hand and Terraform can share a gateway.
- **Names that lead to other entries** are best written as references, such as `pool = limentin_pool.web.name`. Then Terraform makes the pool first and removes it last.
- **Wrong options and wrong types show in the plan.** What only the gateway can know shows when it is applied, and the gateway goes on with the config from before.
- **Each change is a config of its own.** The gateway checks it, takes it over without cutting a connection, and keeps the last 50.

## Things to know

- A gateway needs `[admin]` with a socket in its file before Terraform can reach it. For another computer, it also needs a route with `admin = true` behind a key. `limentin new console` writes such a config.
- To rename an entry that others use, let Terraform make the new one first: `lifecycle { create_before_destroy = true }`.
- An entry of `limentin_listener` needs something that listens there. Take the address from it, as in `address = limentin_virtual_server.shop.listen`.
- In a cluster, ask any of the gateways: they share the config.

## Resources

- [limentin_virtual_server](resources/virtual_server.md): Sites and APIs: the addresses where clients come in with HTTP, and where each path goes.
- [limentin_stream](resources/stream.md): TCP and UDP that isn't HTTP, such as a database, DNS or a game.
- [limentin_forward_proxy](resources/forward_proxy.md): The way out: programs and people inside reach the internet through these.
- [limentin_mqtt](resources/mqtt.md): Connected devices that speak MQTT, and their brokers.
- [limentin_dns](resources/dns.md): Answers questions of DNS.
- [limentin_dns_zone](resources/dns_zone.md): Zones of DNS that this gateway answers for.
- [limentin_site](resources/site.md): The places where a service runs, for names in DNS that lead to one that works.
- [limentin_ai_provider](resources/ai_provider.md): Who has AI models: your own servers, or a company.
- [limentin_ai](resources/ai.md): Which AI models clients can ask for, who answers for them, and the budgets.
- [limentin_mcp](resources/mcp.md): Tools that AI models can call.
- [limentin_pool](resources/pool.md): The servers behind the gateway. Those of one pool stand in for each other.
- [limentin_listener](resources/listener.md): Options of addresses, such as TLS. An address without any needs no entry.
- [limentin_certificate](resources/certificate.md): Certificates from files, or ones that the gateway gets by itself.
- [limentin_acme](resources/acme.md): Where the gateway gets certificates by itself.
- [limentin_trusted_proxies](resources/trusted_proxies.md): Networks of proxies in front of the gateway. Only they are believed when they say who the client is.
- [limentin_cookie_secret_file](resources/cookie_secret_file.md): A file with the secret that protects the cookies of the gateway. Several gateways need the same one.
- [limentin_limits](resources/limits.md): Limits for the whole gateway.
- [limentin_webrtc](resources/webrtc.md): Calls between browsers and media servers.
- [limentin_quic](resources/quic.md): Options of QUIC, which HTTP/3 runs on.
- [limentin_admin](resources/admin.md): The config API, and who may use it.
- [limentin_cluster](resources/cluster.md): Other gateways that share the config and the work with this one.
- [limentin_policy](resources/policy.md): Rules with a name, to use in several places.
- [limentin_table](resources/table.md): Tables that answer one text with another. Rules ask them with `table.<name>`.
- [limentin_split](resources/split.md): Shares visitors out, such as for trying a new design. Rules ask with `split.<name>`.
- [limentin_counter](resources/counter.md): Counts events, such as wrong passwords. Rules ask with `counter.<name>`.
- [limentin_limiter](resources/limiter.md): How much each client may ask for. The rule `limit` uses them.
- [limentin_plugin](resources/plugin.md): Code of your own, in a sandbox. The rule `plugin` runs it.
- [limentin_cache](resources/cache.md): Room for answers that are kept. The rule `cache` uses it.
- [limentin_token](resources/token.md): Whose tokens count. The rule `token` checks them.
- [limentin_sign_in](resources/sign_in.md): Identity providers where people sign in. The rule `sign_in` sends them there.
- [limentin_api_key](resources/api_key.md): Keys for programs. The rule `api_key` checks them.
- [limentin_credential](resources/credential.md): Secrets that the gateway adds for a backend. The rule `credentials` names them.
- [limentin_filter](resources/filter.md): Looks for attacks in requests. The rule `filter` turns it on.
- [limentin_bot](resources/bot.md): Keeps out programs that nobody invited. The rule `bots` turns it on.
- [limentin_plugin_signers](resources/plugin_signers.md): Files with public keys. With them, every plugin needs a signature.
- [limentin_access_logs](resources/access_logs.md): Logs about requests, connections and calls.
- [limentin_error_logs](resources/error_logs.md): What the gateway says about its own work, and why requests failed. Without any, only the former goes to the error output.
- [limentin_metrics](resources/metrics.md): Numbers for Prometheus.
- [limentin_traces](resources/traces.md): Traces for OpenTelemetry.
