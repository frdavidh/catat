#!/bin/sh
# Backup database produksi ke satu file pg_dump. Cocok dijalankan dari cron.
set -eu
umask 077

cd "$(dirname "$0")/.."
backup_dir=${BACKUP_DIR:-/var/backups/catat}
keep_days=${BACKUP_KEEP_DAYS:-14}
mkdir -p "$backup_dir"
file="$backup_dir/catat-$(date +%Y%m%d-%H%M%S).dump"

# File sementara mencegah backup yang gagal dianggap utuh.
trap 'rm -f "$file.tmp"' EXIT
docker compose -f docker-compose.prod.yml exec -T postgres pg_dump -U catat -Fc catat >"$file.tmp"
mv "$file.tmp" "$file"

find "$backup_dir" -name 'catat-*.dump' -mtime +"$keep_days" -delete
echo "$file"
