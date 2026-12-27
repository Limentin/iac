---
page_title: "limentin_virtual_server"
description: "Sites and APIs: the addresses where clients come in with HTTP, and where each path goes."
---

# limentin_virtual_server

Sites and APIs: the addresses where clients come in with HTTP, and where each path goes.

## Example

```terraform
resource "limentin_pool" "app" {
  name    = "app"
  servers = ["127.0.0.1:3000"]
}

resource "limentin_virtual_server" "shop" {
  name   = "shop"
  listen = "127.0.0.1:18473"
  hosts  = ["shop.example.com"]
  rules = [
    { when = "client in ['192.0.2.0/24']", answer = { status = 403 } },
  ]
  routes = [
    { path = "/", pool = limentin_pool.app.name },
    { path = "/old", rules = [{ redirect = "/new" }] },
  ]
}
```

## Options

- `name` (required, text): Its name, for logs, metrics and the API.
- `listen` (required, text or list of text): Where it listens, such as `0.0.0.0:443`.
- `enabled` (optional, true or false): With `false`, it takes no requests. Without it: `true`.
- `hosts` (optional, list of text): The names it answers for, such as `example.com` or `*.example.com`. Without any, it takes all names that nobody else has.
- `default_on` (optional, text or list of text): Addresses where it also takes the names that nobody has.
- `routes` (required, list of table): Where each path goes.
  - `path` (optional, text): The path and everything below it. `/blog*` is everything that begins like this.
  - `exact` (optional, true or false): Only this path, and nothing below it. Without it: `false`.
  - `matches` (optional, text): Instead of `path`: a regular expression for the path.
  - `except` (optional, text): With `matches`: another expression that takes something out again.
  - `before_matches` (optional, true or false): No regular expression is tried when this is the longest path that fits. Without it: `false`.
  - `internal` (optional, true or false): Only rules and other routes lead here. Clients get a 404. Without it: `false`.
  - `name` (optional, text): A name that the rule `go_to` can use.
  - `pool` (optional, text): The servers that answer.
  - `files` (optional, text or table): Answers with files of a folder. What isn't there goes on to `pool`, if there is one.
    - `folder` (required, text): The folder.
    - `index` (optional, text or list of text): The file for the address of a folder.
    - `endings` (optional, list of text): Also tries the name with these endings, such as `.html`.
    - `fallback` (optional, text): A file of the folder for everything that isn't there, such as `/index.html`.
    - `otherwise` (optional, text): The path to go on with when nothing is there, such as `/index.php${with_query}`. It can lead to another route.
    - `packed` (optional, list of text): Sends `app.js.br` or `app.js.gz` instead of `app.js` to clients that can read it. `br`, `zstd` and `gzip`.
    - `listing` (optional, true or false): Shows what is in a folder without an index. Without it: `false`.
    - `hidden` (optional, true or false): Also sends files that begin with a dot, and scripts. Without it: `false`.
    - `charset` (optional, text): The charset of texts. Without it: `utf-8`.
    - `types` (optional, names with text): More types, by the ending of the name.
  - `policies` (optional, list of text): Names of `policies` whose rules come before its own.
  - `rules` (optional, list of table): What happens to requests of this route, after the rules of the virtual server.
    - `when` (optional, text): The condition, such as `path starts_with '/api/' and method == 'POST'`.
    - `limit` (optional, text or list of text): Names of `limiters` that count this request.
    - `password` (optional, table): Asks for a name and a password.
    - `cors` (optional, table): Says which other websites may read the answers in a browser.
    - `csrf` (optional, table): Refuses forms and WebSockets of other websites.
    - `token` (optional, text): The name of `tokens`. Lets nobody in without a valid one.
    - `sign_in` (optional, text or table): The name of a `sign_ins`. Sends people to their identity provider.
    - `api_key` (optional, text): The name of `api_keys`. Lets nobody in without a valid key.
    - `signed_link` (optional, table): Only lets signed addresses in, as `limentin sign` makes them.
    - `credentials` (optional, text): The name of a `credentials`, which the server gets.
    - `security_headers` (optional, table): Adds the headers that every page should have. `{}` is enough.
    - `bots` (optional, text): The name of a `bots`. Keeps programs out.
    - `filter` (optional, text or table): The name of a `filters` that looks for attacks, or `off`.
    - `ask` (optional, table): Asks a service of yours whether the request may go on.
    - `count` (optional, text or list of text): Names of `counters` that count this.
    - `headers` (optional, table): Changes headers of the request.
    - `rewrite` (optional, text): Another path for the server, such as `/product?id=${1}`.
    - `pool` (optional, text): Another pool.
    - `plugin` (optional, text or list of text): Names of `plugins` that see the request.
    - `cache` (optional, text or table): The name of a `caches` that keeps the answers.
    - `copy_to` (optional, text or table): The name of a pool that gets a copy. Nobody waits for its answer.
    - `fault` (optional, table): Breaks something on purpose, for tests.
    - `answer_headers` (optional, table): Changes headers of the answer.
    - `fix_redirects` (optional, true or false): Repairs the `Location` of a server that doesn't know its public address. Without it: `false`.
    - `cookies` (optional, table): Repairs the cookies of a server that doesn't know its public address.
    - `redirect` (optional, text or table): Sends the client to another address.
    - `answer` (optional, table): Answers by itself.
    - `fetch` (optional, table): Takes the answer from a pool, such as an error page.
    - `go_to` (optional, text): Goes on with another route: its name, or a path. After an answer, that route answers instead.
    - `refuse` (optional, true or false): Hangs up without an answer. Without it: `false`.
    - `timeouts` (optional, table): How long servers may take.
    - `last` (optional, true or false): Skips the rules after this one. Without it: `false`.
  - `strip_prefix` (optional, true or false): Takes `path` away before the request goes on. Without it: `false`.
  - `idle_seconds` (optional, whole number): How long nothing may move on it, such as in a chat. Without it, it is the one of `limits`.
  - `max_request_bytes` (optional, whole number): The longest body of a request. Without it, it is the one of `limits`.
  - `compression` (optional, true or false): With `false`, its answers aren't packed. Without it: `true`.
  - `buffer` (optional, table): Takes in whole bodies before they go on.
    - `request_bytes` (optional, whole number): Takes in a request up to this length before a server gets it. Without it: `0`.
    - `answer_bytes` (optional, whole number): Takes an answer from the server as fast as it can, up to this length, for slow clients. Without it: `0`.
    - `answer_disk_bytes` (optional, whole number): What is longer goes to a file, up to this length. Without it: `0`.
  - `webtransport` (optional, true or false or table): Lets sessions of WebTransport through.
    - `streams` (optional, whole number): The most open streams. Without it: `100`.
    - `datagrams_per_second` (optional, whole number): The most datagrams in a second. More are dropped.
    - `idle_seconds` (optional, whole number): The session is over when nothing moved for so long. Without it: `600`.
    - `lifetime_seconds` (optional, whole number): The longest a session can last.
  - `webrtc` (optional, text): The name of a `webrtc`. What the servers answer here announces calls.
  - `mqtt` (optional, text): The name of an `mqtt`, for devices that come over a WebSocket.
  - `ai` (optional, text): The name of an `ai`, which answers.
  - `mcp` (optional, text): The name of an `mcp`, which answers.
  - `dns` (optional, text): The name of a `dns`, which answers questions over HTTPS.
  - `admin` (optional, true or false): Answers with the config API. The rules have to find out who asks. Without it: `false`.
