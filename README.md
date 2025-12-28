# Playlist Service (Go + gRPC + Postgres)

Сервис управления плейлистами с хранением в **PostgreSQL** и доступом по **gRPC**.  
Поддерживает базовые операции (CRUD), работу с треками и **поиск плейлистов в Postgres**.  
Интеграции: **Auth** (проверка токена) и **Search** (опциональная валидация существования треков).

---

## ✨ Возможности

- **Плейлисты**
  - создать / получить / обновить / удалить
  - сделать публичным/приватным
- **Треки в плейлисте**
  - добавить трек (в конец или на позицию)
  - удалить трек
- **Поиск плейлистов в Postgres**
  - поиск по `title` / `description`
  - фильтры `only_public`, `owner_user_id` (только для самого владельца)
  - пагинация `limit/offset` + `next_offset`
- **gRPC tooling**
  - health-check
  - reflection (удобно для `grpcurl`)

---

## 🧰 Стек

- Go
- gRPC (+ health, reflection)
- Postgres
- goose (миграции)
- Docker Compose

---

## 🚀 Быстрый старт (Docker)

### 1) Поднять сервис и Postgres

Из корня проекта:

```powershell
docker compose -f .\infra\docker-compose.yml up --build
```

В логах должно быть примерно так:

- `Running migrations...`
- `goose: ... current version: ...`
- `playlist-service listening on :8090`

### 2) Остановить / удалить

Остановить (в окне с логами):
- `Ctrl+C`

Удалить контейнеры:
```powershell
docker compose -f .\infra\docker-compose.yml down
```

Удалить контейнеры и volume с данными БД:
```powershell
docker compose -f .\infra\docker-compose.yml down -v
```

---

## ✅ Проверка через CLI-клиент

Команды выполняются из корня проекта.

> Важно: **глобальные** флаги идут **до** `--`, а **командные** — **после** `--`.

### Health

```powershell
go run .\cmd\playlist-client health -addr localhost:8090
```

### Create playlist

```powershell
go run .\cmd\playlist-client create -addr localhost:8090 -token user-1 -- -title "Chill" -description "Lo-fi" -public
```

### Get playlist

```powershell
go run .\cmd\playlist-client get -addr localhost:8090 -token user-1 -- -id <PLAYLIST_ID>
```

### Search playlists (Postgres)

```powershell
go run .\cmd\playlist-client search -addr localhost:8090 -token user-1 -- -q "chill" -limit 20
```

---

## 🔐 Проверки прав доступа

### Чужой приватный плейлист (ожидаемо: `PermissionDenied`)

```powershell
go run .\cmd\playlist-client get -addr localhost:8090 -token user-2 -- -id <PRIVATE_PLAYLIST_ID>
```

### Фильтр owner чужого пользователя (ожидаемо: `PermissionDenied`)

```powershell
go run .\cmd\playlist-client search -addr localhost:8090 -token user-2 -- -owner user-1 -limit 5
```

### Запрос без токена (ожидаемо: `Unauthenticated`)

```powershell
go run .\cmd\playlist-client create -addr localhost:8090 -- -title "X"
```

---

## ⚙️ Конфигурация (ENV)

Сервис читает переменные окружения (см. `internal/config/config.go`).

### Основные

- `GRPC_PORT` — порт gRPC сервера (например `8090`)
- `DB_DSN` — строка подключения к Postgres

### Интеграции

- `AUTH_ADDR` — адрес Auth gRPC сервиса (если пусто — используется noop-клиент)
- `AUTH_TIMEOUT` — timeout запросов в auth
- `SEARCH_ADDR` — адрес Search gRPC сервиса (если пусто — используется noop-клиент)
- `SEARCH_TIMEOUT` — timeout запросов в search

### Валидация треков

- `VALIDATE_TRACKS` — включить проверку треков через Search
- `VALIDATE_TRACKS_STRICT` — если `true`, то ошибка при добавлении несуществующего трека

Пример переменных: `infra/.env.example`.

---

## 🗃️ Миграции

Миграции лежат в `./migrations`.

- В **docker-режиме** миграции применяются автоматически при старте контейнера `playlist-service`
  (см. `docker/entrypoint.sh`).

- Локально (если установлен goose):

```powershell
$env:DB_DSN="postgres://playlist:playlist@localhost:5433/playlist?sslmode=disable"
goose -dir migrations postgres $env:DB_DSN up
```

---

## 🧪 gRPC инструменты

Reflection включён, поэтому можно использовать `grpcurl` (если установлен):

```bash
grpcurl -plaintext localhost:8090 list
```
