# Демонстрация JoinUp

Запускайте команды в Bash из корня проекта. Для изолированной демонстрации можно предварительно выполнить `export COMPOSE_PROJECT_NAME=joinup-check`. Используйте одно имя проекта во всех терминалах. Порт 8080 должен быть свободен или задайте другой через `export JOINUP_PORT=8090`.

```bash
docker compose up -d --build --wait
docker compose ps -a
docker compose exec nginx nginx -t
base=http://127.0.0.1:${JOINUP_PORT:-8080}
```

Сервис migrate завершается с кодом 0. Базы и четыре сервера должны иметь статус healthy. Снаружи доступен только NGINX. Внутренние порты приведены в таблице.

| Сервис | Порт | Запросы | PostgreSQL |
| --- | --- | --- | --- |
| app | 8080 | Все записи, половина обычных чтений, резерв зеркала | db, joinup_user |
| app-read-1 | 8081 | Четверть обычных чтений | db, joinup_reader |
| app-read-2 | 8082 | Четверть обычных чтений | db, joinup_reader |
| app-mirror | 8083 | Чтения зеркала | db-replica, joinup_reader |

## Распределение запросов

NGINX выбирает группу через `map` по HTTP-методу. GET и HEAD основного API попадают в группу readers с весами 2, 1, 1. Взвешенный round robin распределяет запросы между доступными узлами. Доля основного равна 2/(2+1+1). Состояние группы общее для рабочих процессов благодаря `zone`. Доля запросов и доля времени процессора могут различаться.

```bash
for version in v1 v2; do
  for i in {1..40}; do
    curl -fsS -D - -o /dev/null "$base/api/$version/categories"
  done | grep -i '^X-Backend:' | sort | uniq -c
done
docker compose logs --tail 10 nginx
```

В изолированной серии при трёх исправных узлах для каждой версии ожидаются 20, 10 и 10 ответов. Заголовок X-Backend определяется по порту последнего upstream. В журнале видны реальные адреса, в том числе обе попытки при переключении зеркала.

## Ограничения на запись

```bash
for node in app-read-1:8081 app-read-2:8082 app-mirror:8083; do
  docker compose exec -T nginx wget -S -O- --post-data='{}' "http://$node/api/v2/event"
done
docker compose exec db psql -U joinup_reader -d join_up -c 'DELETE FROM category WHERE false'
docker compose exec db-replica psql -U joinup_user -d join_up -c 'DELETE FROM category WHERE false'
```

Ожидаются три HTTP 403, отказ в доступе к таблице на primary и запрет DELETE в транзакции только для чтения на standby. Условие WHERE false исключает изменение строк даже при неверной конфигурации.

## Зеркало и задержка репликации

Откройте / и /mirror/ в браузере. В Network проверьте пути JS, CSS, изображений и API. Выполните вход, создайте событие, отредактируйте его из второй версии и обновите первую. Проверьте /mirror/api/v1/docs и /mirror/api/v2/docs. Для карт и подсказок адреса нужны ключи из README до сборки.

```bash
docker compose exec db psql -U postgres -d join_up -c 'SELECT state, sync_state, sent_lsn, replay_lsn FROM pg_stat_replication'
docker compose exec db-replica psql -U postgres -d join_up -c 'SELECT pg_is_in_recovery(), pg_last_wal_replay_lsn()'
curl -si "$base/mirror/api/v2/categories"
```

Ожидаются streaming, async, признак восстановления t и X-Backend со значением app-mirror. Физическая реплика применяет WAL асинхронно. При первом запуске pg_basebackup копирует кластер, при следующих используется сохранённый том. На primary задан wal_keep_size=256MB. Если остановленная реплика пропустит уже удалённые сегменты WAL, понадобится новая базовая копия.

Следующий блок выполняйте только на демонстрационном стенде. Он приостанавливает применение WAL, создаёт пользователя через зеркало и возобновляет применение при выходе из подоболочки.

```bash
(
  set -e
  standby() { docker compose exec -T db-replica psql -U postgres -d join_up -c "$1"; }
  trap 'standby "SELECT pg_wal_replay_resume()"' EXIT
  standby 'SELECT pg_wal_replay_pause()'
  login=demo$(date +%s)
  curl -si -H 'Content-Type: application/json' -d "{\"login\":\"$login\",\"password\":\"demo-password\",\"name\":\"Demo\",\"age\":25,\"city\":\"Москва\"}" "$base/mirror/api/v2/user"
  standby "SELECT count(*) FROM users WHERE login='$login'"
  curl -si "$base/mirror/api/v2/categories"
  docker compose logs --tail 2 nginx
)
docker compose exec db-replica psql -U postgres -d join_up -c 'SELECT id, login FROM users ORDER BY id DESC LIMIT 1'
curl -si "$base/mirror/api/v2/categories"
```

POST возвращает 201 от app и Location с префиксом /mirror. На остановленной реплике пользователя ещё нет. Перед чтением app-mirror запрашивает позицию сброшенного на диск WAL у primary и сравнивает её с позицией воспроизведения standby. Проверка повторяется каждые 20 мс в пределах 200 мс. При таймауте или ошибке проверки бэкенд отвечает 503, NGINX повторяет чтение на app. После возобновления и применения WAL пользователь виден на standby, чтение снова обслуживает app-mirror. Для проверки свежести требуется доступный primary.

## Кэширование и сжатие

```bash
for path in / /mirror /mirror/ /static/img/ui-search.png /api/v2/categories /mirror/api/v1/categories /admin/ /management /status /health /ready /missing; do
  echo "$path"
  curl -sS -D - -o /dev/null "$base$path" | grep -Ei '^(HTTP/|Server:|Cache-Control:|Location:)'
done
asset=$(curl -fsS "$base/mirror/" | grep -oE '/mirror/assets/[^"]+\.js' | head -1)
curl -sS -D - -o /dev/null "$base$asset"
curl -sS -D - -o /dev/null -H 'Accept-Encoding: gzip' "$base$asset"
```

Ожидается Server со значением JoinUp. HTML приложения требует перепроверки (no-cache), хешированные JS и CSS получают год и immutable, публичные изображения — час. Для API и служебных страниц действует no-store. У JS есть Vary по Accept-Encoding, при запросе gzip добавляется Content-Encoding со значением gzip.

Для остановки используйте `docker compose down`. Тома с данными сохранятся.

## Мониторинг

Откройте [Grafana](http://localhost:8080/monitoring/) на порту стенда. При первом запуске логин `admin`, пароль задаёт `GRAFANA_PASSWORD` (по умолчанию `admin`). После входа откроется панель «JoinUp · Обзор приложения». Фильтр «Экземпляр» применяется к метрикам и логам.

Prometheus опрашивает `/metrics` каждого сервера каждые 5 секунд. Доступность на панели означает успешный сбор метрик. Скорость запросов и p95 рассчитываются за последнюю минуту по обращениям к API. При отсутствии запросов p95 не отображается. Alloy читает JSON-логи из общего тома `app_logs` и отправляет их в Loki с меткой `instance`.

Для демонстрации выполните несколько серий чтений. Обычный API распределяет их между тремя серверами, зеркало при актуальной реплике обращается к четвёртому.

```bash
for i in {1..20}; do
  curl -fsS -o /dev/null "$base/api/v2/categories"
  curl -fsS -o /dev/null "$base/mirror/api/v2/categories"
  sleep 1
done
```
