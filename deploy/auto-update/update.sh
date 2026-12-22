#!/usr/bin/env bash
# Installs the newest signed image and rolls back if it isn't healthy.
set -euo pipefail

DIR=/opt/capture-maps
IMAGE=ghcr.io/zxcv32/capture-maps
SIGNER=https://github.com/zxcv32/capture-maps/.github/workflows/docker-publish.yml@refs/heads/main
cd "$DIR"
exec 9>"$DIR/.update.lock"
flock -n 9 || { echo "another update is running"; exit 0; }

for key in GOOGLE_MAPS_API_KEY GOOGLE_MAPS_BROWSER_KEY; do
  grep -q "^$key=." .env || { echo "$key is not set in $DIR/.env, nothing to do"; exit 0; }
done

start() { # $1 = local tag
  CAPTURE_MAPS_IMAGE=capture-maps-local CAPTURE_MAPS_TAG=$1 \
    docker compose -p capture-maps -f docker-compose.prod.yml up -d --pull never
}
healthy() {
  for _ in $(seq 30); do
    curl -fsS -m 3 http://127.0.0.1:9002/healthz >/dev/null 2>&1 && return 0
    sleep 1
  done
  return 1
}

docker pull -q "$IMAGE:main" >/dev/null
# Verify and run the digest, not the tag, so the tag can't change in between.
digest=$(docker image inspect "$IMAGE:main" --format '{{range .RepoDigests}}{{println .}}{{end}}' | grep -m1 "^$IMAGE@")
new=$(docker image inspect "$digest" --format '{{.Id}}')
old=$(docker image inspect capture-maps-local:current --format '{{.Id}}' 2>/dev/null || true)
if [ "$new" = "$old" ]; then
  echo "already up to date: $digest"
  start current
  healthy
  exit
fi

cosign verify --certificate-identity "$SIGNER" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com "$digest" >/dev/null
echo "signature verified: $digest"

stale=$(docker image inspect capture-maps-local:previous --format '{{.Id}}' 2>/dev/null || true)
[ -z "$old" ] || docker tag "$old" capture-maps-local:previous
docker tag "$digest" capture-maps-local:current
if start current && healthy; then
  echo "updated to $digest"
  # Keep one previous version for rollback, remove the one before it.
  if [ -n "$stale" ] && [ "$stale" != "$old" ] && [ "$stale" != "$new" ]; then
    docker image rm "$stale" >/dev/null || true
  fi
  exit 0
fi

echo "new version is not healthy" >&2
if [ -n "$old" ]; then
  docker tag "$old" capture-maps-local:current
  start current && healthy && echo "rolled back to the previous version" >&2
else
  docker compose -p capture-maps -f docker-compose.prod.yml down 2>/dev/null || true
fi
exit 1
