#!/usr/bin/env bash
# Installs (or updates) the daily backup on the server. Run it again if the .service or .timer
# change, or if the project is moved; the changes of backup.sh apply without it.
#
#   sudo ./install.sh [user]   the user that runs the backups (the one that calls sudo)
set -euo pipefail

UNIT_DIR="${UNIT_DIR:-/etc/systemd/system}"
BACKUP_DIR="/var/backups/motiva"

[[ $EUID -eq 0 ]] || {
   echo "Run it with sudo" >&2
   exit 1
}

user="${1:-${SUDO_USER:-root}}"
dir="$(cd "$(dirname "$0")" && pwd)"

if [[ "$user" != "root" ]] && ! id -nG "$user" | tr ' ' '\n' | grep -qx docker; then
   echo "The user $user is not in the docker group: sudo usermod -aG docker $user" >&2
   exit 1
fi

install -d -m 700 -o "$user" "$BACKUP_DIR"
sed -e "s|__USER__|$user|" -e "s|__SCRIPTS_DIR__|$dir|" "$dir/motiva-backup.service" > "$UNIT_DIR/motiva-backup.service"
install -m 644 "$dir/motiva-backup.timer" "$UNIT_DIR/motiva-backup.timer"

systemctl daemon-reload
systemctl enable motiva-backup.timer
# restarted so a change of its time applies
systemctl restart motiva-backup.timer
systemctl list-timers motiva-backup.timer --no-pager
