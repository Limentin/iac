---
page_title: "limentin_dns"
description: "Answers questions of DNS."
---

# limentin_dns

Answers questions of DNS.

## Options

- `name` (required, text): Its name, for logs and routes.
- `listen` (optional, text or list of text): Where it listens, over UDP and TCP. Over TLS, if that address has it. None for one that only answers over HTTPS.
- `enabled` (optional, true or false): With `false`, it answers nothing. Without it: `true`.
- `zones` (optional, list of text): Names of the `dns_zones` that it answers for. Without it, all.
- `pool` (optional, text): The servers that it asks for everything else.
- `clients` (optional, list of text): Networks that may ask for everything else. Without it, those that aren't public.
- `policies` (optional, list of text): Names of `policies` whose rules come before its own.
- `rules` (optional, list of table): What happens to each question.
  - `when` (optional, text): The condition, such as `path starts_with '/api/' and method == 'POST'`.
  - `limit` (optional, text or list of text): Names of `limiters` that count this request.
  - `password` (optional, table): Asks for a name and a password.
    - `file` (required, text): A file as `htpasswd -B` writes it.
    - `realm` (optional, text): What the browser says that it is for. Without it: `this site`.
  - `cors` (optional, table): Says which other websites may read the answers in a browser.
    - `origins` (required, text or list of text): The websites, such as `https://app.example.com` or `https://*.example.org`.
    - `methods` (optional, list of text): The methods that they may use. Without it: `[
            "GET",
            "HEAD",
            "POST"
          ]`.
    - `headers` (optional, list of text): The headers that they may send.
    - `show_headers` (optional, list of text): The headers of answers that they may read.
    - `credentials` (optional, true or false): With the cookies of the visitor. Without it: `false`.
    - `seconds` (optional, whole number): How long a browser remembers it. Without it: `600`.
  - `csrf` (optional, table): Refuses forms and WebSockets of other websites.
    - `trusted` (optional, list of text): Websites that may, such as `https://shop.example.com`.
  - `token` (optional, text): The name of `tokens`. Lets nobody in without a valid one.
  - `sign_in` (optional, text or table): The name of a `sign_ins`. Sends people to their identity provider.
    - `in` (required, text): The name of a `sign_ins`.
    - `optional` (optional, true or false): Looks who it is, but lets everybody in. Without it: `false`.
  - `api_key` (optional, text): The name of `api_keys`. Lets nobody in without a valid key.
  - `signed_link` (optional, table): Only lets signed addresses in, as `limentin sign` makes them.
    - `secret_file` (required, text): The file with the secret, up to four lines with the newest first.
    - `for` (optional, text): Whom a link is for, such as `${client}`.
  - `credentials` (optional, text): The name of a `credentials`, which the server gets.
  - `security_headers` (optional, table): Adds the headers that every page should have. `{}` is enough.
    - `https_only_days` (optional, whole number): How long browsers only come over HTTPS. 0 leaves it out.
    - `frames` (optional, text): Who may show the page in a frame.
    - `referrer` (optional, text): What other websites learn about where a visitor comes from.
    - `content` (optional, text): Where a page may load things from (`Content-Security-Policy`).
    - `features` (optional, text): What a page may use, such as the camera (`Permissions-Policy`).
  - `bots` (optional, text): The name of a `bots`. Keeps programs out.
  - `filter` (optional, text or table): The name of a `filters` that looks for attacks, or `off`.
    - `name` (required, text): The name of a `filters`.
    - `mode` (optional, text): Another mode for these. One of `watch`, `block`.
  - `ask` (optional, table): Asks a service of yours whether the request may go on.
    - `pool` (required, text): The pool with the service.
    - `path` (required, text): The path to ask for.
    - `copy_headers` (optional, list of text): Headers of its answer that the server gets.
  - `count` (optional, text or list of text): Names of `counters` that count this.
  - `headers` (optional, table): Changes headers of the request.
    - `remove` (optional, list of text): Names to take away.
    - `set` (optional, names with text): Headers that then have only this value.
    - `add` (optional, names with text): Headers that are added to those that are there.
  - `rewrite` (optional, text): Another path for the server, such as `/product?id=${1}`.
  - `pool` (optional, text): Another pool.
  - `plugin` (optional, text or list of text): Names of `plugins` that see the request.
  - `cache` (optional, text or table): The name of a `caches` that keeps the answers.
    - `in` (optional, text): The name of a `caches`.
    - `seconds` (optional, whole number): How long, when the server doesn't say it.
    - `statuses` (optional, names with whole number): The same for other statuses, such as `{ 404 = 10, 500-599 = 1 }`.
    - `ignore_server` (optional, true or false): These times count more than what the server says. Without it: `false`.
    - `key` (optional, text or list of text): Keeps one answer for each of these, such as `${cookie.language}`.
    - `without_query` (optional, list of text): Parts of the query that change nothing, such as `utm_*`. The server never gets them.
    - `without_cookies` (optional, true or false): Takes the cookies away from the request. Without it: `false`.
    - `without_headers` (optional, list of text): Takes these headers away from the request.
    - `stale_on_error_seconds` (optional, whole number): Old answers for so long when the server fails.
    - `stale_while_refresh_seconds` (optional, whole number): Old answers for so long while a new one comes.
    - `parts_mb` (optional, whole number): Keeps long answers in parts of this size, and only those that somebody wanted.
    - `obey_clients` (optional, true or false): A client can ask for a new answer. Without it: `false`.
    - `tags_header` (optional, text): The header in which the server names tags, for purges.
    - `tell_clients` (optional, true or false): Says in the header `Cache-Status` where the answer came from. Without it: `false`.
  - `copy_to` (optional, text or table): The name of a pool that gets a copy. Nobody waits for its answer.
    - `pool` (required, text): The pool.
    - `percent` (optional, number): The share of the requests. Without it: `100.0`.
  - `fault` (optional, table): Breaks something on purpose, for tests.
    - `percent` (optional, number): The share of the requests. Without it: `100.0`.
    - `delay_ms` (optional, whole number): Waits so long. Without it: `0`.
    - `status` (optional, whole number): Answers with this status.
  - `answer_headers` (optional, table): Changes headers of the answer.
    - `remove` (optional, list of text): Names to take away.
    - `set` (optional, names with text): Headers that then have only this value.
    - `add` (optional, names with text): Headers that are added to those that are there.
  - `fix_redirects` (optional, true or false): Repairs the `Location` of a server that doesn't know its public address. Without it: `false`.
  - `cookies` (optional, table): Repairs the cookies of a server that doesn't know its public address.
    - `domain` (optional, text): The domain.
    - `path` (optional, text): The path.
    - `secure` (optional, true or false): Only over TLS. Without it: `false`.
    - `http_only` (optional, true or false): Scripts can't read them. Without it: `false`.
    - `same_site` (optional, text): Whether other websites can send them along. One of `Strict`, `Lax`, `None`.
  - `redirect` (optional, text or table): Sends the client to another address.
    - `to` (required, text): The address or the path.
    - `status` (optional, whole number): 301, 302, 303, 307 or 308. Without it: `302`.
  - `answer` (optional, table): Answers by itself.
    - `status` (optional, whole number): The status. Without it, it is 200, or the one that the answer has already.
    - `text` (optional, text): The text.
    - `file` (optional, text): Instead of `text`: a file.
    - `content_type` (optional, text): What it is. Without it: `text/plain; charset=utf-8`.
  - `fetch` (optional, table): Takes the answer from a pool, such as an error page.
    - `pool` (required, text): The pool.
    - `path` (required, text): The path to ask for.
    - `status` (optional, whole number): The status that the client gets.
  - `go_to` (optional, text): Goes on with another route: its name, or a path. After an answer, that route answers instead.
  - `refuse` (optional, true or false): Hangs up without an answer. Without it: `false`.
  - `timeouts` (optional, table): How long servers may take.
    - `answer_ms` (optional, whole number): All tries together, until the answer begins.
    - `try_ms` (optional, whole number): One server, until its answer begins.
  - `last` (optional, true or false): Skips the rules after this one. Without it: `false`.
- `cache` (optional, table): How long answers are kept.
  - `memory_mb` (optional, whole number): How much memory it takes. Without it: `32`.
  - `least_seconds` (optional, whole number): At least so long, whatever the answer says. Without it: `0`.
  - `most_seconds` (optional, whole number): At most so long. Without it: `86400`.
  - `stale_seconds` (optional, whole number): Old answers for so long when no server answers. Without it: `86400`.
- `same_answers_per_second` (optional, whole number): The most equal answers to one network over UDP. More are told to come over TCP. Without it: `20`.
- `answer_timeout_ms` (optional, whole number): How long a server may take before the next one is asked. Without it: `1000`.
- `idle_seconds` (optional, whole number): How long a connection may be silent. Without it: `10`.
- `connections` (optional, whole number): The most connections at the same time.

## Import

```bash
terraform import limentin_dns.example <name>
```
