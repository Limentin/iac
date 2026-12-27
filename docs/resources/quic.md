---
page_title: "limentin_quic"
description: "Options of QUIC, which HTTP/3 runs on."
---

# limentin_quic

Options of QUIC, which HTTP/3 runs on.

## Options

- `address_check` (optional, text): When new clients have to show that their address is their own, which costs one round trip. One of `under-load`, `always`. Without it: `under-load`.
- `connections_per_client` (optional, whole number): The most connections of one address, or of one `/64` with IPv6, before that address has to show that it is real. Without it: `256`.
- `server_id` (optional, text): The number of this gateway in hexadecimal, for a load balancer for UDP in front of several gateways.
- `server_id_key` (optional, text): The key that hides `server_id`, 32 hexadecimal digits. All gateways have the same.
- `server_id_rotation` (optional, whole number): Which of up to seven keys this is, while keys are replaced. Without it: `0`.
- `debug_folder` (optional, text): A folder that gets one file for each connection, in the format qlog.

## Import

```bash
terraform import limentin_quic.example quic
```
