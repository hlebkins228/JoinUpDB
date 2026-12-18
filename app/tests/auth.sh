#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

: "${IMAP_USERNAME:?Set EMAIL_USERNAME in .mail.env}"
: "${IMAP_PASSWORD:?Set EMAIL_PASSWORD in .mail.env}"

work=$(mktemp -d)
cleanup() {
    if [[ -n ${server:-} ]]; then
        kill "$server" 2>/dev/null || true
        wait "$server" || true
    fi
    if [[ -n ${db:-} ]]; then docker rm -f "$db" >/dev/null; fi
    rm -rf "$work"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

go build -o "$work/server" ./cmd/server
sed "s/TEST_JWT_SECRET/$(cat /proc/sys/kernel/random/uuid)/" tests/server.yaml > "$work/config.yaml"

export POSTGRES_HOST=127.0.0.1 POSTGRES_USER=postgres POSTGRES_DB=joinup_test
POSTGRES_PASSWORD=$(cat /proc/sys/kernel/random/uuid)
export POSTGRES_PASSWORD
db=$(docker run -d --rm -p 127.0.0.1::5432 -e POSTGRES_DB -e POSTGRES_PASSWORD \
    --tmpfs /var/lib/postgresql/data postgres:16.6-bookworm)
address=$(docker port "$db" 5432/tcp)
export POSTGRES_PORT=${address##*:}
for attempt in {1..30}; do
    if docker exec "$db" pg_isready -h 127.0.0.1 -U postgres >/dev/null; then break; fi
    sleep 1
done
go run ./cmd/migrations up

export SERVER_HOST=127.0.0.1 SERVER_PORT=${E2E_PORT:-18080}
export BACKEND_URL="http://$SERVER_HOST:$SERVER_PORT"
(cd "$work" && exec ./server) > "$work/server.log" 2>&1 &
server=$!
for attempt in {1..50}; do
    sleep 0.2
    if ! kill -0 "$server" 2>/dev/null; then
        tail -n 1 "$work/server.log"
        exit 1
    fi
    if curl --noproxy '*' -fs "$BACKEND_URL/api/v1/categories" >/dev/null; then
        go test -tags=e2e ./internal/e2e_test -run '^TestAuthentication$' -count=1 -timeout=6m -v
        exit 0
    fi
done
echo 'Application did not become ready' >&2
exit 1
