#!/usr/bin/env bash
# Everything that CI runs. Needs Terraform, and the engine next to this folder or LIMENTIN.
set -euo pipefail
cd "$(dirname "$0")"

program=${LIMENTIN:-$(ls -t ../engine/target/*/limentin | head -1)}
terraform=${TF_ACC_TERRAFORM_PATH:-$(command -v terraform)}

echo "== format and lints"
unformatted=$(gofmt -l .)
[ -z "$unformatted" ] || { echo "run gofmt -w: $unformatted"; exit 1; }
go vet ./...
go tool staticcheck ./...
"$terraform" fmt -check -recursive examples

echo "== the schema is the one of the gateway"
"$program" schema | diff - internal/schema/schema.json

echo "== the documentation is up to date"
before=$(cat $(find docs -name '*.md' | sort) | cksum)
go run ./internal/docs
[ "$before" = "$(cat $(find docs -name '*.md' | sort) | cksum)" ] || {
  echo "docs/ was old and is new now: commit it"
  exit 1
}

echo "== tests, with a real gateway and a real Terraform"
LIMENTIN=$(realpath "$program") TF_ACC=1 TF_ACC_TERRAFORM_PATH=$terraform CHECKPOINT_DISABLE=1 \
  go test -count=1 ./...
