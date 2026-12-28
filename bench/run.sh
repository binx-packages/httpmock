#!/bin/sh
# Compares the speed with Go and Rust: bench/run.sh
#
# They take turns, three times each, and the best counts.
set -eu
cd "$(dirname "$0")"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

binx build speed.bx -o "$work/binx" > /dev/null
binx build --unchecked speed.bx -o "$work/tuned" > /dev/null
(cd go && go build -o "$work/go" .)
(cd rust && cargo build --release --quiet)
rust="${CARGO_TARGET_DIR:-rust/target}/release/bench"

for round in 1 2 3; do
  "$work/binx" | sed 's/^/binx	/' >> "$work/all"
  "$work/tuned" | sed 's/^/tuned	/' >> "$work/all"
  "$work/go" >> "$work/all"
  "$rust" >> "$work/all"
done

uptime
echo "| Microseconds | httpmock | httpmock (tuned) | Go, jarcoal | Go, gock | Go, httptest | Rust, wiremock | Rust, mockito |"
echo "|---|---|---|---|---|---|---|---|"
awk -F '\t' '
  !($2 in seen) { seen[$2] = 1; names[++n] = $2 }
  !(($1, $2) in best) || $3 < best[$1, $2] { best[$1, $2] = $3 }
  END {
    split("binx tuned jarcoal gock httptest wiremock mockito", who, " ")
    for (i = 1; i <= n; i++) {
      k = names[i]
      line = "| " k " |"
      for (j = 1; j <= 7; j++) line = line ((who[j], k) in best ? sprintf(" %.1f |", best[who[j], k] / 1000) : " |")
      print line
    }
  }' "$work/all"
