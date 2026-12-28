#!/usr/bin/env bash
# Install Saffron on the box. Idempotent. It builds nothing and does not expose the tailnet.
#
#   cd ~/Saffron && sudo deploy/install.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="$ROOT/.env"
die() { printf 'install: error: %s\n' "$*" >&2; exit 1; }
log() { printf 'install: %s\n' "$*"; }

[ "$(id -u)" -eq 0 ] || die "run with sudo: sudo $0"
for tool in docker systemctl ss curl sed install; do
	command -v "$tool" >/dev/null 2>&1 || die "$tool is required"
done
owner="${SUDO_USER:-}"
[ -n "$owner" ] && [ "$owner" != root ] || die "run with sudo from the deploy user, not as root"

if [ ! -f "$ENV_FILE" ]; then
	install -m 600 "$ROOT/.env.example" "$ENV_FILE"
	sed -i "s/^SAFFRON_UID=.*/SAFFRON_UID=$(id -u "$owner")/; s/^SAFFRON_GID=.*/SAFFRON_GID=$(id -g "$owner")/" "$ENV_FILE"
	log "created .env"
fi
chown "$owner" "$ENV_FILE"
chmod 600 "$ENV_FILE"
grep -q '^SAFFRON_ALLOWED_HOSTS=.\+' "$ENV_FILE" || die "set SAFFRON_ALLOWED_HOSTS in .env, then run this again"

install -d -m 700 -o "$owner" "$ROOT/data"
install -d -m 755 -o "$owner" "$ROOT/update-signal"

if ss -ltn "sport = :8905" 2>/dev/null | grep -q LISTEN; then
	[ -n "$(docker ps --filter name=^saffron$ -q)" ] || die "port 8905 is already in use"
fi

for unit in saffron-update.path saffron-update.service saffron-tick.service saffron-tick.timer; do
	sed "s|@INSTALL_DIR@|$ROOT|g; s|@USER@|$owner|g" "$ROOT/deploy/watcher/$unit" >"/etc/systemd/system/$unit"
	chmod 644 "/etc/systemd/system/$unit"
done
systemctl daemon-reload
systemctl enable --now saffron-update.path saffron-tick.timer >/dev/null

cd "$ROOT"
docker compose pull
docker compose up -d
for _ in $(seq 1 120); do
	if curl -fsS --max-time 2 http://127.0.0.1:8905/healthz; then
		printf '\n'
		log "running. Expose it once: sudo tailscale serve --bg --https=8905 http://127.0.0.1:8905"
		log "then add the Meridian snippets in deploy/meridian/ and the two post-boot checks"
		exit 0
	fi
	sleep 1
done
docker compose logs --tail=40 >&2
die "did not become healthy"
