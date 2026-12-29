# Deploying Sidereal Dominion

This guide covers deploying Sidereal Dominion to a DigitalOcean Ubuntu droplet running Caddy locally alongside another site (`sjantolin.pbbgaming.com`).

## Architecture Overview

- **Single Go binary**:
  Views (`resources/views/`), migrations, seeders, and schema dumps are compiled into the `app` binary.
- **Frontend assets**:
  Built locally with `npm run build` into `public/build/` and synced to the server.
  `INERTIA_SSR=false`, so Node is not needed on the server.
- **Database**:
  Pure-Go SQLite (`modernc.org/sqlite`) stored at `/opt/sidereal/storage/database.sqlite`—no CGO or external database server required.
- **Isolation**:
  Sidereal runs under its own system user (`sidereal`), its own directory (`/opt/sidereal`), its own `systemd` service (`sidereal.service`), and its own loopback port (e.g., `127.0.0.1:8001`), behind a separate site block in `/etc/caddy/Caddyfile`.
- **Proxy headers**: `bootstrap/app.go` trusts `127.0.0.1` and `::1`, so Caddy's `X-Forwarded-*` headers preserve client IPs and `https://` URL generation.

---

## First-Time Server Setup

### 1. Check existing ports and Caddy config

Verify which ports are already in use (especially by `sjantolin.pbbgaming.com`) before choosing a port for Sidereal:

```sh
sudo ss -tlnp
cat /etc/caddy/Caddyfile
```

The examples below assume port `8001` is free.
Substitute another unused loopback port if needed.

### 2. Create the `sidereal` user and directory

```sh
sudo useradd --system --home-dir /opt/sidereal --shell /usr/sbin/nologin sidereal
sudo mkdir -p /opt/sidereal/public /opt/sidereal/storage
sudo chown -R sidereal:sidereal /opt/sidereal
```

*(Optional, recommended for clean SQLite backups during deploys)*:

```sh
sudo apt-get update && sudo apt-get install -y sqlite3
```

### 3. Build and upload the initial release

From your local machine:

```sh
npm ci
npm run build
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/sidereal-app .

scp /tmp/sidereal-app user@your-droplet:/tmp/sidereal-app
rsync -avz --delete public/ user@your-droplet:/tmp/sidereal-public/
rm /tmp/sidereal-app
```

*(Use `GOARCH=arm64` if your droplet uses an ARM CPU.)*

On the droplet:

```sh
sudo install -o sidereal -g sidereal -m 0755 /tmp/sidereal-app /opt/sidereal/app
sudo rsync -a --delete /tmp/sidereal-public/ /opt/sidereal/public/
sudo chown -R sidereal:sidereal /opt/sidereal
rm -rf /tmp/sidereal-app /tmp/sidereal-public
```

### 4. Create the production `.env`

Generate a production `APP_KEY`:

```sh
/opt/sidereal/app key:generate --show
```

Create `/opt/sidereal/.env` with `sudoedit /opt/sidereal/.env`:

```ini
APP_NAME="Sidereal Dominion"
APP_ENV=production
APP_DEBUG=false
APP_KEY=base64:REPLACE_WITH_GENERATED_KEY
APP_URL=https://sidereal.pbbgaming.com

SERVER_HOST=127.0.0.1
SERVER_PORT=8001

LOG_CHANNEL=stderr
LOG_LEVEL=info

DATABASE_URL=sqlite:storage/database.sqlite

SESSION_DRIVER=database
SESSION_TABLE=sessions
SESSION_LIFETIME=120

CACHE_STORE=database
QUEUE_CONNECTION=database

INERTIA_SSR=false

# Mail (used for user invitations)
MAIL_MAILER=resend
MAIL_FROM_ADDRESS=noreply@pbbgaming.com
MAIL_FROM_NAME="${APP_NAME}"
RESEND_API_KEY=REPLACE_IF_USING_RESEND
```

Lock down permissions:

