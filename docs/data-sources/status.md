---
page_title: "limentin_status"
description: "What works and what doesn't, for a `check` after a change."
---

# limentin_status

What works and what doesn't, for a `check` after a change.

## Example

```terraform
check "the_shop_works" {
  data "limentin_status" "now" {}

  assert {
    condition     = data.limentin_status.now.pools["web"].up > 0
    error_message = "No server of the pool web answers."
  }
}
```

## What it tells

- `certificates`: Certificates, by name.
  - `days_left`: How many days it is still valid.
  - `hosts`: For which names it is.
- `config_version`: The number of the config in use.
- `pools`: Pools, by name.
  - `servers`: The servers.
    - `address`: Its address.
    - `reason`: Why it is down.
    - `state`: `up`, `down`, `drain`, `offline`, or `unproven` before the first health check.
  - `up`: How many of its servers answer.
- `program`: The version of the gateway.
- `virtual_servers`: Virtual servers and streams, by name.
  - `listen`: The addresses.
  - `state`: `up`, `down` or `off`.
