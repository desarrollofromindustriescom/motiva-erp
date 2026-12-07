#!/usr/bin/env bash
# Restores a dump made by backup.sh.
#
#   ./restore.sh <file.dump>             into the database "motiva_restore", to check it
#   ./restore.sh <file.dump> --replace   replaces the database of the application
#
# With --replace the current database isn't deleted: it is renamed to <name>_before_<date>.
#
# DB_CONTAINER   name of the postgres container   (motiva-pgdb)
# API_CONTAINER  stopped while it is replaced     (motiva-goapi)
set -euo pipefail

DB_CONTAINER="${DB_CONTAINER:-motiva-pgdb}"
API_CONTAINER="${API_CONTAINER:-motiva-goapi}"
CHECK_DB="motiva_restore"

usage() {
   echo "Usage: $0 <file.dump> [--replace]" >&2
   exit 1
}

[[ $# -ge 1 && $# -le 2 ]] || usage
file="$1"
mode="${2:-}"
[[ -z "$mode" || "$mode" == "--replace" ]] || usage
[[ -r "$file" ]] || {
   echo "Can't read $file" >&2
   exit 1
}

db="$(docker exec "$DB_CONTAINER" printenv POSTGRES_DB)"
user="$(docker exec "$DB_CONTAINER" printenv POSTGRES_USER)"

# connected to template1, so any other database can be renamed or dropped
sql() { docker exec -i "$DB_CONTAINER" psql -q -v ON_ERROR_STOP=1 -U "$user" -d template1 "$@"; }

load() {
   sql -c "DROP DATABASE IF EXISTS \"$1\"" -c "CREATE DATABASE \"$1\" TEMPLATE template0"
   docker exec -i "$DB_CONTAINER" pg_restore -U "$user" -d "$1" --exit-on-error --single-transaction < "$file"
}

if [[ -z "$mode" ]]; then
   load "$CHECK_DB"
   echo "Restored into \"$CHECK_DB\", the database of the application was not touched."
   exit 0
fi

echo "The database \"$db\" of $DB_CONTAINER will be replaced with $file"
read -r -p "Write the name of the database to continue: " answer
[[ "$answer" == "$db" ]] || {
   echo "Cancelled"
   exit 1
}

new="motiva_incoming"
old="${db}_before_$(date +%Y%m%d_%H%M%S)"

# loaded apart first: if the dump is wrong, nothing changes
load "$new"

if [[ "$(docker inspect -f '{{.State.Running}}' "$API_CONTAINER" 2> /dev/null || true)" == "true" ]]; then
   docker stop "$API_CONTAINER" > /dev/null
   trap 'docker start "$API_CONTAINER" > /dev/null' EXIT
fi

sql -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '$db' AND pid <> pg_backend_pid()" > /dev/null
# both renames or none
sql --single-transaction -c "ALTER DATABASE \"$db\" RENAME TO \"$old\"" -c "ALTER DATABASE \"$new\" RENAME TO \"$db\""

echo "Restored. The previous database was kept as \"$old\"."
