---
page_title: "limentin_limiter"
description: "How much each client may ask for. The rule `limit` uses them."
---

# limentin_limiter

How much each client may ask for. The rule `limit` uses them.

## Example

```terraform
resource "limentin_limiter" "each_client" {
  name     = "each-client"
  by       = "$${client}" # Two dollars, or Terraform would look for something called client.
  requests = 100
}
```

## Options

- `name` (required, text): Its name, for the rule `limit`.
- `by` (required, text): Who is counted apart, such as `${client}` or `${user}`. With IPv6, all addresses of a `/64` are one client.
- `requests` (optional, whole number): So many requests in `seconds`.
- `seconds` (optional, whole number): The time for `requests`. Without it: `1`.
- `burst` (optional, whole number): So many more at once after a break. Without it: `0`.
- `concurrent` (optional, whole number): The most requests at the same time.
- `bytes_per_second` (optional, whole number): How fast answers go out.
- `status` (optional, whole number): What the others get. Without it: `429`.
- `dry_run` (optional, true or false): Only writes down whom it would refuse. Without it: `false`.
- `entries` (optional, whole number): The most clients that are remembered. Without it: `100000`.

## Import

```bash
terraform import limentin_limiter.example <name>
```
