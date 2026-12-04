#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

"$ROOT_DIR/scripts/setup-local.sh"

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

APP_PACKAGE="${APP_PACKAGE:-./cmd/server}"
echo "Starting application from ${APP_PACKAGE}..."
exec go run "$APP_PACKAGE" "$@"
