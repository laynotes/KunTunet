#!/usr/bin/env sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
CONFIG_PATH="${KUNTUNET_CLIENT_CONFIG:-}"
LOG_LEVEL="${KUNTUNET_LOG_LEVEL:-info}"

if [ "$CONFIG_PATH" != "" ]; then
  set -- "$SCRIPT_DIR/../bin/kuntunet-client" -config "$CONFIG_PATH" -log-level "$LOG_LEVEL"
  if [ "${KUNTUNET_METRICS_ADDR:-}" != "" ]; then
    set -- "$@" -metrics "$KUNTUNET_METRICS_ADDR"
  fi
  exec "$@"
fi

if [ "${KUNTUNET_SERVER_ADDR:-}" = "" ]; then
  echo "KUNTUNET_SERVER_ADDR is required when KUNTUNET_CLIENT_CONFIG is not set" >&2
  exit 1
fi
if [ "${KUNTUNET_TOKEN:-}" = "" ]; then
  echo "KUNTUNET_TOKEN is required when KUNTUNET_CLIENT_CONFIG is not set" >&2
  exit 1
fi
if [ "${KUNTUNET_TUNNEL_NAME:-}" = "" ]; then
  echo "KUNTUNET_TUNNEL_NAME is required when KUNTUNET_CLIENT_CONFIG is not set" >&2
  exit 1
fi
if [ "${KUNTUNET_REMOTE_ADDR:-}" = "" ]; then
  echo "KUNTUNET_REMOTE_ADDR is required when KUNTUNET_CLIENT_CONFIG is not set" >&2
  exit 1
fi
if [ "${KUNTUNET_LOCAL_ADDR:-}" = "" ]; then
  echo "KUNTUNET_LOCAL_ADDR is required when KUNTUNET_CLIENT_CONFIG is not set" >&2
  exit 1
fi

CLIENT_ID="${KUNTUNET_CLIENT_ID:-$(hostname)}"

set -- "$SCRIPT_DIR/../bin/kuntunet-client" \
  -server "$KUNTUNET_SERVER_ADDR" \
  -token "$KUNTUNET_TOKEN" \
  -client-id "$CLIENT_ID" \
  -name "$KUNTUNET_TUNNEL_NAME" \
  -remote "$KUNTUNET_REMOTE_ADDR" \
  -local "$KUNTUNET_LOCAL_ADDR" \
  -reconnect-min "${KUNTUNET_RECONNECT_MIN:-1s}" \
  -reconnect-max "${KUNTUNET_RECONNECT_MAX:-30s}" \
  -heartbeat "${KUNTUNET_HEARTBEAT:-30s}" \
  -log-level "$LOG_LEVEL"

if [ "${KUNTUNET_TLS:-false}" = "true" ]; then
  set -- "$@" -tls
fi
if [ "${KUNTUNET_TLS_CA:-}" != "" ]; then
  set -- "$@" -tls-ca "$KUNTUNET_TLS_CA"
fi
if [ "${KUNTUNET_TLS_SERVER_NAME:-}" != "" ]; then
  set -- "$@" -tls-server-name "$KUNTUNET_TLS_SERVER_NAME"
fi
if [ "${KUNTUNET_TLS_INSECURE_SKIP_VERIFY:-false}" = "true" ]; then
  set -- "$@" -tls-insecure-skip-verify
fi
if [ "${KUNTUNET_METRICS_ADDR:-}" != "" ]; then
  set -- "$@" -metrics "$KUNTUNET_METRICS_ADDR"
fi

exec "$@"
