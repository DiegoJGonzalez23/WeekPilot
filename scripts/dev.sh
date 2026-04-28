#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
API_DIR="$ROOT_DIR/apps/api"
WEB_DIR="$ROOT_DIR/apps/web"

API_PID=""
WEB_PID=""

require_command() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Missing required command: $1" >&2
    exit 1
  fi
}

cleanup() {
  local exit_code=$?

  if [[ -n "${WEB_PID}" ]] && kill -0 "${WEB_PID}" >/dev/null 2>&1; then
    kill "${WEB_PID}" >/dev/null 2>&1 || true
    wait "${WEB_PID}" >/dev/null 2>&1 || true
  fi

  if [[ -n "${API_PID}" ]] && kill -0 "${API_PID}" >/dev/null 2>&1; then
    kill "${API_PID}" >/dev/null 2>&1 || true
    wait "${API_PID}" >/dev/null 2>&1 || true
  fi

  exit "${exit_code}"
}

trap cleanup EXIT INT TERM

require_command docker
require_command go
require_command npm

echo "Starting Postgres..."
cd "$ROOT_DIR"
docker compose up -d

if [[ ! -d "$WEB_DIR/node_modules" ]]; then
  echo "Installing web dependencies..."
  cd "$WEB_DIR"
  npm install
fi

echo "Applying migrations..."
cd "$API_DIR"
GOCACHE="${GOCACHE:-/tmp/weekpilot-go-build-cache}" \
GOPATH="${GOPATH:-/tmp/weekpilot-go}" \
go run ./cmd/migrate up

echo "Starting API on http://localhost:8080 ..."
(
  cd "$API_DIR"
  GOCACHE="${GOCACHE:-/tmp/weekpilot-go-build-cache}" \
  GOPATH="${GOPATH:-/tmp/weekpilot-go}" \
  go run ./cmd/server
) &
API_PID=$!

echo "Starting web on http://localhost:3000 ..."
(
  cd "$WEB_DIR"
  npm run dev
) &
WEB_PID=$!

echo "WeekPilot dev stack is starting."
echo "Web: http://localhost:3000"
echo "API: http://localhost:8080/api/health"
echo "Press Ctrl+C to stop the API and web processes."

while kill -0 "$API_PID" >/dev/null 2>&1 && kill -0 "$WEB_PID" >/dev/null 2>&1; do
  sleep 1
done

if ! kill -0 "$API_PID" >/dev/null 2>&1; then
  wait "$API_PID"
fi

if ! kill -0 "$WEB_PID" >/dev/null 2>&1; then
  wait "$WEB_PID"
fi

