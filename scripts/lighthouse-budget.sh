#!/usr/bin/env bash
# Lighthouse performance budget for a page served on localhost.
#
#   ./scripts/lighthouse-budget.sh [url] [minimum-score]
#
# The script builds nothing and starts nothing. Point it at a running server:
# make serve, or the packaged binary. It exits non-zero when the performance
# category drops below the threshold, so CI catches a regression the same way a
# test does.
set -euo pipefail

URL="${1:-http://localhost:3000/}"
THRESHOLD="${2:-0.98}"
OUT="${OUT:-lighthouse.json}"

if [ -z "${CHROME_PATH:-}" ]; then
  if ! command -v nix >/dev/null 2>&1; then
    echo "CHROME_PATH is unset and nix is unavailable; set CHROME_PATH to a chromium binary" >&2
    exit 2
  fi
  CHROME_PATH="$(nix build --no-link --print-out-paths nixpkgs#chromium)/bin/chromium"
fi
export CHROME_PATH

OUT_ABS="$(cd "$(dirname "$OUT")" && pwd)/$(basename "$OUT")"

npx --yes lighthouse "$URL" \
  --only-categories=performance \
  --output=json \
  --output-path="$OUT_ABS" \
  --chrome-flags="--headless=new --no-sandbox --disable-gpu" \
  --quiet

node -e '
const report = require(process.argv[1]);
const threshold = Number(process.argv[2]);
const score = report.categories.performance.score;
const m = report.audits.metrics.details.items[0];
const round = (n) => Math.round(n);
console.log(`performance ${score} (min ${threshold})  fcp ${round(m.firstContentfulPaint)}ms  lcp ${round(m.largestContentfulPaint)}ms  tbt ${round(m.totalBlockingTime)}ms  cls ${m.cumulativeLayoutShift.toFixed(3)}  si ${round(m.speedIndex)}ms`);
if (score < threshold) {
  console.error("below the performance budget");
  process.exit(1);
}
' "$OUT_ABS" "$THRESHOLD"
