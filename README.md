# ACNA Backend v1

## Quick Start

```bash
go mod tidy
go run ./cmd/server
```

## Swagger

Generate docs after API/comment changes:

```bash
go run github.com/swaggo/swag/cmd/swag@v1.16.4 init -g cmd/server/main.go -o docs --parseInternal
```

Open Swagger UI:

```text
http://localhost:9080/swagger/index.html
```

## Environment

Copy `.env.example` values into your shell environment.
If `DATABASE_URL` is set, it takes precedence over `DB_*` variables.

## API Base

`/api/v1`

## Implemented v1 modules

- `auth`: login/register/profile
- `users`: list/detail/role/status
- `notices`: list/detail/create/update/delete
- `posts`: list/detail/create/delete/like/unlike/comments
- `chains`: list/detail/create/update/delete/join/unjoin
- `market`: item list/detail/create/update/delete/favorite/unfavorite
- `services`: provider list/detail/create/update/delete

## Database

Run migration script:

```bash
psql -h localhost -U postgres -d acna_db -f migrations/001_init.sql
```

Or with DSN:

```bash
psql "$DATABASE_URL" -f migrations/001_init.sql
```
