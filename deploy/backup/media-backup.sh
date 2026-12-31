#!/usr/bin/env bash
# Copies listing photos and avatars from the primary bucket to a backup
# bucket (ideally another provider or account). Copy-only: objects deleted
# from the primary stay in the backup until its lifecycle rule expires them,
# so an accidental or malicious delete is recoverable.
#
#   rclone remotes "primary" and "backup" configured via RCLONE_CONFIG_* env:
#   PRIMARY=primary:topamiz BACKUP=backup:topamiz-media-backup deploy/backup/media-backup.sh
set -euo pipefail
: "${PRIMARY:?PRIMARY (rclone remote:bucket) is required}"
: "${BACKUP:?BACKUP (rclone remote:bucket) is required}"
rclone copy "$PRIMARY" "$BACKUP" --checksum --transfers 8 --stats-one-line --stats 30s
rclone check "$PRIMARY" "$BACKUP" --one-way --size-only
