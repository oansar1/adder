#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

command -v go >/dev/null 2>&1 || { echo "Go is required but was not found in PATH." >&2; exit 1; }
command -v make >/dev/null 2>&1 || { echo "Make is required but was not found in PATH." >&2; exit 1; }

if [[ ! -f .env && -f .env.example ]]; then
  cp .env.example .env
  echo "Created .env from .env.example. Review its values before continuing."
fi

# The app has no external dependencies yet. When one is added (database, cache, ...),
# define it in compose.yaml and this block will start it and wait for readiness.
if [[ -f compose.yaml ]]; then
  command -v docker >/dev/null 2>&1 || { echo "Docker is required for compose.yaml but was not found in PATH." >&2; exit 1; }
  docker compose up -d --wait
fi

go mod download
echo "Local environment is ready."
