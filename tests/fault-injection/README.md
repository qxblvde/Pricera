# Проверка сбоев

Из корня репозитория запустите отдельный локальный стенд. Используйте свободные порты и стандартные тестовые правила. Скрипт предназначен исключительно для pricera-check. Он останавливает Redis, Redpanda и PostgreSQL по очереди, создаёт тестовые товары и временное ограничение таблицы проекции. В финале добавляет синтетическую пару событий с отдельным UUID. Не используйте рабочую базу. Запускайте Python без флага -O.

```sh
docker compose -p pricera-check up -d --build api
curl --retry 20 --retry-all-errors --retry-delay 2 -fsS http://localhost:8080/health/ready
go test -tags=e2e -count=1 -v ./tests/integration
python3 tests/fault-injection/run.py
docker run --rm --network pricera-check_default -i grafana/k6:0.57.0 run --quiet - < tests/load/k6.js
docker compose -p pricera-check down
```

Каждая зависимость запускается снова через finally. Если сам процесс был прерван, восстановите контейнеры командой docker compose -p pricera-check up -d api. Данные именованного тома PostgreSQL сохраняются после down. Не запускайте испытания параллельно с изменением правил.
