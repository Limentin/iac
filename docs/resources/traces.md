---
page_title: "limentin_traces"
description: "Traces for OpenTelemetry."
---

# limentin_traces

Traces for OpenTelemetry.

## Options

- `pool` (required, text): The pool with the collector.
- `path` (optional, text): The path that the collector listens on. Without it: `/v1/traces`.
- `percent` (optional, number): The share of the requests that get a trace, unless the client brings its own. Without it: `100.0`.
- `service` (optional, text): The name of the gateway in the traces. Without it: `limentin`.

## Import

```bash
terraform import limentin_traces.example traces
```
