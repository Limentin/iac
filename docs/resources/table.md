---
page_title: "limentin_table"
description: "Tables that answer one text with another. Rules ask them with `table.<name>`."
---

# limentin_table

Tables that answer one text with another. Rules ask them with `table.<name>`.

## Example

```terraform
resource "limentin_table" "moved" {
  name = "moved"
  by   = "$${path}"
  entries = {
    "/team" = "/about"
    "/jobs" = "https://jobs.example.com"
  }
}
```

## Options

- `name` (required, text): Its name, for rules.
- `by` (required, text): What to look up, such as `${path}`.
- `kind` (optional, text): What the entries are: texts, networks, ranges such as `100-199`, or places from a MaxMind file. One of `text`, `network`, `range`, `place`. Without it: `text`.
- `ignore_case` (optional, true or false): Takes `A` and `a` for the same. Without it: `false`.
- `entries` (optional, names with text): The entries.
- `patterns` (optional, list of table): Regular expressions, for what isn't in `entries`.
  - `matches` (required, text): The expression.
  - `value` (required, text): The answer. `${1}` is what the first pair of brackets found.
- `file` (optional, text): A file with more entries, or the MaxMind file.
- `value` (optional, text): For places: which value of the file, such as `country.iso_code`.
- `default` (optional, text): The answer for everything else.

## Import

```bash
terraform import limentin_table.example <name>
```
