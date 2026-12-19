example := "_examples/counter"

default: help

[group("misc")]
help:
  @just --list

alias ut := unit-test
[group("ci")]
unit-test path="./...":
  @go test {{path}}

alias ut-cov := unit-test-coverage
[group("ci")]
unit-test-coverage path="./..." *args="":
  @go test {{path}} {{args}} -cover -coverprofile=coverage.out

# the root module and the example, which is a module of its own
[group("ci")]
lint:
  @golangci-lint run -c .golangci.yaml ./...
  @cd {{example}} && golangci-lint run -c ../../.golangci.yaml ./...

[group("ci")]
fmt path="./...":
  @go fmt {{path}}
  @cd {{example}} && go fmt ./...

[group("ci")]
fmt-check:
  @out=$(gofmt -l .); [ -z "$out" ] || { echo "$out"; echo "gofmt: run 'just fmt'" >&2; exit 1; }

[group("ci")]
vuln path="./...":
  @govulncheck {{path}}
  @cd {{example}} && govulncheck ./...

# build the example and check it answers on workerd
[group("ci")]
e2e:
  @./scripts/e2e.sh {{example}}

[group("develop")]
dev:
  @cd {{example}} && go tool skellig dev

[group("develop")]
build:
  @cd {{example}} && go tool skellig build

[group("develop")]
wrangler-dev:
  @cd {{example}} && wrangler dev
