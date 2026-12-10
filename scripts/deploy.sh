#!/usr/bin/env bash
set -euo pipefail

# Deploy Sidereal Dominion to a Linux server running systemd + Caddy.
#
# Usage:
#   ./scripts/deploy.sh user@your-droplet
#   DEPLOY_HOST=user@your-droplet ./scripts/deploy.sh
#
# Optional environment variables:
#   DEPLOY_DIR      Remote app directory (default: /opt/sidereal)
#   DEPLOY_USER     Remote system user owning the app (default: sidereal)
#   DEPLOY_SERVICE  systemd unit name (default: sidereal)
#   DEPLOY_ARCH     Target GOARCH: amd64 or arm64 (default: amd64)
#   HEALTH_URL      Health check URL after restart (default: https://sidereal.pbbgaming.com/up)
#   SKIP_BUILD      Set to 1 to skip npm/go build steps (default: 0)

DEPLOY_HOST="${1:-${DEPLOY_HOST:-}}"
if [[ -z "$DEPLOY_HOST" ]]; then
  echo "Usage: $0 <ssh-host> (or set DEPLOY_HOST)" >&2
  exit 1
fi

DEPLOY_DIR="${DEPLOY_DIR:-/opt/sidereal}"
DEPLOY_USER="${DEPLOY_USER:-sidereal}"
DEPLOY_SERVICE="${DEPLOY_SERVICE:-sidereal}"
DEPLOY_ARCH="${DEPLOY_ARCH:-amd64}"
HEALTH_URL="${HEALTH_URL:-https://sidereal.pbbgaming.com/up}"
SKIP_BUILD="${SKIP_BUILD:-0}"

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

TMP_DIR="$(mktemp -d)"
REMOTE_STAGE="/tmp/sidereal-deploy-$$"

cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

if [[ "$SKIP_BUILD" != "1" ]]; then
  echo "==> Building frontend assets (npm run build)"
  npm run build

  echo "==> Building Linux ($DEPLOY_ARCH) Go binary"
  GOOS=linux GOARCH="$DEPLOY_ARCH" CGO_ENABLED=0 go build -o "$TMP_DIR/app" .
else
  echo "==> Skipping build (SKIP_BUILD=1); building binary only"
  GOOS=linux GOARCH="$DEPLOY_ARCH" CGO_ENABLED=0 go build -o "$TMP_DIR/app" .
fi

echo "==> Uploading release artifacts to $DEPLOY_HOST:$REMOTE_STAGE"
ssh "$DEPLOY_HOST" "mkdir -p '$REMOTE_STAGE/public'"
scp "$TMP_DIR/app" "$DEPLOY_HOST:$REMOTE_STAGE/app"
# public/hot points Vite at the local dev server; shipping it breaks every page.
rsync -az --delete --exclude hot public/ "$DEPLOY_HOST:$REMOTE_STAGE/public/"

echo "==> Applying release on $DEPLOY_HOST"
ssh "$DEPLOY_HOST" bash -s -- "$DEPLOY_DIR" "$DEPLOY_USER" "$DEPLOY_SERVICE" "$REMOTE_STAGE" <<'REMOTE_EOF'
set -euo pipefail

DEPLOY_DIR="$1"
DEPLOY_USER="$2"
DEPLOY_SERVICE="$3"
REMOTE_STAGE="$4"

trap 'rm -rf "$REMOTE_STAGE"' EXIT

if [[ ! -f "$DEPLOY_DIR/.env" ]]; then
  echo "Error: $DEPLOY_DIR/.env not found. Complete first-time setup in DEPLOYMENT.md first." >&2
  exit 1
fi

# Back up SQLite database before running migrations.
if [[ -f "$DEPLOY_DIR/storage/database.sqlite" ]]; then
  TS="$(date -u +%Y%m%dT%H%M%SZ)"
  sudo -u "$DEPLOY_USER" mkdir -p "$DEPLOY_DIR/storage/backups"
  BACKUP_PATH="$DEPLOY_DIR/storage/backups/database-$TS.sqlite"
  if command -v sqlite3 >/dev/null 2>&1; then
    sudo -u "$DEPLOY_USER" sqlite3 "$DEPLOY_DIR/storage/database.sqlite" ".backup '$BACKUP_PATH'"
  else
    sudo -u "$DEPLOY_USER" cp "$DEPLOY_DIR/storage/database.sqlite" "$BACKUP_PATH"
  fi
  echo "==> Database backed up to $BACKUP_PATH"
fi

# Keep previous binary for quick rollback.
if [[ -f "$DEPLOY_DIR/app" ]]; then
  sudo cp -a "$DEPLOY_DIR/app" "$DEPLOY_DIR/app.prev"
fi

# Install new binary and public assets (never touching storage/ or .env).
sudo install -o "$DEPLOY_USER" -g "$DEPLOY_USER" -m 0755 "$REMOTE_STAGE/app" "$DEPLOY_DIR/app.new"
sudo mv "$DEPLOY_DIR/app.new" "$DEPLOY_DIR/app"
sudo rsync -a --delete "$REMOTE_STAGE/public/" "$DEPLOY_DIR/public/"
sudo chown -R "$DEPLOY_USER:$DEPLOY_USER" "$DEPLOY_DIR/public"

echo "==> Running database migrations"
(
  cd "$DEPLOY_DIR"
  sudo -u "$DEPLOY_USER" ./app migrate --force
)

echo "==> Restarting $DEPLOY_SERVICE"
sudo systemctl restart "$DEPLOY_SERVICE"
sudo systemctl is-active --quiet "$DEPLOY_SERVICE"
REMOTE_EOF

echo "==> Checking health endpoint: $HEALTH_URL"
for i in {1..10}; do
  if curl -fsS --max-time 5 "$HEALTH_URL" >/dev/null; then
    echo "==> Deploy succeeded ($HEALTH_URL returned 200 OK)"
    exit 0
  fi
  sleep 1
done

echo "Warning: service restarted, but $HEALTH_URL did not return 200 within 10s." >&2
echo "Check logs on the server with: ssh $DEPLOY_HOST sudo journalctl -u $DEPLOY_SERVICE -n 50 --no-pager" >&2
exit 1
