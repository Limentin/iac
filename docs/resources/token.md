---
page_title: "limentin_token"
description: "Whose tokens count. The rule `token` checks them."
---

# limentin_token

Whose tokens count. The rule `token` checks them.

## Options

- `name` (required, text): Its name, for rules.
- `issuer` (required, text): Who makes them, letter by letter as in the token.
- `audience` (optional, text or list of text): Whom they are for. Without it, tokens for other services count too.
- `keys_file` (optional, text): A file with the public keys, as JWKS.
- `keys_url` (optional, text): The address of the public keys. Without any of the three, the issuer says where they are.
- `secret_file` (optional, text): A file with a shared secret, for HS256.
- `algorithms` (optional, text or list of text): Only signatures of these kinds, such as `ES256` or `ML-DSA-65`.
- `type` (optional, text): Only tokens with this `typ`, such as `at+jwt`.
- `from` (optional, text): Where the token is, such as `${cookie.token}`. Without it, `Authorization: Bearer`.
- `user` (optional, text): Which value of the token is `user`. Without it: `sub`.
- `leeway_seconds` (optional, whole number): How far clocks may be apart. Without it: `30`.
- `authorities` (optional, text): The file with the authorities that sign the certificate of the issuer, in PEM.

## Import

```bash
terraform import limentin_token.example <name>
```
