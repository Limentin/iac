---
page_title: "limentin_split"
description: "Shares visitors out, such as for trying a new design. Rules ask with `split.<name>`."
---

# limentin_split

Shares visitors out, such as for trying a new design. Rules ask with `split.<name>`.

## Options

- `name` (required, text): Its name, for rules.
- `by` (required, text): What tells visitors apart, such as `${visitor}`.
- `parts` (required, list of table): The parts.
  - `value` (required, text): What rules see.
  - `percent` (optional, number): Its share.
  - `weight` (optional, whole number): Instead of percent: how much compared with the others.

## Import

```bash
terraform import limentin_split.example <name>
```
