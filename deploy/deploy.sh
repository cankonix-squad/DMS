#!/usr/bin/env bash
set -Eeuo pipefail
sha=${1:?release SHA required}
[[ $sha =~ ^[a-f0-9]{40}$ ]] || exit 2
base=/root/cankonix-node/apps/DMS
exec 9>"$base/deploy.lock"
flock -w 900 9
release="$base/releases/$sha"
export RELEASE_SHA="$sha" DMS_ENV_FILE="$base/shared/.env"
mkdir -p "$release" "$base/backups"
tar -xzf - -C "$release"
cd "$release"
compose=(docker compose --env-file "$DMS_ENV_FILE" -f docker-compose.prod.yml)
"${compose[@]}" config --quiet
"${compose[@]}" build --pull
previous=$(readlink -f "$base/current" || true)
if [[ -n $previous && -d $previous ]]; then
  "${compose[@]}" exec -T db pg_dump -U dms dms | gzip > "$base/backups/pre-$sha.sql.gz"
fi
if ! "${compose[@]}" up -d --wait --wait-timeout 180; then
  if [[ -n $previous && -d $previous ]]; then
    export RELEASE_SHA=$(basename "$previous")
    docker compose --env-file "$DMS_ENV_FILE" -f "$previous/docker-compose.prod.yml" up -d --no-build --wait
  fi
  exit 1
fi
for attempt in {1..30}; do
  if curl --fail --silent --show-error https://dms.cankonix.com/api/health; then
    ln -sfn "$release" "$base/current"
    echo "Deployed $sha"
    exit 0
  fi
  sleep 4
done
exit 1
