---
page_title: "limentin_site"
description: "The places where a service runs, for names in DNS that lead to one that works."
---

# limentin_site

The places where a service runs, for names in DNS that lead to one that works.

## Options

- `name` (required, text): Its name, for `dns_zones`.
- `addresses` (required, list of text): Its public addresses.
- `pools` (optional, list of text): It works while there is a server in all of these.
- `gateways` (optional, list of text): The gateways that stand there and say so. Without any, this gateway looks by itself.
- `enabled` (optional, true or false): With `false`, nobody is sent there. Without it: `true`.

## Import

```bash
terraform import limentin_site.example <name>
```
