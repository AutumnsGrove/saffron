# Install

First time, on the box:

    git clone https://github.com/AutumnsGrove/whisk ~/Whisk
    cd ~/Whisk
    cp .env.example .env && chmod 600 .env      # set WHISK_ALLOWED_HOSTS
    sudo deploy/install.sh
    sudo tailscale serve --bg --https=8905 http://127.0.0.1:8905

The image package on GHCR must be public, because the box and the watcher pull without a login.

Check it: `curl -s http://127.0.0.1:8905/healthz` and `docker compose exec whisk /whisk doctor`.

Restore: `docker compose stop`, copy a snapshot over `data/whisk.db`, delete the `-wal` and `-shm`
files beside it, `docker compose up -d`.

Uninstall: `docker compose down`, `sudo systemctl disable --now whisk-update.path whisk-tick.timer`,
remove the unit files.
