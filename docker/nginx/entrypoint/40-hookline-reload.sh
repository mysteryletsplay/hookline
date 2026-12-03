#!/bin/sh
# Run by the nginx image's entrypoint just before nginx starts. Reloads nginx
# every 6h so certificates renewed by the certbot service are picked up
# without a restart.
(while :; do sleep 6h; nginx -s reload; done) &