```sh
sudo chown sidereal:sidereal /opt/sidereal/.env
sudo chmod 600 /opt/sidereal/.env
```

### 5. Run migrations and create the first admin account

```sh
cd /opt/sidereal
sudo -u sidereal ./app migrate --force
sudo -u sidereal ./app user:create-admin
```

### 6. Configure `systemd`

Create `/etc/systemd/system/sidereal.service`:

```ini
[Unit]
Description=Sidereal Dominion
After=network.target

[Service]
Type=simple
User=sidereal
Group=sidereal
WorkingDirectory=/opt/sidereal
ExecStart=/opt/sidereal/app
Restart=on-failure
RestartSec=3
TimeoutStopSec=30

[Install]
WantedBy=multi-user.target
```

Enable, start, and test the health endpoint locally:

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now sidereal
sudo systemctl status sidereal --no-pager
curl -i http://127.0.0.1:8001/up
```

You should see `HTTP/1.1 200 OK`.

### 7. Add `sidereal.pbbgaming.com` to Caddy (safely)

Back up the existing `Caddyfile` before editing:

```sh
sudo cp /etc/caddy/Caddyfile /etc/caddy/Caddyfile.bak
```

Append a new site block to `/etc/caddy/Caddyfile` without modifying the `sjantolin.pbbgaming.com` block:

```caddyfile
sidereal.pbbgaming.com {
    reverse_proxy 127.0.0.1:8001
}
```

Validate the configuration, then **reload** Caddy (reload applies the new block with zero downtime for `sjantolin.pbbgaming.com`):

```sh
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

Verify both sites respond over HTTPS:

```sh
curl -I https://sidereal.pbbgaming.com/up
curl -I https://sjantolin.pbbgaming.com
```

---

## Subsequent Deploys

Use [`scripts/deploy.sh`](scripts/deploy.sh) from your local machine:

```sh
./scripts/deploy.sh user@your-droplet
```

What the script does:
1. Runs `npm run build` and cross-compiles the Linux Go binary into a temporary directory.
2. Uploads the binary and syncs `public/` to the droplet (never touching `/opt/sidereal/storage/` or `/opt/sidereal/.env`).
3. Backs up `storage/database.sqlite` to `storage/backups/database-<timestamp>.sqlite`.
4. Saves the previous binary to `/opt/sidereal/app.prev`.
5. Swaps in the new binary and `public/`, runs `./app migrate --force`, and restarts `sidereal.service`.
6. Polls `https://sidereal.pbbgaming.com/up` to confirm the service came back up healthy.

Optional overrides:

```sh
DEPLOY_ARCH=arm64 DEPLOY_DIR=/opt/sidereal HEALTH_URL=https://sidereal.pbbgaming.com/up ./scripts/deploy.sh user@your-droplet
```

---

## Rollback

If a deploy has an issue and no irreversible migration ran:

```sh
cd /opt/sidereal
sudo mv app.prev app
sudo systemctl restart sidereal
```

If you also need to restore the SQLite database from the pre-deploy backup:

```sh
sudo systemctl stop sidereal
sudo -u sidereal cp storage/backups/database-<timestamp>.sqlite storage/database.sqlite
sudo systemctl start sidereal
```

---

## Operations & Troubleshooting

- **View application logs**:
  ```sh
  sudo journalctl -u sidereal -f
  ```
- **View Caddy logs**:
  ```sh
  sudo journalctl -u caddy -n 50 --no-pager
  ```
- **Queue workers & scheduler (future)**:
  Currently `jobs/jobs.go` has no queued jobs and `commands/schedule.go` only has the starter `inspire` command.
  When you add production queued jobs or scheduled tasks:
  - Add a `sidereal-queue.service` systemd unit running `ExecStart=/opt/sidereal/app queue:work`, and run `sudo -u sidereal ./app queue:restart` after replacing the binary on deploys.
  - Add a cron entry for the `sidereal` user:
    ```cron
    * * * * * cd /opt/sidereal && ./app schedule:run >> /dev/null 2>&1
    ```
