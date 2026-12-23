#!/bin/sh
set -eu

rule='host replication joinup_replica samenet scram-sha-256'
if [ -f "$PGDATA/pg_hba.conf" ] && ! grep -Fxq "$rule" "$PGDATA/pg_hba.conf"; then
    echo "$rule" >> "$PGDATA/pg_hba.conf"
fi

if [ "$#" -gt 0 ]; then
    exec docker-entrypoint.sh "$@"
fi
