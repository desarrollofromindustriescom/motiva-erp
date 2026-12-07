#!/usr/bin/env bash
# Backup of the database: a compressed dump (pg_dump -Fc) of the running container, saved on
# the server & uploaded to R2 when it is configured (see r2.sh).
#
#   ./backup.sh
#
# BACKUP_DIR    where the dumps are saved           (/var/backups/motiva)
# KEEP_DAYS     older dumps are removed             (7)
# DB_CONTAINER  name of the postgres container      (motiva-pgdb)
set -euo pipefail

BACKUP_DIR="${BACKUP_DIR:-/var/backups/motiva}"
KEEP_DAYS="${KEEP_DAYS:-7}"
DB_CONTAINER="${DB_CONTAINER:-motiva-pgdb}"

log() { echo "[$(date '+%F %T')] $*"; }

[[ "$KEEP_DAYS" =~ ^[1-9][0-9]*$ ]] || {
   log "KEEP_DAYS must be a positive number" >&2
   exit 1
}

# the dumps have personal data: only its owner can read them
umask 077
mkdir -p "$BACKUP_DIR"

# the date of the name is the one of the business, whatever the timezone of the server is
file="$BACKUP_DIR/motiva_$(TZ=America/Mexico_City date +%F_%H%M%S).dump"
partial="$file.partial"

# a dump that failed is never left looking like a good one
trap 'rm -f "$partial"' EXIT

log "Creating $file"
docker exec "$DB_CONTAINER" sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > "$partial"

# the dump must be readable
docker exec -i "$DB_CONTAINER" pg_restore --list < "$partial" > /dev/null

mv "$partial" "$file"
log "Done ($(du -h "$file" | cut -f1))"

# every dump that isn't in R2 yet, so the ones whose upload failed are sent too
status=0
bucket="$(BACKUP_DIR="$BACKUP_DIR" "$(dirname "$0")/r2.sh" check)" || status=$?

case $status in
   0)
      log "Uploading to R2"
      BACKUP_DIR="$BACKUP_DIR" "$(dirname "$0")/r2.sh" copy /data "r2:$bucket/db" --include '/motiva_*.dump'
      log "Uploaded"
      ;;
   2) log "R2 is not configured, only the local copy was made" ;;
   *) exit "$status" ;;
esac

# only after a good backup & upload, so the old ones stay while the new ones fail
find "$BACKUP_DIR" -maxdepth 1 -type f -name 'motiva_*.dump' -mtime "+$((KEEP_DAYS - 1))" -print -delete
