# Go Microservice - High Load

Микросервис на Go 1.26 для управления пользователями (CRUD), с конкурентной
обработкой, rate limiting через `golang.org/x/time/rate`,
метриками Prometheus и журналированием операций в S3-совместимое
хранилище (Silo). Запуск - через `docker compose`.

---

## Требования

- Docker 24+
- Docker Compose v2 (`docker compose`, не `docker-compose`)
- `wrk` для нагрузочных тестов
- `curl` для проверки API

---

## Структура проекта

```text
go-microservice/
├── main.go
├── handlers/
│   ├── user_handler.go
│   └── integration_handler.go
├── services/
│   ├── user_service.go
│   └── integration_service.go
├── models/
│   └── user.go
├── utils/
│   ├── logger.go
│   └── rate_limiter.go
├── metrics/
│   ├── prometheus.go
│   └── middleware.go
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
└── README.md
```

---

## Запуск

```bash
docker compose up -d --build
```

Проверка, что всё поднялось:

```bash
docker compose ps
curl http://localhost:8080/api/users
```

- Сервис: <http://localhost:8080>
- Метрики Prometheus: <http://localhost:8080/metrics>
- Консоль Silo (S3): <http://localhost:9001>
    - login: `siloadmin`
    - password: `S3User.Silo`

Остановить и удалить контейнеры:

```bash
docker compose down
```

Удалить вместе с данными бакета:

```bash
docker compose down -v
```

---

## Переменные окружения

Все параметры задаются в `docker-compose.yml` в блоке `environment`
сервиса `app`:

| Переменная      | Назначение                      | Пример            |
|-----------------|---------------------------------|-------------------|
| `RATE_LIMIT`    | Лимит запросов в секунду        | `1000000` / `1000`|
| `RATE_BURST`    | Размер burst для лимитера       | `100`             |
| `S3_ENDPOINT`   | Адрес S3-совместимого хранилища | `silo:9000`       |
| `S3_ACCESS_KEY` | Access key                      | `siloadmin`       |
| `S3_SECRET_KEY` | Secret key                      | `S3User.Silo`     |
| `S3_BUCKET`     | Имя бакета для журнала операций | `audit-log`       |

Если `S3_*` не заданы, S3-интеграция отключается, сервис продолжает
работать (полезно для локальной отладки). Если не заданы `RATE_LIMIT`
или `RATE_BURST`, сервис **не стартует** — это осознанное решение,
чтобы нельзя было случайно запустить без контроля нагрузки.

---

## CRUD-запросы

### Создать пользователя (POST)

```bash
curl -i -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com"}'
```

Ожидаемый ответ: `201 Created`, тело:

```json
{"id":1,"name":"Alice","email":"alice@example.com"}
```

### Получить всех пользователей (GET)

```bash
curl -i http://localhost:8080/api/users
```

### Получить одного пользователя (GET)

```bash
curl -i http://localhost:8080/api/users/1
```

### Обновить пользователя (PUT)

```bash
curl -i -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","email":"alice.new@example.com"}'
```

### Удалить пользователя (DELETE)

```bash
curl -i -X DELETE http://localhost:8080/api/users/1
```

Ожидаемый ответ: `204 No Content`.

### Ошибки

```bash
# Некорректный id
curl -i http://localhost:8080/api/users/abc

# Несуществующий пользователь
curl -i http://localhost:8080/api/users/9999

# Невалидный email
curl -i -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob","email":"not-an-email"}'
```

---

## Метрики Prometheus

```bash
curl http://localhost:8080/metrics
```

Ключевые метрики:

```text
http_requests_total{method="GET",endpoint="/api/users",status="200"}  ...
http_requests_total{method="GET",endpoint="/api/users",status="429"}  ...
http_request_duration_seconds_bucket{method="GET",endpoint="/api/users",le="0.01"}  ...
```

Проверить наличие 429 после второго теста:

```bash
curl -s http://localhost:8080/metrics | grep 'status="429"'
```

---

## Нагрузочное тестирование

Нагрузочные тесты выполняются в **два прогона**. В обоих прогонах
`RATE_BURST` остаётся `100`, меняется только `RATE_LIMIT`.

```bash
docker compose up -d app
```

### Тест 1 — производительность

В `docker-compose.yml`:

```yaml
environment:
  RATE_LIMIT: "1000000"
  RATE_BURST: "100"
```

Перезапуск и тест:

```bash
docker compose up -d app
wrk -t2 -c20 -d30s http://localhost:8080/api/users
```

**Требования к результату:**

- `Requests/sec` > **1000**
- `Latency Avg` < **10 ms**
- в выводе `wrk` **нет** строк `Socket errors` и `Non-2xx`

Пример вывода:

```text
Running 30s test @ http://app:8080/api/users
  2 threads and 20 connections
  Thread Stats   Avg      Stdev     Max   +/- Stdev
    Latency    88.13us  169.77us  15.44ms   94.17%
    Req/Sec   137.54k    10.61k  155.54k    79.00%
  8210091 requests in 30.00s, 861.27MB read
Requests/sec: 273667.07
Transfer/sec:     28.71MB
```

### Тест 2 — срабатывание лимитера

В `docker-compose.yml`:

```yaml
environment:
  RATE_LIMIT: "1000"
  RATE_BURST: "100"
```

Перезапуск и тест:

```bash
docker compose up -d app
wrk -t2 -c20 -d10s http://localhost:8080/api/users
```

**Требования к результату:**

- в выводе `wrk` присутствует строка `Non-2xx or 3xx responses`
- в `/metrics` присутствует `http_requests_total{...,status="429"}`

Пример вывода:

```text
Running 30s test @ http://app:8080/api/users
  2 threads and 20 connections
  Thread Stats   Avg      Stdev     Max   +/- Stdev
    Latency    96.94us  119.61us   4.23ms   88.91%
    Req/Sec   120.40k     9.30k  136.27k    73.00%
  2394588 requests in 10.00s, 417.21MB read
  Non-2xx or 3xx responses: 2384488
Requests/sec: 239462.85
Transfer/sec:     41.72MB
```

Проверка метрики:

```bash
curl -s http://localhost:8080/metrics | grep 'status="429"'
```

Пример ожидаемой строки:

```text
http_requests_total{endpoint="/api/users",method="GET",status="429"} 2384488
```

---

## S3 audit log

При успешных `POST`, `PUT` и `DELETE` сервис **асинхронно** (в горутине)
пишет JSON-объект в бакет `audit-log`. Пользователи в S3 не хранятся —
только записи аудита.

Структура объекта:

```json
{
  "action": "CREATE",
  "user_id": 1,
  "timestamp": "2026-12-02T10:00:00Z",
  "source": "user-service"
}
```

Имена объектов:

```text
audit/CREATE/1_1764758400123456789.json
audit/UPDATE/1_1764758460987654321.json
audit/DELETE/1_1764758520111222333.json
```

Проверить содержимое бакета через CLI внутри контейнера:

```bash
docker compose exec silo ls -R /data/audit-log
```

Или открыть консоль Silo: <http://localhost:9001> -> Buckets -> `audit-log`.

Проверить через `mc` (MinIO Client):

```bash
mc alias set local http://localhost:9000 siloadmin S3User.Silo
mc ls --recursive local/audit-log
mc cat local/audit-log/audit/CREATE/<имя_объекта>.json
```