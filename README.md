# WeekPilot

WeekPilot is a Go + Next.js weekly planning app. The current scaffold targets the first MVP milestone described in [docs/mvp-spec.md](docs/mvp-spec.md).

## Structure

```txt
apps/
  api/   Go API
  web/   Next.js frontend
db/
  migrations/
  queries/
```

## Environment

Copy `.env.example` to `.env` and adjust values if needed.

The default local database port is `5433` to avoid conflicts with any Postgres instance already running on `5432`.

## Local services

Fastest local boot:

```bash
make dev
```

This command will:

- start Postgres with Docker Compose
- apply DB migrations
- install web dependencies if needed
- run the Go API on `http://localhost:8080`
- run the Next app on `http://localhost:3000`

Manual flow:

Start Postgres:

```bash
docker compose up -d
```

Apply migrations:

```bash
cd apps/api
go run ./cmd/migrate up
```

Run the API:

```bash
cd apps/api
go run ./cmd/server
```

## Next steps

- add Go dependencies and run the API
- add frontend dependencies and run the web app
- add migrations, sqlc config, and the planner/store layers
