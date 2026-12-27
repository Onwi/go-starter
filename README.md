# go-starter

A Go backend starter using `net/http`, Ent and Postgres.

## Requirements

- Docker with Docker Compose
- Go 1.25 or newer (for the make targets)

## Run

```sh
docker compose up
```

The API is at http://localhost:8080. After changing code, run
`docker compose up --build`.

## exec into databse
`docker compose exec db psql -U app -d app`

## Make targets

| Command | What it does | Needs Docker |
|---|---|---|
| `make generate` | Generates Ent code and syncs dependencies | no |
| `make install` | Generates code and installs the `server` binary | no |
| `make build` | Builds `bin/server` | no |
| `make unit-tests` | Tests the HTTP handlers | no |
| `make integration-tests` | Tests the store against a temporary Postgres | yes |

## Try it

```sh
curl localhost:8080/healthz
curl -d '{"name":"book"}' localhost:8080/items
curl localhost:8080/items
```

## Layout

```
cmd/server/      startup and shutdown
internal/api/    HTTP handlers and unit tests
internal/store/  database queries and integration tests
ent/schema/      models (edit these, then run make generate)
```

## Make it yours

Rename the module in `go.mod` and in the imports, then replace the `Item`
placeholder in `ent/schema/`, `internal/api/` and `internal/store/`.
