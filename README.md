# URL Shortener & Analytics

[![Tests](https://github.com/MehmetEminHakkoymaz/url-shortener/actions/workflows/test.yml/badge.svg)](https://github.com/MehmetEminHakkoymaz/url-shortener/actions/workflows/test.yml)

A link shortening service written in Go. It stores links in PostgreSQL, uses Redis as a cache for redirects, counts the visits of every link and exposes Prometheus metrics.

## Run it

You need Docker with Docker Compose.

```bash
git clone https://github.com/MehmetEminHakkoymaz/url-shortener.git
cd url-shortener
docker compose up -d --build --wait
```

On Windows, `run_demo.ps1` starts the services and creates a sample link.

## API

| Method | Path | Description |
|---|---|---|
| `POST` | `/shorten` | Creates a short link |
| `GET` | `/:code` | Redirects to the original address and counts the visit |
| `GET` | `/stats/:code` | Returns the original address, creation time and number of visits |
| `GET` | `/metrics` | Prometheus metrics |
| `GET` | `/health` | Health check |

```bash
curl localhost:8080/shorten -H 'Content-Type: application/json' -d '{"url":"https://example.com"}'
# {"short_url":"http://localhost:8080/4kZ9qTb"}

curl localhost:8080/stats/4kZ9qTb
# {"id":"4kZ9qTb","original_url":"https://example.com","created_at":"2026-12-15T18:30:00Z","visits":3}
```

Prometheus runs at `http://localhost:9090`. The service adds two counters to the default Go metrics: `shortener_links_created_total` and `shortener_redirects_total`.

## Settings

| Variable | Default |
|---|---|
| `BASE_URL` | `http://localhost:<PORT>`, the public address used in short links |
| `PORT` | `8080` |
| `DATABASE_URL` | PostgreSQL on `localhost:5432` |
| `REDIS_ADDR` | `localhost:6379` |

## How it works

- **Short codes** are random numbers from `crypto/rand`, written in Base62 with at most 7 characters. If a code is already in use, the service tries another one.
- **Redirects** use Redis first and PostgreSQL on a miss. If Redis is down, the service continues with PostgreSQL.
- **Visits** are saved in the background, so a redirect does not wait for the database. On shutdown the service saves the pending visits before it exits.
- **302 instead of 301:** browsers cache permanent redirects, so later visits would not reach the service and would not be counted.
- **Only `http` and `https` addresses** of at most 2048 characters are accepted.

## Project structure

The business logic does not depend on the web framework or the databases (hexagonal architecture).

```
cmd/server/              entry point
internal/core/domain/    entities and errors
internal/core/ports/     interfaces
internal/core/services/  business logic
internal/adapters/       HTTP handlers, PostgreSQL and Redis
pkg/base62/              Base62 encoding
```

## Tests

```bash
go test ./...
```

The PostgreSQL and Redis tests run only when `TEST_DATABASE_URL` and `TEST_REDIS_ADDR` are set. GitHub Actions runs all tests on every push, then starts the full stack with Docker Compose and checks it from the outside.

## Limits

There is no user account or rate limit, and anyone who knows a short code can see its statistics. Add these before running the service on the public internet.

## License

[MIT](LICENSE)
