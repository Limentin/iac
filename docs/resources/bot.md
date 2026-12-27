---
page_title: "limentin_bot"
description: "Keeps out programs that nobody invited. The rule `bots` turns it on."
---

# limentin_bot

Keeps out programs that nobody invited. The rule `bots` turns it on.

## Options

- `name` (required, text): Its name, for rules.
- `known` (optional, list of table): Programs that are welcome, such as search engines.
  - `name` (required, text): Its name, for logs.
  - `agent` (required, text): What its `User-Agent` has in it.
  - `networks` (optional, list of text): The networks that it comes from. Whoever has the name but not the address is refused.
  - `files` (optional, list of text): Files with these networks, as search engines publish them.
- `challenge` (optional, true or false): Everybody else gets a page once whose script solves a riddle. Without it: `true`.
- `work_bits` (optional, whole number): How hard the riddle is. Each one more doubles the work. Without it: `16`.
- `hours` (optional, whole number): How long the answer counts. Without it: `24`.
- `cookie` (optional, text): The name of the cookie with the answer. Without it: `visit`.

## Import

```bash
terraform import limentin_bot.example <name>
```
