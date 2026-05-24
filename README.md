# Go + Gin Starter

A minimal, high-performance Go API starter using the Gin framework. Compiles to a single static binary.

[![Deploy to PandaStack](https://dashboard.pandastack.io/deploy-button.svg)](https://dashboard.pandastack.io/deploy?repo=pandastack-io/golang-gin-starter&type=container&port=8080)

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Hello world |
| GET | `/health` | Health check |
| GET | `/api/users` | List users |

## Deploy Settings

| Setting | Value |
|---|---|
| **Type** | Container |
| **Port** | `8080` |

## Local Development

```bash
go mod tidy
go run main.go     # http://localhost:8080
```

## Stack

- [Go 1.22](https://go.dev)
- [Gin](https://gin-gonic.com) — HTTP framework
- [PandaStack](https://pandastack.io) — container hosting

## License

MIT
