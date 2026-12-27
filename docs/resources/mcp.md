---
page_title: "limentin_mcp"
description: "Tools that AI models can call."
---

# limentin_mcp

Tools that AI models can call.

## Options

- `name` (required, text): Its name, for routes.
- `pool` (required, text): The pool with the servers that have the tools.
- `tools` (optional, list of table): Who may use which. The first that fits counts.
  - `when` (optional, text): For whom, such as `user == 'research'`.
  - `allow` (optional, list of text): The tools, such as `read_*`.
  - `deny` (optional, list of text): Tools of these that are left out.
- `largest_message_bytes` (optional, whole number): The longest message. Without it: `33554432`.

## Import

```bash
terraform import limentin_mcp.example <name>
```
