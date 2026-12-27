---
page_title: "limentin_listener"
description: "Options of addresses, such as TLS. An address without any needs no entry."
---

# limentin_listener

Options of addresses, such as TLS. An address without any needs no entry.

## Options

- `address` (required, text): The address, written as in `listen`.
- `protocol` (optional, text): Whether the options are for TCP, which includes HTTP/3, or for a UDP stream. One of `tcp`, `udp`. Without it: `tcp`.
- `interface` (optional, text): Only the traffic of this network interface, such as `eth0`. Linux only.
- `proxy_protocol` (optional, true or false): Connections begin with a PROXY protocol header, which says who the client is. Only `trusted_proxies` can send one. Without it: `false`.
- `backlog` (optional, whole number): How many connections may wait to be accepted.
- `keepalive` (optional, true or false): Whether the system checks if silent clients are still there.
- `receive_buffer` (optional, whole number): What the system keeps of what clients send, in bytes.
- `send_buffer` (optional, whole number): What the system keeps of what clients get, in bytes.
- `http2` (optional, true or false): HTTP/2. It is on with TLS, and off without.
- `http3` (optional, true or false): HTTP/3. It is on with TLS when it can work. With `true`, it is an error when it can't.
- `http3_port` (optional, whole number): The UDP port that clients are told, when something in between changes it.
- `tls` (optional, table): TLS, with its certificates.
  - `certificates` (required, list of text): Names of `certificates`. The name that a client asks for chooses one, and otherwise it is the first.
  - `min_version` (optional, text): The oldest version that a client may use. One of `1.2`, `1.3`. Without it: `1.2`.
  - `client_certificates` (optional, table): Asks clients for a certificate.
    - `authorities` (required, text): The file with the authorities that sign them, in PEM.
    - `required` (optional, true or false): With `false`, clients without one get in too. Without it: `true`.
    - `verify` (optional, true or false): With `false`, any certificate gets in, and only rules can tell. Without it: `true`.
    - `revoked` (optional, text): A file with the certificates that don't count any more, in PEM or DER.
    - `post_quantum_certificates` (optional, true or false): Only certificates that a quantum computer can't fake. Without it: `false`.
  - `post_quantum` (optional, text): Keys that a quantum computer can't find out. `required` refuses clients that can't, and needs `min_version` 1.3. One of `preferred`, `required`, `off`. Without it: `preferred`.
  - `early_data` (optional, true or false): Clients that come back send their first GET at once. Somebody who recorded it could send it again, so it only suits what changes nothing. Without it: `false`.

## Import

```bash
terraform import limentin_listener.example <address>
```

For UDP, write `udp:` in front of the address.
