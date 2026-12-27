# Terraform provider: Claude instructions

The Terraform provider of Limentin: one Go module, one program, over the config API of the gateway.

## Commands

```bash
go test ./internal/schema                  # while you work: the narrowest test
go run ./internal/docs                     # writes docs/ anew
./check.sh                                 # once, before you push: CI runs the same
```

`check.sh` needs `terraform` and the program of the engine: `../engine/target/*/limentin`, or its path in `LIMENTIN`. Its tests run both for real.

## How it works

`internal/schema/schema.json` is what `limentin schema` prints. From it, `provider.Parts` makes one resource for each kind of setting, so nobody writes a resource by hand. `attributes.go` gives each option its type. An option that can be written in several ways has a type that only shows in its value (`DynamicAttribute`), and `schema.Check` looks for mistakes in it. `part.go` creates, reads, changes and removes entries, and `gateway.Client` is the only place that talks to the gateway.

## Rules

- **A new option of the gateway needs no code here:** copy the schema (`limentin schema > internal/schema/schema.json`) and run `go run ./internal/docs`. `check.sh` compares both.
- **Never check here what the gateway checks,** except names and types, so that they show in the plan.
- **What Terraform didn't make stays as it is.** Creating something that exists is an error that says how to import it.
- **What comes back from the gateway is compared by meaning,** not by its type or the way it is written. Otherwise plans show changes that nobody made.
- **The key** goes over https, a Unix socket or this computer only, and never to where an answer redirects.
- Every example in `examples/` runs in a test and stands in `docs/`.
- `gofmt`, `go vet` and `staticcheck` have nothing to say. No panics: the config may be newer than this provider.
