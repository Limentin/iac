---
page_title: "limentin_ai"
description: "Which AI models clients can ask for, who answers for them, and the budgets."
---

# limentin_ai

Which AI models clients can ask for, who answers for them, and the budgets.

## Options

- `name` (required, text): Its name, for routes.
- `models` (required, list of table): The models that clients can ask for.
  - `name` (required, text): The name that clients use.
  - `aliases` (optional, list of text): Other names for it. `gpt-*` stands for all that begin like this.
  - `when` (optional, text): Only for requests for which this holds.
  - `to` (required, list of table): Who answers. With several, `share` says who gets how much.
    - `provider` (required, text): The name of an `ai_providers`.
    - `model` (optional, text): The name that the model has there.
    - `share` (optional, number): Its share in percent.
    - `price` (optional, table): What it costs, for budgets.
  - `otherwise` (optional, list of table): Who answers when none of `to` can, one after the other.
    - `provider` (required, text): The name of an `ai_providers`.
    - `model` (optional, text): The name that the model has there.
    - `share` (optional, number): Its share in percent.
    - `price` (optional, table): What it costs, for budgets.
- `budgets` (optional, list of table): How much each user may use.
  - `name` (required, text): Its name, for logs.
  - `by` (required, text): Who is counted apart, such as `${user}`. For `${client}` with IPv6, all addresses of a `/64` are one client.
  - `when` (optional, text): Only counts requests for which this holds.
  - `tokens` (optional, whole number): So many tokens.
  - `cost` (optional, number): So much money.
  - `per` (required, text): In what time. One of `minute`, `hour`, `day`, `month`.
- `usage_file` (optional, text): A file that remembers what was used after a restart.
- `largest_request_bytes` (optional, whole number): The longest request. Without it: `33554432`.
- `first_word_seconds` (optional, whole number): How long somebody may take for the first word before the next one is asked. Without it: `120`.
- `answer_seconds` (optional, whole number): How long a whole answer may take. Without it: `600`.
- `capture_prompts` (optional, true or false): Prompts can be in logs and captures. Without it: `false`.

## Import

```bash
terraform import limentin_ai.example <name>
```
