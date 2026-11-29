#!/usr/bin/env bash
set -euo pipefail

APP_DIR="${1:-}"
if [ -z "$APP_DIR" ] || [ ! -d "$APP_DIR" ]; then
    echo "usage: $0 /path/to/raindrop-app" >&2
    exit 2
fi

cp -R "$(dirname "$0")/overrides/." "$APP_DIR/"
echo "Applied Boond connection overrides to $APP_DIR"
echo "Build with BOOND_SELFHOST=true and BOOND_CSP_HOSTS=<your public host>."
