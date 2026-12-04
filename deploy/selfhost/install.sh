#!/usr/bin/env bash
set -euo pipefail

# Rerunnable Linux installer for self-hosted Adytus (single-origin web + API +
# Postgres + SeaweedFS + bundled or external Ollama, billing disabled by default).

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="${SCRIPT_DIR}/.env"
S3_FILE="${SCRIPT_DIR}/s3.json"

PORT="8080"
OLLAMA_URL=""
MODEL="gemma3:270m"
SKIP_PULL="false"

usage() {
  cat <<EOF
Usage: $(basename "$0") [options]

Options:
  --port <port>         Loopback port for Adytus (default: 8080)
  --ollama-url <url>    Use an existing Ollama OpenAI endpoint (e.g. http://host.docker.internal:11434/v1)
  --model <name>        Model to pull into bundled Ollama on first run (default: gemma3:270m)
  --skip-pull           Skip pulling an Ollama model
  -h, --help            Show this help
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --port) PORT="$2"; shift 2 ;;
    --ollama-url) OLLAMA_URL="$2"; shift 2 ;;
    --model) MODEL="$2"; shift 2 ;;
    --skip-pull) SKIP_PULL="true"; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown option: $1" >&2; usage; exit 1 ;;
  esac
done

command -v docker >/dev/null 2>&1 || { echo "Error: docker is required." >&2; exit 1; }
docker compose version >/dev/null 2>&1 || { echo "Error: docker compose plugin is required." >&2; exit 1; }

rand_hex() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex "$1"
  else
    head -c "$1" /dev/urandom | od -An -tx1 | tr -d ' \n'
  fi
}

rand_b64_32() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -base64 32 | tr -d '\n'
  else
    head -c 32 /dev/urandom | base64 | tr -d '\n'
  fi
}

if [[ ! -f "${ENV_FILE}" ]]; then
  echo "Generating fresh secrets in ${ENV_FILE}..."
  SERVER_KEY="$(rand_b64_32)"
  PG_PASS="$(rand_hex 24)"
  S3_SECRET="$(rand_hex 24)"
  EFFECTIVE_OLLAMA="${OLLAMA_URL:-http://ollama:11434/v1}"

  umask 077
  cat > "${ENV_FILE}" <<EOF
ADYTUS_PORT=${PORT}
SERVER_KEY=${SERVER_KEY}
POSTGRES_PASSWORD=${PG_PASS}
S3_SECRET_KEY=${S3_SECRET}
BILLING_MODE=disabled
COOKIE_SECURE=false
LLM_PROVIDER=ollama
OLLAMA_BASE_URL=${EFFECTIVE_OLLAMA}
MODELS_FILE=/app/models.ollama.json
EOF
  chmod 600 "${ENV_FILE}"

  cat > "${S3_FILE}" <<EOF
{
  "identities": [
    {
      "name": "adytus",
      "credentials": [
        {
          "accessKey": "adytus",
          "secretKey": "${S3_SECRET}"
        }
      ],
      "actions": ["Admin", "Read", "List", "Tagging", "Write"]
    }
  ]
}
EOF
  chmod 600 "${S3_FILE}"
else
  echo "Reusing existing secrets in ${ENV_FILE}."
  # shellcheck disable=SC1090
  source "${ENV_FILE}"
  PORT="${ADYTUS_PORT:-$PORT}"
  if [[ -n "${OLLAMA_URL}" ]]; then
    echo "Note: --ollama-url passed, but ${ENV_FILE} already exists; edit OLLAMA_BASE_URL there to change it."
  fi
fi

# shellcheck disable=SC1090
source "${ENV_FILE}"
COMPOSE_ARGS=(-f "${SCRIPT_DIR}/compose.yaml" --env-file "${ENV_FILE}")

USE_BUNDLED_OLLAMA="false"
if [[ "${OLLAMA_BASE_URL:-http://ollama:11434/v1}" == "http://ollama:11434/v1" ]]; then
  USE_BUNDLED_OLLAMA="true"
  COMPOSE_ARGS+=(--profile bundled-ollama)
fi

echo "Building and starting Adytus..."
docker compose "${COMPOSE_ARGS[@]}" up -d --build

if [[ "${USE_BUNDLED_OLLAMA}" == "true" && "${SKIP_PULL}" != "true" ]]; then
  echo "Ensuring Ollama model '${MODEL}' is available..."
  docker compose "${COMPOSE_ARGS[@]}" exec -T ollama ollama pull "${MODEL}"
fi

echo "Waiting for Adytus health check on http://127.0.0.1:${ADYTUS_PORT}/healthz..."
for i in $(seq 1 30); do
  if curl -fsS "http://127.0.0.1:${ADYTUS_PORT}/healthz" >/dev/null 2>&1; then
    echo ""
    echo "Adytus is ready at: http://127.0.0.1:${ADYTUS_PORT}"
    echo ""
    echo "Important:"
    echo "  - Secrets live in: ${ENV_FILE} (back up SERVER_KEY and POSTGRES_PASSWORD safely)."
    echo "  - Billing is disabled (BILLING_MODE=disabled). Switch to NEAR AI anytime in Backoffice."
    echo "  - Promote your first admin:"
    echo "      docker compose -f ${SCRIPT_DIR}/compose.yaml --env-file ${ENV_FILE} exec postgres psql -U adytus -c \"UPDATE users SET is_admin = true WHERE email = 'you@example.com'\""
    exit 0
  fi
  sleep 2
done

echo "Warning: Adytus did not answer /healthz within 60s. Check logs with:" >&2
echo "  docker compose -f ${SCRIPT_DIR}/compose.yaml --env-file ${ENV_FILE} logs -f adytus" >&2
exit 1
