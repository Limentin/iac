---
page_title: "limentin_admin"
description: "The config API, and who may use it."
---

# limentin_admin

The config API, and who may use it.

## Options

- `socket` (optional, text): The Unix socket that `limentin status` and the other commands use.
- `users` (optional, list of table): Who may use the API through a route with `admin = true`.
  - `name` (required, text): The name, as the rules of the route find it out.
  - `role` (required, text): A viewer only looks. An operator also drains servers, changes tables, purges and signs people out. An admin also changes the config. One of `viewer`, `operator`, `admin`.
- `change_log` (optional, text): A file that gets a line for each change, and for each that was refused.

## Import

```bash
terraform import limentin_admin.example admin
```
