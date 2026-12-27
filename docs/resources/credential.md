---
page_title: "limentin_credential"
description: "Secrets that the gateway adds for a backend. The rule `credentials` names them."
---

# limentin_credential

Secrets that the gateway adds for a backend. The rule `credentials` names them.

## Options

- `name` (required, text): Its name, for rules.
- `header` (optional, text): The header that it goes into. Without it: `authorization`.
- `value_file` (optional, text): A file with a fixed value.
- `before` (optional, text): What stands before the value, such as `Bearer `.
- `user` (optional, text): Instead: a name, with `password_file`.
- `password_file` (optional, text): A file with the password.
- `token_url` (optional, text): Instead: where the gateway gets a token, and a new one in time.
- `client_id` (optional, text): The name that the gateway has there.
- `client_secret_file` (optional, text): A file with its secret.
- `scopes` (optional, list of text): What to ask for.
- `ask` (optional, names with text): More words for that request.
- `authorities` (optional, text): The file with the authorities that sign the certificate there, in PEM.

## Import

```bash
terraform import limentin_credential.example <name>
```
