#!/bin/sh
# Renders the fake Cobee screens used by the acceptance tests. Real screenshots hold private data and stay out of git.
set -e

CHROME="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
EXAMPLES_DIR="$(cd "$(dirname "$0")/../tests/utils/examples/cobee" && pwd)"

for page in "$EXAMPLES_DIR"/*.html; do
  "$CHROME" --headless --hide-scrollbars --force-device-scale-factor=1 --window-size=1206,1000 \
    --screenshot="${page%.html}.png" "file://$page" 2>/dev/null
  echo "rendered ${page%.html}.png"
done
