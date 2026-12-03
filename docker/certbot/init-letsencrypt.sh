#!/bin/sh
# One-time Let's Encrypt bootstrap.
#
# Run this AFTER the stack is up (so nginx can serve the ACME HTTP-01
# challenge on port 80):
#
#     cd docker && docker compose up -d
#     ./certbot/init-letsencrypt.sh
#
# Reads DOMAIN / CERTBOT_EMAIL / CERTBOT_STAGING from the repo-root .env.
set -eu

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
COMPOSE_DIR=$(cd "$SCRIPT_DIR/.." && pwd)
ENV_FILE="$COMPOSE_DIR/../.env"

# shellcheck disable=SC1090
. "$ENV_FILE"

STAGING_FLAG=""
if [ "${CERTBOT_STAGING:-0}" = "1" ]; then
    STAGING_FLAG="--staging"
fi

cd "$COMPOSE_DIR"

docker compose run --rm --entrypoint sh certbot -c \
  "certbot certonly --webroot -w /var/www/certbot $STAGING_FLAG \
     --email '$CERTBOT_EMAIL' --agree-tos --no-eff-email -d '$DOMAIN'"

docker compose exec nginx nginx -s reload
echo "Certificate issued for $DOMAIN. nginx reloaded."
