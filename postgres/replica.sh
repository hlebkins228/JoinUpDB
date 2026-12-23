#!/bin/sh
set -eu

export PGPASSWORD=$(cat /replication/password)
chmod 700 "$PGDATA"
if [ ! -s "$PGDATA/PG_VERSION" ]; then
    pg_basebackup -h db -U joinup_replica -D "$PGDATA" -R -X stream -c fast
fi
exec postgres -c hot_standby=on
