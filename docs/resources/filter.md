---
page_title: "limentin_filter"
description: "Looks for attacks in requests. The rule `filter` turns it on."
---

# limentin_filter

Looks for attacks in requests. The rule `filter` turns it on.

## Options

- `name` (required, text): Its name, for rules.
- `mode` (optional, text): Whether it only writes down what it finds, or refuses it. One of `watch`, `block`. Without it: `watch`.
- `attacks` (optional, true or false): The OWASP rules. Without them, only `own_rules` and `api` count. Without it: `true`.
- `rules_folder` (optional, text): Instead of the rules that come with the gateway.
- `own_rules` (optional, list of text): Files with more rules, in the language of ModSecurity.
- `level` (optional, whole number): From 1 to 4. A higher one finds more, and is wrong more often. Without it: `1`.
- `watch_level` (optional, whole number): Rules up to this level only write down what they find.
- `score` (optional, whole number): Refuses from here on. One sure sign of an attack counts 5. Without it: `5`.
- `methods` (optional, list of text): The methods that are fine. Without it: `[
            "GET",
            "HEAD",
            "POST",
            "PUT",
            "PATCH",
            "DELETE",
            "OPTIONS"
          ]`.
- `types` (optional, list of text): Content types that are fine besides the usual ones.
- `settings` (optional, names with whole number): Other settings of the rules, such as `max_num_args`.
- `body_kb` (optional, whole number): How much of a body it reads. Without it: `1024`.
- `longer` (optional, text): What happens to a longer one. One of `refuse`, `pass`. Without it: `refuse`.
- `wait_ms` (optional, whole number): The longest that a request waits for the filter. Without it: `5000`.
- `answers` (optional, table): Also reads answers, for errors and data that leak out.
  - `score` (optional, whole number): Refuses from here on. Without it: `4`.
  - `body_kb` (optional, whole number): How much of an answer it reads. Without it: `512`.
- `api` (optional, table): Checks requests against the description of an API.
  - `file` (required, text): The description, in OpenAPI 3.
  - `below` (optional, text): The path that the API is below.
  - `other_paths` (optional, text): What happens to paths that aren't in it. One of `refuse`, `pass`. Without it: `refuse`.
- `except` (optional, list of table): What isn't an attack. `limentin found` writes these lines.
  - `rule` (optional, whole number or text): The number of a rule, or a tag that stands for several. Without it, all rules.
  - `path` (optional, text): Only on this path. `*` stands for one part.
  - `field` (optional, text): Only in this place, such as `value.password`.
- `mask` (optional, list of text): More names of values that the log never shows.
- `log` (optional, text): The file that gets a line for each request with a finding, or `console`.

## Import

```bash
terraform import limentin_filter.example <name>
```
