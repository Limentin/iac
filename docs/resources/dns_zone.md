---
page_title: "limentin_dns_zone"
description: "Zones of DNS that this gateway answers for."
---

# limentin_dns_zone

Zones of DNS that this gateway answers for.

## Options

- `name` (required, text): The name, such as `shop.example`.
- `name_servers` (optional, list of text): The names of all servers that answer for it.
- `contact` (optional, text): Who takes care of it, such as `hostmaster@shop.example`.
- `seconds` (optional, whole number): How long others may keep an answer that says nothing about it. Without it: `3600`.
- `file` (optional, text): A zone file.
- `records` (optional, text): Instead: the lines of a zone file.
- `names` (optional, list of table): Names that lead to `sites`.
  - `name` (required, text): The name in the zone. `@` is the zone itself.
  - `sites` (required, list of text or table): The sites. The name of one is enough.
    - `site` (required, text): The name of a `sites`.
    - `when` (optional, text): For whom, such as `table.continent == 'EU'`.
    - `weight` (optional, whole number): How much it gets compared with the others. Without it: `1`.
    - `group` (optional, whole number): Sites with a higher number only help when all with a lower one are gone. Without it: `0`.
  - `seconds` (optional, whole number): How long others may keep the answer. Without it: `30`.
  - `https` (optional, list of text): Protocols for an HTTPS record, such as `h3` and `h2`.
  - `answers` (optional, whole number): How many sites one answer names. Without it: `1`.
  - `stay` (optional, true or false): A network keeps its site for as long as nothing changes. Without it: `false`.

## Import

```bash
terraform import limentin_dns_zone.example <name>
```
