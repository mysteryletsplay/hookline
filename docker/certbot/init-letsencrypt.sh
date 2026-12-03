#!/bin/sh
# One-time Let's Encrypt bootstrap.
#
# Run this AFTER the stack is up (nginx starts with a self-signed placeholder
# certificate and serves the ACME HTTP-01 challenge on port 80):
#
#     docker compose up -d
#     ./docker/certbot/init-letsencrypt.sh
#
# Reads DOMAIN / CERTBOT_EMAIL / CERTBOT_STAGING from the repo-root .env.
set -eu

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
REPO_ROOT=$(cd "$SCRIPT_DIR/../.." && pwd)
ENV_FILE="$REPO_ROOT/.env"

# shellcheck disable=SC1090
. "$ENV_FILE"

STAGING_FLAG=""
if [ "${CERTBOT_STAGING:-0}" = "1" ]; then
    STAGING_FLAG="--staging"
fi

cd "$REPO_ROOT"

docker compose run --rm --entrypoint sh certbot -c \
  "certbot certonly --webroot -w /var/www/certbot $STAGING_FLAG \
     --email '$CERTBOT_EMAIL' --agree-tos --no-eff-email -d '$DOMAIN'"

# A restart (not a reload) so nginx's entrypoint re-renders its config and
# switches from the self-signed placeholder to the issued certificate.
docker compose restart nginx
echo "Certificate issued for $DOMAIN. nginx restarted."
