#!/bin/sh
# Membangun web di dalam container (server tidak perlu Node), lalu menggantinya
# secara atomik: $WEB_ROOT/current menunjuk ke rilis terbaru.
set -eu
umask 022

cd "$(dirname "$0")/.."
web_root=${WEB_ROOT:-/var/www/catat}
release="$web_root/releases/$(date +%Y%m%d-%H%M%S)"
mkdir -p "$release"

# Sumber dipasang read-only, jadi repo tidak terisi node_modules atau dist.
docker run --rm \
  --user "$(id -u):$(id -g)" \
  -e HOME=/tmp -e VITE_API_URL=/api \
  -v "$PWD/web:/src:ro" \
  -v "$release:/out" \
  node:24-alpine sh -ec '
    mkdir /tmp/build
    cd /src
    cp -r index.html package.json package-lock.json vite.config.js src /tmp/build/
    cd /tmp/build
    npm ci --no-audit --no-fund
    npm run build
    cp -r dist/. /out/
  '

test -s "$release/index.html"
ln -sfn "$release" "$web_root/current.new"
mv -Tf "$web_root/current.new" "$web_root/current"
echo "web aktif: $release"
