---
page_title: "limentin_counter"
description: "Counts events, such as wrong passwords. Rules ask with `counter.<name>`."
---

# limentin_counter

Counts events, such as wrong passwords. Rules ask with `counter.<name>`.

## Options

- `name` (required, text): Its name, for rules.
- `by` (required, text): What is counted apart, such as `${client}`. With IPv6, all addresses of a `/64` are one client.
- `seconds` (required, whole number): The time that is looked at.
- `entries` (optional, whole number): The most clients that are remembered. Without it: `100000`.

## Import

```bash
terraform import limentin_counter.example <name>
```
