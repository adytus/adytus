# Self-Hosted Adytus (Linux + Docker Compose + Ollama)

Runs the full Adytus stack on a single loopback origin (`http://127.0.0.1:8080`) with:
- **Adytus API + Static Web UI + Backoffice + Deno/Pyodide Sandbox** in one container
- **Postgres 17** and **SeaweedFS S3** on an internal Docker network
- **Bundled Ollama** (or an explicit external Ollama URL)
- **`BILLING_MODE=disabled`** by default (no credit gating or payment watchers)

## Quick Install

```bash
chmod +x deploy/selfhost/install.sh
./deploy/selfhost/install.sh
```

Use an existing host Ollama instead of the bundled container:

```bash
./deploy/selfhost/install.sh --ollama-url http://host.docker.internal:11434/v1 --skip-pull
```

## Upgrading

Re-running `./deploy/selfhost/install.sh` reuses `deploy/selfhost/.env` and `deploy/selfhost/s3.json` without regenerating `SERVER_KEY`, rebuilds the image, and runs any new Goose database migrations automatically on startup.

## Backup & Restore

Back up **three** things together:
1. `deploy/selfhost/.env` (contains `SERVER_KEY`, `POSTGRES_PASSWORD`, and `S3_SECRET_KEY`).
2. Postgres database:
   ```bash
   docker compose -f deploy/selfhost/compose.yaml --env-file deploy/selfhost/.env \
     exec -T postgres pg_dump -U adytus -Fc adytus > adytus.dump
   ```
3. SeaweedFS volume `s3data` (encrypted file blobs).

To restore Postgres on a fresh host (after restoring `.env` and `s3data`):
```bash
docker compose -f deploy/selfhost/compose.yaml --env-file deploy/selfhost/.env \
  exec -T postgres pg_restore -U adytus -d adytus --clean --if-exists < adytus.dump
```
