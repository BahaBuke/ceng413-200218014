#!/usr/bin/env bash
# Local quality pipeline: the same stages CI runs (.github/workflows/ci.yml).
# Every stage runs; the gate FAILS at the end if any stage failed.
# Usage: ./pipeline.sh            (all stages)
#        ./pipeline.sh lint test  (only some stages)
#
# Tools: Go 1.24+ for lint/test. sast and deps install gosec / govulncheck with
# "go install" on first use (needs internet). secrets and docker need only bash/grep.

set -u
cd "$(dirname "$0")" || exit 1

FAILED=()
RESULTS=()
GOBIN_DIR="$(go env GOPATH 2>/dev/null)/bin"
export PATH="$PATH:$GOBIN_DIR"

stage() { # stage NAME COMMAND...
  local name="$1"; shift
  echo
  echo "=== STAGE: $name ==="
  if "$@"; then
    RESULTS+=("PASS  $name")
  else
    RESULTS+=("FAIL  $name")
    FAILED+=("$name")
  fi
}

want() { # want NAME [STAGES...]: true if no stage list was given, or NAME is in it
  [ "$#" -eq 1 ] && return 0
  local n="$1"; shift
  for s in "$@"; do [ "$s" = "$n" ] && return 0; done
  return 1
}

need_tool() { # need_tool BINARY MODULE@VERSION
  command -v "$1" >/dev/null 2>&1 && return 0
  echo "installing $2"
  go install "$2"
}

stage_lint() {
  local unformatted
  unformatted="$(gofmt -l .)"
  if [ -n "$unformatted" ]; then
    echo "gofmt: these files need formatting:"; echo "$unformatted"; return 1
  fi
  go vet ./...
}

stage_test() {
  go test -count=1 -race -coverprofile=coverage.out ./... || return 1
  local total
  total="$(go tool cover -func=coverage.out | awk '/^total:/ {sub("%","",$3); print $3}')"
  echo "coverage: ${total}% (gate: 80%)"
  awk -v t="$total" 'BEGIN { exit (t >= 80) ? 0 : 1 }'
}

# Dev tools are not pinned on purpose (same choice as the Week 8 lab):
# scanners must know the newest rules and vulnerability data. See docs/DECISIONS.md.
stage_sast() {
  need_tool gosec github.com/securego/gosec/v2/cmd/gosec@latest || return 1
  gosec -quiet -exclude-dir=.vibehub ./...
}

stage_deps() {
  need_tool govulncheck golang.org/x/vuln/cmd/govulncheck@latest || return 1
  govulncheck ./...
}

stage_secrets() {
  # Look for typical key and token shapes in tracked files (or all files before the first commit).
  local files pattern
  if git rev-parse --is-inside-work-tree >/dev/null 2>&1 && [ -n "$(git ls-files)" ]; then
    files="$(git ls-files)"
  else
    files="$(find . -type f -not -path './.git/*')"
  fi
  pattern='(AKIA[0-9A-Z]{16}|-----BEGIN [A-Z ]*PRIVATE KEY-----|vhaat_[A-Za-z0-9]{8,}|gh[pousr]_[A-Za-z0-9]{30,}|sk-[A-Za-z0-9]{20,}|xox[baprs]-[A-Za-z0-9-]{10,})'
  local found
  found="$(printf '%s\n' "$files" | grep -v -E '^(\./)?(\.vibehub/|pipeline\.sh$|web/static/fonts/)' |
    while IFS= read -r f; do [ -f "$f" ] && grep -I -n -E "$pattern" "$f" /dev/null; done)"
  if [ -n "$found" ]; then
    echo "possible secrets (file:line only, values hidden):"
    printf '%s\n' "$found" | cut -d: -f1,2
    return 1
  fi
  for f in .env .local.env; do
    if git ls-files --error-unmatch "$f" >/dev/null 2>&1; then echo "$f is tracked by git"; return 1; fi
  done
  echo "no secrets found"
}

stage_docker() {
  # Pinned base images (no :latest, no missing tag), a non-root USER, a HEALTHCHECK,
  # and nothing copied from the reference samples.
  local ok=0
  if grep -Eiq '^FROM +[^ ]+:latest|^FROM +[^: ]+( |$)' Dockerfile; then
    echo "Dockerfile: base image is not pinned to a version tag"; ok=1
  fi
  local user
  user="$(awk '/^USER /{u=$2} END{print u}' Dockerfile)"
  if [ -z "$user" ] || [ "$user" = "root" ] || [ "${user%%:*}" = "0" ]; then
    echo "Dockerfile: the final USER must be a non-root user (found: '${user:-none}')"; ok=1
  fi
  if ! grep -Eq '^HEALTHCHECK ' Dockerfile; then
    echo "Dockerfile: no HEALTHCHECK"; ok=1
  fi
  if grep -Eq '^COPY .*\.vibehub/samples' Dockerfile; then
    echo "Dockerfile: copies from .vibehub/samples (reference only)"; ok=1
  fi
  [ "$ok" -eq 0 ] && echo "Dockerfile rules ok"
  return $ok
}

ALL=(lint test sast secrets deps docker)
for s in "${ALL[@]}"; do
  if want "$s" "$@"; then stage "$s" "stage_$s"; fi
done

echo
echo "=== SUMMARY ==="
printf '%s\n' "${RESULTS[@]}"
if [ "${#FAILED[@]}" -gt 0 ]; then
  echo
  echo "QUALITY GATE: FAILED (${#FAILED[@]} stage(s): ${FAILED[*]})"
  exit 1
fi
echo
echo "QUALITY GATE: PASSED"