- `policies` (optional, list of text): Names of `policies` whose rules come before its own.
- `rules` (optional, list of table): What happens to each request and each answer.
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
- `compression` (optional, table): Packs answers, so that they are shorter on the way. `{}` is enough.
  - `codings` (optional, list of text): What the gateway offers, the best first. Without it: `[
            "zstd",
            "br",
            "gzip"
          ]`.
  - `levels` (optional, table): How hard it tries, for each coding.
    - `zstd` (optional, whole number): From 1 to 19. Without it: `3`.
    - `br` (optional, whole number): For Brotli, from 0 to 11. Without it: `5`.
    - `gzip` (optional, whole number): From 1 to 9. Without it: `5`.
  - `min_bytes` (optional, whole number): Shorter answers go as they are. Without it: `1024`.
  - `types` (optional, list of text): The content types that are worth it. Without it: `[
            "application/javascript",
            "application/json",
            "application/manifest+json",
            "application/wasm",
            "application/xml",
            "image/svg+xml",
            "text/css",
            "text/html",
            "text/javascript",
            "text/plain",
            "text/xml"
          ]`.
  - `private` (optional, true or false): Also packs answers over TLS that depend on who asks. An attacker who can put text of their own into such a page could guess secrets in it. Without it: `false`.
  - `unpack` (optional, true or false): Unpacks answers for clients that can't. Without it: `false`.
- `visitor_cookie` (optional, text): The name of a cookie that tells visitors apart. Rules know them as `visitor`.
- `concurrent_requests` (optional, whole number): The most requests at the same time. More get a 503.
- `requests_per_second` (optional, whole number): The most new requests in a second. More get a 429.
- `unavailable` (optional, table): What clients get when no server is available.
  - `status` (optional, whole number): The status. Without it: `503`.
  - `text` (optional, text): The text. Without it: `no server is available`.

## Import

```bash
terraform import limentin_virtual_server.example <name>
```
