---
page_title: "limentin_mqtt"
description: "Connected devices that speak MQTT, and their brokers."
---

# limentin_mqtt

Connected devices that speak MQTT, and their brokers.

## Options

- `name` (required, text): Its name, for logs and routes.
- `listen` (optional, text or list of text): Where devices come in. None for one that is only behind a route.
- `enabled` (optional, true or false): With `false`, it takes no devices. Without it: `true`.
- `pool` (optional, text): The brokers.
- `same_broker_by` (optional, text): What leads a device to its broker. One of `client`, `user`. Without it: `client`.
- `passwords` (optional, text): A file as `htpasswd -B` writes it.
- `tokens` (optional, text): The name of `tokens`, which devices send as their password.
- `client_is` (optional, text): The only name that a device may use, such as `${tls.client_name}`.
- `broker_login` (optional, table): What brokers hear instead of the name and the password of the device.
  - `user` (required, text): The name, such as `gateway-${mqtt.client}`.
  - `password_file` (optional, text): A file with the password.
- `groups` (optional, list of table): What devices may do. The first that fits counts, and one that fits none is refused.
  - `name` (required, text): Its name, for logs.
  - `when` (optional, text): Which devices, such as `mqtt.client starts_with 'sensor-'`.
  - `publish` (optional, list of text): Topics that they may write to. Without it, all.
  - `subscribe` (optional, list of text): Topics that they may listen to. Without it, all.
  - `messages_per_second` (optional, whole number): The most messages in a second. The gateway then reads slower.
  - `largest_message_bytes` (optional, whole number): The longest message.
  - `refused_messages` (optional, text): What happens after a message on another topic. One of `drop`, `disconnect`. Without it: `drop`.
- `policies` (optional, list of text): Names of `policies` whose rules come before its own.
- `rules` (optional, list of table): They run once, when a device has said who it is.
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
- `connections` (optional, whole number): The most devices at the same time.
- `connections_per_second` (optional, whole number): The most new devices in a second.
- `silence_seconds` (optional, whole number): For devices that don't promise to say something in time. Without it: `3600`.
- `drain_seconds` (optional, whole number): Devices leave a broker one after the other in this time. Without it: `60`.
- `largest_message_bytes` (optional, whole number): The longest message. Without it: `262144`.

## Import

```bash
terraform import limentin_mqtt.example <name>
```
