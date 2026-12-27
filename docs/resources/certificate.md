---
page_title: "limentin_certificate"
description: "Certificates from files, or ones that the gateway gets by itself."
---

# limentin_certificate

Certificates from files, or ones that the gateway gets by itself.

## Options

- `name` (required, text): Its name, for `tls`.
- `certificate` (optional, text): The file with the certificate and those between it and its authority, in PEM.
- `key` (optional, text): The file with the private key, in PEM.
- `ocsp` (optional, text): A file with proof that it isn't revoked, in DER.
- `hosts` (optional, list of text): Instead of files: the names it is for. The gateway gets it with `acme` and renews it.
- `serve` (optional, list of text): The names of clients who get it, whatever it says itself. `*` is everybody.

## Import

```bash
terraform import limentin_certificate.example <name>
```
