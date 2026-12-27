---
page_title: "limentin_sign_in"
description: "Identity providers where people sign in. The rule `sign_in` sends them there."
---

# limentin_sign_in

Identity providers where people sign in. The rule `sign_in` sends them there.

## Options

- `name` (required, text): Its name, for rules.
- `issuer` (required, text): The address of the provider, letter by letter as it writes it.
- `client_id` (required, text): The name that the gateway has there.
- `client_secret_file` (optional, text): A file with its secret.
- `scopes` (optional, list of text): What to ask the provider for. Without it: `[
            "openid",
            "profile",
            "email"
          ]`.
- `ask` (optional, names with text): More words for the page of the provider, such as `{ prompt = "login" }`.
- `path` (optional, text): The path that the gateway keeps for itself. The provider sends people back to `<path>/done`. Without it: `/.sign-in`.
- `cookie` (optional, text): The name of the cookie. Without it: `sign-in`.
- `user` (optional, text): Which value of the provider is `user`. Without it: `sub`.
- `user_info` (optional, true or false): Asks the provider for more values. Without it: `false`.
- `idle_minutes` (optional, whole number): A session ends when nobody used it for so long. Without it: `480`.
- `longest_hours` (optional, whole number): Any session ends after so long. Without it: `24`.
- `sessions` (optional, whole number): The most sessions. Without it: `100000`.
- `pass_token` (optional, true or false): The server gets the token of the user. Without it: `false`.
- `authorities` (optional, text): The file with the authorities that sign the certificate of the provider, in PEM.

## Import

```bash
terraform import limentin_sign_in.example <name>
```
