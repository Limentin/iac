---
page_title: "limentin_pool"
description: "The servers behind the gateway. Those of one pool stand in for each other."
---

# limentin_pool

The servers behind the gateway. Those of one pool stand in for each other.

## Example

```terraform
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
```

## Options

- `name` (required, text): Its name, for routes and rules.
- `servers` (required, list of text or table): The servers. An address is enough: `10.0.0.1:80`, `app.internal:80` or `unix:/run/app.sock`.
  - `address` (required, text): Its address: `10.0.0.1:80`, `app.internal:80` or `unix:/run/app.sock`.
  - `weight` (optional, whole number): How much it gets compared with the others. Without it: `1`.
  - `group` (optional, whole number): Servers with a higher number only help when those with a lower one are too few. Without it: `0`.
  - `connections` (optional, whole number): The most requests at the same time.
  - `state` (optional, text): With `drain`, only clients that belong to it still come. With `offline`, nobody does. One of `enabled`, `drain`, `offline`. Without it: `enabled`.
- `balance` (optional, text): Who gets the next request. One of `round-robin`, `least-connections`, `least-time`, `random`, `hash`. Without it: `round-robin`.
- `hash` (optional, text): With `balance = "hash"`: what leads to a server. `client`, `path`, `header:<name>`, `cookie:<name>`, or a text with values such as `${host}${path}`.
- `sticky` (optional, table): Keeps each client on its server.
  - `by` (required, text): What tells clients apart: `own-cookie`, `client`, `path`, `header:<name>` or `cookie:<name>`.
  - `cookie` (optional, text): The name of the cookie of the gateway, with `own-cookie`.
  - `seconds` (optional, whole number): How long it lasts after the last request.
  - `entries` (optional, whole number): The most clients that are remembered. Without it: `100000`.
  - `refuse_when_down` (optional, true or false): Answers with an error instead of another server when that server is gone. Without it: `false`.
- `health` (optional, table): Asks the servers again and again whether they work.
  - `path` (optional, text): Asks for this path over HTTP. With `fastcgi`, it is the `ping.path` of PHP.
  - `grpc` (optional, text): Asks the health service of gRPC about this service.
  - `host` (optional, text): The host to ask for.
  - `statuses` (optional, text): The statuses that are good, such as `200-299,401`.
  - `protocol` (optional, text): What to use for `send`, `expect` and `dns`. One of `tcp`, `udp`.
  - `send` (optional, text): Sends this text, or bytes as in `hex:0a0b`.
  - `expect` (optional, text): The answer has to have this in it.
  - `dns` (optional, text): Asks a DNS server for this name.
  - `mqtt` (optional, true or false): Says hello to a broker as a device would. Without it: `false`.
  - `command` (optional, text): Runs this program with the address and the port. The server works when it ends with 0.
  - `interval_seconds` (optional, whole number): How often. Without it: `5`.
  - `timeout_seconds` (optional, whole number): How long an answer may take. Without it: `2`.
  - `rise` (optional, whole number): How many good answers bring a server back. Without it: `2`.
  - `fall` (optional, whole number): How many bad answers take a server out. Without it: `3`.
- `passive` (optional, table): Learns from real requests which servers don't work.
  - `failures` (optional, whole number): After so many failures in a row, a server gets a break. Without it: `3`.
  - `pause_seconds` (optional, whole number): How long that break is. Without it: `10`.
- `retry` (optional, table): Asks another server when one fails. A request that may have had an effect is never repeated.
  - `attempts` (optional, whole number): The most servers for one request, with the first. Without it: `2`.
  - `within_seconds` (optional, whole number): No new try begins after this time. Without it: `5`.
  - `percent` (optional, whole number): The most tries compared with the requests, so that a broken pool isn't asked twice as much. Without it: `20`.
  - `statuses` (optional, list of whole number): Answers with these statuses count as a failure too, such as 503.
  - `again` (optional, true or false): Asks the same server again when there is no other one. Without it: `false`.
  - `pause_ms` (optional, whole number): Waits so long before each other try. Without it: `0`.
- `queue` (optional, table): Lets requests wait while every server is at its limit.
  - `length` (required, whole number): The most that wait.
  - `timeout_seconds` (required, whole number): The longest that one waits.
- `adaptive` (optional, table): Finds out by itself how many requests at once the servers answer quickly.
  - `min` (optional, whole number): Never less than this. Without it: `1`.
  - `max` (optional, whole number): Never more than this. Without it: `1000`.
