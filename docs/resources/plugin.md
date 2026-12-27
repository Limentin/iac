---
page_title: "limentin_plugin"
description: "Code of your own, in a sandbox. The rule `plugin` runs it."
---

# limentin_plugin

Code of your own, in a sandbox. The rule `plugin` runs it.

## Options

- `name` (required, text): Its name, for rules.
- `file` (optional, text): The WebAssembly file.
- `service` (optional, table): Instead of `file`: a service of yours, which gets requests as JSON.
  - `pool` (required, text): The pool with the service.
  - `path` (required, text): The path to ask for.
  - `steps` (required, list of text): When it is asked: `request`, `answer` or both.
  - `body_bytes` (optional, whole number): How much of the body it gets. Without it: `0`.
- `settings` (optional, table): Whatever the plugin wants to know.
- `facts` (optional, names with text): What it is told besides the request, such as `{ client = "${client}" }`.
- `files` (optional, names with text): Files that it can read, by the name that it knows them by.
- `pools` (optional, list of text): Pools that it can ask.
- `on_failure` (optional, text): What happens to the request when it fails. One of `pass`, `refuse`.
- `wait_ms` (optional, whole number): The longest that one step can take, with all that it waits for.
- `cpu_ms` (optional, whole number): The longest that one step can compute.
- `memory_mb` (optional, whole number): The memory of each copy.
- `instances` (optional, whole number): The most copies at the same time.
- `requests_per_instance` (optional, whole number): A new copy takes over after so many requests.
- `table_entries` (optional, whole number): The most entries in the table that its copies share.

## Import

```bash
terraform import limentin_plugin.example <name>
```
