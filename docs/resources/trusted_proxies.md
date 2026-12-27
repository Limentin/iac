---
page_title: "limentin_trusted_proxies"
description: "Networks of proxies in front of the gateway. Only they are believed when they say who the client is."
---

# limentin_trusted_proxies

Networks of proxies in front of the gateway. Only they are believed when they say who the client is.

## Example

```terraform
resource "limentin_trusted_proxies" "all" {
  value = ["10.0.0.0/8"]
}
```

## Options

- `value` (required, list of text): Networks of proxies in front of the gateway. Only they are believed when they say who the client is.

## Import

```bash
terraform import limentin_trusted_proxies.example trusted_proxies
```
