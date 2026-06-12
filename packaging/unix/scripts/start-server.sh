#!/usr/bin/env sh
set -eu

CONTROL_ADDR="${KUNTUNET_CONTROL_ADDR:-0.0.0.0:7000}"
LOG_LEVEL="${KUNTUNET_LOG_LEVEL:-info}"

if [ "${KUNTUNET_TOKEN:-}" = "" ] && [ "${KUNTUNET_TOKEN_FILE:-}" = "" ]; then
  echo "KUNTUNET_TOKEN is required" >&2
  exit 1
fi

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
set -- "$SCRIPT_DIR/../bin/kuntunet-server" -control "$CONTROL_ADDR" -log-level "$LOG_LEVEL"

if [ "${KUNTUNET_TOKEN_FILE:-}" != "" ]; then
  set -- "$@" -token-file "$KUNTUNET_TOKEN_FILE"
else
  set -- "$@" -token "$KUNTUNET_TOKEN"
fi
if [ "${KUNTUNET_TLS_CERT:-}" != "" ] || [ "${KUNTUNET_TLS_KEY:-}" != "" ]; then
  set -- "$@" -tls-cert "$KUNTUNET_TLS_CERT" -tls-key "$KUNTUNET_TLS_KEY"
fi
if [ "${KUNTUNET_METRICS_ADDR:-}" != "" ]; then
  set -- "$@" -metrics "$KUNTUNET_METRICS_ADDR"
fi

exec "$@"
