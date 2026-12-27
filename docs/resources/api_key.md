---
page_title: "limentin_api_key"
description: "Keys for programs. The rule `api_key` checks them."
---

# limentin_api_key

Keys for programs. The rule `api_key` checks them.

## Options

- `name` (required, text): Its name, for rules.
- `file` (required, text): The file with the lines that `limentin key` writes.
- `from` (optional, text): Where the key is, such as `${query.key}`. Without it, the header `X-API-Key`.
- `plans` (optional, names with table): How much a key may ask for, by the name of its plan.
  - `requests` (required, whole number): So many requests.
  - `per` (required, text): In what time. One of `minute`, `hour`, `day`, `month`.
- `usage_file` (optional, text): A file that remembers what was used after a restart.

## Import

```bash
terraform import limentin_api_key.example <name>
```
