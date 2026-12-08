#!/usr/bin/env bash
set -euo pipefail

case "${1:-}" in
  wait-storage)
    for ((attempt = 0; attempt < 60; attempt++)); do
      if docker compose -p adytus exec -T postgres pg_isready -h 127.0.0.1 -U adytus -d adytus >/dev/null 2>&1 &&
        curl --silent --max-time 2 --output /dev/null http://127.0.0.1:9000/; then
        exit 0
      fi
      sleep 1
    done
    printf '%s\n' 'Postgres or S3 did not become ready. Check the corresponding Tilt resource logs.' >&2
    exit 1
    ;;
  api)
    compose_browser_token=${BROWSER_WORKER_TOKEN:-}
    if [[ -f .env ]]; then
      set -a
      # shellcheck disable=SC1091
      source ./.env
      set +a
    fi

    # Keep generated development keys across restarts so stored credentials
    # and offline vault data remain readable.
    if [[ -z "${SERVER_KEY:-}" ]]; then
      key_file=.tilt.local/server-key
      if [[ ! -s "$key_file" ]]; then
        (umask 077; head -c 32 /dev/urandom | base64 > "$key_file")
      fi
      SERVER_KEY=$(< "$key_file")
      export SERVER_KEY
    fi

    if [[ "${ADYTUS_TILT_BROWSING:-0}" == 1 ]]; then
      export BROWSER_WORKER_URL=http://127.0.0.1:8765
      export BROWSER_WORKER_TOKEN="$compose_browser_token"
    fi

    export ADDR=127.0.0.1:8080
    export BACKOFFICE_DIR=../backoffice/dist
    exec ./.tilt.local/api
    ;;
  *)
    printf '%s\n' 'Usage: dev.sh wait-storage | api' >&2
    exit 2
    ;;
esac
