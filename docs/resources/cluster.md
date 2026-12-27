---
page_title: "limentin_cluster"
description: "Other gateways that share the config and the work with this one."
---

# limentin_cluster

Other gateways that share the config and the work with this one.

## Options

- `listen` (optional, text): Where they talk to each other, if that isn't the address in `members`.
- `secret_file` (required, text): The file with the secret that they share, up to four lines with the newest first.
- `members` (optional, list of table): All of them, with this one.
  - `name` (required, text): Its name, as in `--name`.
  - `address` (required, text): Its address and port, over TCP and UDP.
  - `values` (optional, names with text): What the config means on this gateway by `${gateway.<name>}`.
- `members_from` (optional, text): Instead: a name in DNS that stands for all of them, with the port.
- `silence_seconds` (optional, whole number): One is gone when nothing came from it for so long. Without it: `3`.
- `same_config` (optional, true or false): With `false`, each gets its config from elsewhere. Without it: `true`.
- `addresses` (optional, list of table): Addresses that one of them has, and the next one when that one is gone. Linux only.
  - `address` (required, text): The address with its network, such as `192.0.2.10/24`.
  - `interface` (required, text): The network interface, such as `eth0`.
  - `first` (optional, text): The gateway that gets it back as soon as it can.
  - `gateways` (optional, list of text): Only these can have it.

## Import

```bash
terraform import limentin_cluster.example cluster
```
