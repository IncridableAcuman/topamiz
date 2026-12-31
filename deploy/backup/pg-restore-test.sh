#!/usr/bin/env bash
# Proves a backup restores: verifies its checksum, decrypts it, restores it
# into a NEW scratch database and checks the result. It never touches an
# existing database: the target name is generated and must not exist.
#
#   RESTORE_ADMIN_URL=postgresql://user:pass@host:5432/postgres \
#   BACKUP_PASSPHRASE_FILE=... deploy/backup/pg-restore-test.sh backups/topamiz-<stamp>.dump.gpg [--keep]
#
# RESTORE_ADMIN_URL must point at a server where the role may CREATE DATABASE
# (a local or staging server — never production). With --keep the scratch
# database is left for inspection; otherwise it is dropped at the end (it is
# the script's own database, created moments earlier).
set -euo pipefail

file="${1:?usage: pg-restore-test.sh <backup.dump.gpg> [--keep]}"
keep="${2:-}"
: "${RESTORE_ADMIN_URL:?RESTORE_ADMIN_URL is required}"
: "${BACKUP_PASSPHRASE_FILE:?BACKUP_PASSPHRASE_FILE is required}"

started=$(date +%s)
echo "1/5 checksum"
( cd "$(dirname "$file")" && sha256sum --check --quiet "$(basename "$file").sha256" )

db="topamiz_restore_$(date -u +%Y%m%d%H%M%S)_$RANDOM"
base="${RESTORE_ADMIN_URL%/*}"
query="${RESTORE_ADMIN_URL#*\?}"; [ "$query" = "$RESTORE_ADMIN_URL" ] && query="" || query="?$query"
target="$base/$db$query"
psql_admin() { psql --no-psqlrc -v ON_ERROR_STOP=1 -qtA --dbname="$RESTORE_ADMIN_URL" "$@"; }

exists=$(psql_admin -c "SELECT 1 FROM pg_database WHERE datname = '$db'")
[ -z "$exists" ] || { echo "refusing: $db exists" >&2; exit 1; }
echo "2/5 create scratch database $db"
psql_admin -c "CREATE DATABASE \"$db\""
cleanup() {
  if [ "$keep" != "--keep" ]; then
    psql_admin -c "DROP DATABASE IF EXISTS \"$db\" WITH (FORCE)" && echo "scratch database dropped"
  else
    echo "kept: $target"
  fi
}
trap cleanup EXIT

echo "3/5 decrypt and restore"
gpg --batch --quiet --pinentry-mode loopback --passphrase-file "$BACKUP_PASSPHRASE_FILE" --decrypt "$file" \
  | pg_restore --no-owner --no-acl --exit-on-error --dbname="$target"

echo "4/5 verify"
psql_t() { psql --no-psqlrc -v ON_ERROR_STOP=1 -qtA --dbname="$target" -c "$1"; }
version=$(psql_t "SELECT max(version_id) FROM goose_db_version WHERE is_applied")
echo "  migration version: $version"
for t in users listings claims claim_answers conversations messages handovers reward_agreements payments audit_logs listing_appeals; do
  printf '  %-18s %s rows\n' "$t" "$(psql_t "SELECT count(*) FROM $t")"
done
# Encrypted columns came back as ciphertext (opening them needs the data key,
# which is never in the backup).
psql_t "SELECT count(*) FROM listings WHERE private_details <> '' " | grep -qx 0 || echo "  note: rows with legacy plaintext private details (backfilled at next API start)"
fk=$(psql_t "SELECT count(*) FROM pg_constraint WHERE contype = 'f' AND NOT convalidated")
[ "$fk" = 0 ] || { echo "unvalidated foreign keys: $fk" >&2; exit 1; }

echo "5/5 done in $(( $(date +%s) - started ))s"
