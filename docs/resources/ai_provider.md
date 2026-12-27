---
page_title: "limentin_ai_provider"
description: "Who has AI models: your own servers, or a company."
---

# limentin_ai_provider

Who has AI models: your own servers, or a company.

## Options

- `name` (required, text): Its name, for `to` and `otherwise`.
- `pool` (required, text): The pool with its servers.
- `speaks` (optional, text): Whose words it understands. The gateway translates. One of `openai`, `anthropic`. Without it: `openai`.
- `key_file` (optional, text): A file with the key that the gateway adds.
- `base_path` (optional, text): What stands before `/chat/completions` there. Without it: `/v1`.
- `load_path` (optional, text): Where its servers say how busy they are, such as `/metrics`.
- `pass_headers` (optional, list of text): Headers of clients that may go on to it.

## Import

```bash
terraform import limentin_ai_provider.example <name>
```
