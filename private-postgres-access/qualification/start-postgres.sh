#!/bin/sh
set -eu

# Issue a fresh certificate for this disposable server, including cached builds.
tls=/var/lib/postgresql/tls
install -d -m 0700 -o postgres -g postgres "$tls"
openssl req -x509 -newkey rsa:2048 -sha256 -nodes -days 2 \
    -subj /CN=postgres-qualification \
    -keyout "$tls/server.key" -out "$tls/server.crt"
chown postgres:postgres "$tls/server.key" "$tls/server.crt"
chmod 0600 "$tls/server.key"

exec docker-entrypoint.sh "$@"
