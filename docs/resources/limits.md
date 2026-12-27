---
page_title: "limentin_limits"
description: "Limits for the whole gateway."
---

# limentin_limits

Limits for the whole gateway.

## Example

```terraform
resource "limentin_limits" "all" {
  connections = 50000
}
```

## Options

- `threads` (optional, whole number): How many threads work on connections. Without it, one for each processor.
- `connections` (optional, whole number): The most open connections of clients on each address. Without it: `10000`.
- `udp_sessions` (optional, whole number): The most sessions of UDP streams, all together. Without it: `10000`.
- `header_timeout_seconds` (optional, whole number): How long a client may take for the header of a request. Without it: `30`.
- `connect_timeout_seconds` (optional, whole number): How long connecting to a server may take. Without it: `5`.
- `idle_timeout_seconds` (optional, whole number): How long nothing may move on a connection. Without it: `60`.
- `shutdown_timeout_seconds` (optional, whole number): How long open requests may go on when the gateway stops. Without it: `30`.
- `max_request_bytes` (optional, whole number): The longest body of a request. 0 is no limit. Without it: `0`.
- `inspect_bytes` (optional, whole number): How much of a body rules can see. A longer one is refused when a rule needs it. Without it: `65536`.
- `buffer_folder` (optional, text): The folder for answers that wait on disk. Without it, the one of the system for such files.

## Import

```bash
terraform import limentin_limits.example limits
```
