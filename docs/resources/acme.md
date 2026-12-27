---
page_title: "limentin_acme"
description: "Where the gateway gets certificates by itself."
---

# limentin_acme

Where the gateway gets certificates by itself.

## Options

- `folder` (required, text): The folder where it keeps the certificates and its account.
- `terms_agreed` (required, true or false): You agree with the terms of the authority.
- `contact` (optional, text): Where the authority can write to, such as `mailto:admin@example.com`.
- `directory` (optional, text): The address of the authority. Without it: `https://acme-v02.api.letsencrypt.org/directory`.
- `authorities` (optional, text): A file with the authorities to trust when talking to it, for tests.
- `dns_command` (optional, text): A program that changes DNS, for names with a star. It runs as `<command> add|remove <name> <value>`.
- `dns_seconds` (optional, whole number): How long to wait after such a change. Without it: `30`.

## Import

```bash
terraform import limentin_acme.example acme
```
