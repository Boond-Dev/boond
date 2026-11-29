#!/bin/sh
set -eu

cat > /usr/share/nginx/html/config.js <<EOF
window.BOOND_CONFIG = {
  apiUrl: "${BOOND_API_URL:-}",
  appUrl: "${BOOND_APP_URL:-}",
  publicPageBase: "${BOOND_PUBLIC_PAGE_BASE:-}",
  appHost: "${BOOND_APP_HOST:-}"
};
EOF
