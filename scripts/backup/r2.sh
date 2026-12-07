#!/usr/bin/env bash
# rclone (in docker, nothing to install) connected to the R2 of the backups. BACKUP_DIR is
# seen as /data & the bucket as r2:<bucket>.
#
#   ./r2.sh ls r2:my-bucket/db                           list the backups
#   ./r2.sh copy r2:my-bucket/db/<file.dump> /data       download one to BACKUP_DIR
#
# The R2_* variables are read from the environment or from the .env of the project.
set -euo pipefail

BACKUP_DIR="${BACKUP_DIR:-/var/backups/motiva}"
ENV_FILE="${ENV_FILE:-$(dirname "$0")/../../.env}"

# only the variables it needs are read, the file isn't executed
setting() {
   local value="${!1:-}"

   if [[ -z "$value" && -r "$ENV_FILE" ]]; then
      value="$(sed -n "s/^$1=//p" "$ENV_FILE" | tail -n 1 | tr -d '\r')"
      value="${value%\"}"
      value="${value#\"}"
      value="${value%\'}"
      value="${value#\'}"
   fi

   printf '%s' "$value"
}

account="$(setting R2_ACCOUNT_ID)"
key="$(setting R2_ACCESS_KEY_ID)"
secret="$(setting R2_SECRET_ACCESS_KEY)"
bucket="$(setting R2_BUCKET)"

# "check" says whether it is configured: 0 yes (it prints the bucket), 2 not at all, 1 incomplete
if [[ -z "$account$key$secret$bucket" ]]; then
   [[ "${1:-}" == "check" ]] || echo "R2 is not configured" >&2
   exit 2
fi

if [[ -z "$account" || -z "$key" || -z "$secret" || -z "$bucket" ]]; then
   echo "R2 is incomplete: R2_ACCOUNT_ID, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY & R2_BUCKET are needed" >&2
   exit 1
fi

# it is part of the address, which rclone writes in its errors: anything else put there (a token
# for example) would end up in the logs
if [[ -z "${R2_ENDPOINT:-}" && ! "$account" =~ ^[0-9a-f]{32}$ ]]; then
   echo "R2_ACCOUNT_ID must be the account ID (32 letters & numbers), not a token or a URL" >&2
   exit 1
fi

if [[ "${1:-}" == "check" ]]; then
   echo "$bucket"
   exit 0
fi

# exported so the keys aren't visible in the arguments of the process
export RCLONE_CONFIG=/dev/null
export RCLONE_CONFIG_R2_TYPE=s3
export RCLONE_CONFIG_R2_PROVIDER=Cloudflare
export RCLONE_CONFIG_R2_ACCESS_KEY_ID="$key"
export RCLONE_CONFIG_R2_SECRET_ACCESS_KEY="$secret"
export RCLONE_CONFIG_R2_ENDPOINT="${R2_ENDPOINT:-https://$account.r2.cloudflarestorage.com}"
# a token limited to one bucket can't check or create buckets
export RCLONE_CONFIG_R2_NO_CHECK_BUCKET=true

vars=()
for name in $(compgen -e RCLONE_); do vars+=(-e "$name"); done

exec docker run --rm --user "$(id -u):$(id -g)" "${vars[@]}" \
   -v "$BACKUP_DIR:/data:z" rclone/rclone:1.71 "$@"
