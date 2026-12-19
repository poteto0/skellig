#!/usr/bin/env bash
# Builds an example app, serves it with `wrangler dev` (workerd, the runtime of
# Workers) and checks what each kind of request answers.
set -euo pipefail

app=${1:?usage: e2e.sh <app dir>}
port=${E2E_PORT:-8787}
base="http://127.0.0.1:$port"
log=$(mktemp)

cd "$app"
go tool skellig build
wrangler dev --port "$port" --ip 127.0.0.1 >"$log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null; wait "$pid" 2>/dev/null || true; rm -f "$log"' EXIT

for _ in $(seq 1 120); do
  curl -fs -o /dev/null "$base/_skellig/loader.js" && break
  kill -0 "$pid" 2>/dev/null || { cat "$log"; exit 1; }
  sleep 1
done

fail=0
expect() { # <path> <status> [text the body contains]
  local body status
  body=$(mktemp)
  status=$(curl -s -o "$body" -w '%{http_code}' "$base$1")
  if [ "$status" != "$2" ] || { [ -n "${3:-}" ] && ! grep -qF -- "$3" "$body"; }; then
    echo "FAIL $1: got $status, want $2 ${3:+containing '$3'}"
    head -c 500 "$body"; echo
    fail=1
  else
    echo "ok   $1 $status"
  fi
  rm -f "$body"
}

expect / 200 '<skellig-island name="Counter" src="/_skellig/islands/Counter.js"'
expect /posts/hello 200 '<h1>hello</h1>'
expect /posts/nope 404
expect /api/hello 200 'hello from Go'
expect /style.css 200 'font-family'
expect /_skellig/loader.js 200 'customElements.define'
expect /_skellig/islands/Counter.js 200 'mount'

if [ "$fail" != 0 ]; then
  cat "$log"
  exit 1
fi