- `failing` (optional, table): Refuses most requests at once while most answers are errors.
  - `percent` (required, whole number): The share of errors from which on requests are refused.
  - `seconds` (optional, whole number): The time that is looked at. Without it: `10`.
  - `requests` (optional, whole number): The least requests in that time. Without it: `20`.
- `slow_start_seconds` (optional, whole number): How long it takes until a server that came back gets its full share. Without it: `0`.
- `min_available` (optional, whole number): Servers of the next group help when fewer than so many work. Without it: `1`.
- `send_proxy_protocol` (optional, text): Tells servers who the client is, with a header in front of each connection. One of `v1`, `v2`.
- `http2` (optional, true or false): Talks HTTP/2 to the servers. It is on with `tls`, and gRPC needs it.
- `http3` (optional, true or false or text): Talks HTTP/3 to the servers while UDP gets through. `"only"` never goes back to TCP.
- `tls` (optional, table): Talks TLS to the servers. `{}` is enough.
  - `name` (optional, text): The name that the certificate of the server has to have. Without it, it is the one in `address`.
  - `names` (optional, list of text): Instead of `name`: one of these is enough.
  - `authorities` (optional, text): The file with the authorities that sign the certificates, in PEM. Without it, those of the system count.
  - `verify` (optional, true or false): With `false`, any certificate will do. Somebody in between could then read everything. Without it: `true`.
  - `certificate` (optional, text): The file with a certificate that the gateway shows to servers, in PEM.
  - `key` (optional, text): The file with its private key, in PEM.
  - `min_version` (optional, text): The oldest version that a server may use. One of `1.2`, `1.3`. Without it: `1.2`.
  - `post_quantum` (optional, text): Keys that a quantum computer can't find out. `required` refuses servers that can't. One of `preferred`, `required`, `off`. Without it: `preferred`.
  - `post_quantum_certificates` (optional, true or false): Only certificates that a quantum computer can't fake. Without it: `false`.
  - `alpn` (optional, list of text): The protocols to offer in the handshake, for a pool of streams.
  - `start_tls` (optional, text): How servers want to be asked for TLS, when they don't begin with it. One of `postgres`.
- `resolve_seconds` (optional, whole number): How often the names of servers are looked up again. Without it: `10`.
- `connect_timeout_seconds` (optional, whole number): How long connecting to a server may take. Without it, it is the one of `limits`.
- `keep` (optional, table): Connections to the servers that stay open for the next requests.
  - `connections` (optional, whole number): The most of them to each server, for each thread of the gateway. With 0, each request gets a new connection. Without it: `256`.
  - `idle_seconds` (optional, whole number): How long they stay open. It has to be shorter than the time after which the servers close them. Without it: `30`.
- `source` (optional, text or list of text): The addresses of this computer that servers see, or `client` for the one of the client.
- `agent` (optional, table): A program on each server that says how much work it can take.
  - `port` (required, whole number): Its port.
  - `interval_seconds` (optional, whole number): How often it is asked. Without it: `5`.
- `picker` (optional, table): A program that chooses the server, with the Endpoint Picker Protocol of Kubernetes.
  - `pool` (required, text): The pool with the program that chooses.
  - `open` (optional, true or false): Goes on without it when it doesn't answer. Without it: `false`.
  - `timeout_seconds` (optional, whole number): How long it may take. Without it: `10`.
  - `largest_request_bytes` (optional, whole number): The longest request that it gets to see. Without it: `33554432`.
- `fastcgi` (optional, table): The servers run scripts and speak FastCGI, such as the one of PHP.
  - `folder` (required, text): Where the server finds the scripts.
  - `follow_links` (optional, true or false): Tells the server where links in `folder` lead. Without it: `false`.
  - `script` (optional, text): This script for every request.
  - `index` (optional, text): The script for the address of a folder. Without it: `index.php`.
  - `ending` (optional, text): How the names of scripts end. Without it: `.php`.
  - `any_path` (optional, true or false): Also sends paths that don't lead to a script, such as `/about` or `/photo.jpg/a.php`. Without it, they get status 404, because PHP may run `photo.jpg` for the second one, which somebody may have uploaded. Without it: `false`.
  - `params` (optional, names with text): More values for the script. An empty text takes one away.
  - `keep` (optional, whole number): How many connections to each server stay open. Without it: `0`.
  - `unknown_length_bytes` (optional, whole number): The longest body of a request that doesn't say its length. Without it: `1048576`.

## Import

```bash
terraform import limentin_pool.example <name>
```
