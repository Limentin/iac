---
page_title: "limentin_cache"
description: "Room for answers that are kept. The rule `cache` uses it."
---

# limentin_cache

Room for answers that are kept. The rule `cache` uses it.

## Options

- `name` (required, text): Its name, for rules.
- `memory_mb` (optional, whole number): How much memory it takes. Without it: `256`.
- `largest_mb` (optional, whole number): Longer answers aren't kept. Without it: 16, or less if `memory_mb` is.
- `disk` (optional, table): Also keeps answers on disk.
  - `folder` (required, text): The folder, for this cache alone.
  - `mb` (required, whole number): How much room it takes.
  - `answers` (optional, whole number): How many answers it keeps. Then the one goes that nobody has asked for the longest. The list of them is in memory, with about 0.7 KB for each. One with a long address or long tags counts as several. Without it: `500000`.

## Import

```bash
terraform import limentin_cache.example <name>
```
