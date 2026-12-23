#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
project=${1:-${COMPOSE_PROJECT_NAME:-joinup-check}}
nginx=$(docker compose -p "$project" ps -q nginx)
if [[ -z "$nginx" ]]; then
    echo "Запустите стенд: docker compose -p $project up -d --build --wait" >&2
    exit 1
fi

image=grafana/k6:1.6.1
echo "Проект $project. Нагрузка 50 запросов/с, длительность 60 с." >&2
docker run --rm -i --network "container:$nginx" -e PROJECT="$project" -e IMAGE="$image" \
    "$image" run --quiet --no-usage-report - < load/read.js | tee load/report.md
