#!/usr/bin/env bash
# Encrypted logical backup of the TOPAMIZ database.
#
#   DATABASE_URL=postgresql://...  BACKUP_PASSPHRASE_FILE=/run/secrets/backup-pass \
#   BACKUP_DIR=/var/backups/topamiz  [BACKUP_S3_URI=s3://bucket/db] [RETENTION_DAYS=14] \
#   deploy/backup/pg-backup.sh
#
# Produces topamiz-<UTC timestamp>.dump.gpg (pg_dump custom format, encrypted
# with GPG AES-256; the GPG packet is integrity-protected) and a .sha256 of
# the encrypted file. Nothing is written unencrypted to disk. The passphrase
# is read from a file and never passed on the command line or logged.
# Optional upload uses the AWS CLI against any S3-compatible endpoint
# (AWS_ENDPOINT_URL for R2/B2). Local copies older than RETENTION_DAYS are
# deleted; offsite retention is a bucket lifecycle rule (see the docs).
set -euo pipefail

: "${DATABASE_URL:?DATABASE_URL is required}"
: "${BACKUP_PASSPHRASE_FILE:?BACKUP_PASSPHRASE_FILE is required}"
BACKUP_DIR="${BACKUP_DIR:-./backups}"
RETENTION_DAYS="${RETENTION_DAYS:-14}"
[ -s "$BACKUP_PASSPHRASE_FILE" ] || { echo "passphrase file is empty or missing" >&2; exit 1; }

mkdir -p "$BACKUP_DIR"
umask 077
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
out="$BACKUP_DIR/topamiz-$stamp.dump.gpg"
tmp="$out.partial"
trap 'rm -f "$tmp"' EXIT

# --no-owner/--no-acl: restorable into any role (Neon, a scratch database).
pg_dump --format=custom --compress=6 --no-owner --no-acl --dbname="$DATABASE_URL" \
  | gpg --batch --yes --quiet --pinentry-mode loopback --passphrase-file "$BACKUP_PASSPHRASE_FILE" \
        --symmetric --cipher-algo AES256 --s2k-digest-algo SHA512 --s2k-count 65011712 \
        --output "$tmp"
mv "$tmp" "$out"
( cd "$BACKUP_DIR" && sha256sum "$(basename "$out")" > "$(basename "$out").sha256" )
echo "backup written: $out ($(du -h "$out" | cut -f1))"

if [ -n "${BACKUP_S3_URI:-}" ]; then
  aws s3 cp --only-show-errors "$out" "$BACKUP_S3_URI/"
  aws s3 cp --only-show-errors "$out.sha256" "$BACKUP_S3_URI/"
  echo "uploaded to $BACKUP_S3_URI"
fi

find "$BACKUP_DIR" -maxdepth 1 -name 'topamiz-*.dump.gpg*' -type f -mtime +"$RETENTION_DAYS" -print -delete
