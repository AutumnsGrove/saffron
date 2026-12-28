# Updates

The app writes a file in `update-signal/`; a systemd unit on the box does the work
(`deploy/watcher/update.sh`, copied from Warbler). It only ever pulls
`ghcr.io/autumnsgrove/whisk` by digest, snapshots the database first, waits for health, and on
failure puts back both the old image and the snapshot.

By hand: `sudo systemctl start whisk-update.service`, then `cat update-signal/result` and
`journalctl -u whisk-update.service`.
