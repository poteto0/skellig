examples := "_examples/counter _examples/markdown"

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

# the root module and the examples, each a module of its own
[group("ci")]
lint:
  @golangci-lint run -c .golangci.yaml ./...
  @for e in {{examples}}; do (cd $e && golangci-lint run -c ../../.golangci.yaml ./...) || exit 1; done

[group("ci")]
fmt path="./...":
  @go fmt {{path}}
  @for e in {{examples}}; do (cd $e && go fmt ./...); done

[group("ci")]
fmt-check:
  @out=$(gofmt -l .); [ -z "$out" ] || { echo "$out"; echo "gofmt: run 'just fmt'" >&2; exit 1; }

[group("ci")]
vuln path="./...":
  @govulncheck {{path}}
  @for e in {{examples}}; do (cd $e && govulncheck ./...) || exit 1; done

# build each example and check it answers on workerd
[group("ci")]
e2e:
  @for e in {{examples}}; do ./scripts/e2e.sh $e || exit 1; done

[group("develop")]
dev example="counter":
  @cd _examples/{{example}} && go tool skellig dev

[group("develop")]
build example="counter":
  @cd _examples/{{example}} && go tool skellig build

[group("develop")]
wrangler-dev example="counter":
  @cd _examples/{{example}} && wrangler dev
