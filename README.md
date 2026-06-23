# NTX Backend Technical Test

A food delivery backend (GoFood-like) written in Go. The skeleton is already set up — your job is to implement the business logic.

---
> You are permitted to use AI (e.g., Claude, ChatGPT, DeepSeek, etc.) to complete this technical test.

---

## Stack

| | |
|---|---|
| Language | Go 1.22 |
| Database | PostgreSQL 16 |
| Cache | Redis 7 |
| Router | chi v5 |
| Auth | JWT (golang-jwt v5) |

---

## Getting Started

### 1. Prerequisites

- [Go 1.22+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/) + Docker Compose

### 2. Run

```bash
make
```

This will:
1. Copy `.env.example` → `.env` (only on first run)
2. Run `docker compose up -d` (starts PostgreSQL + Redis)
3. Start the server with `go run .`

Server runs at **`http://localhost:8080`**

```bash
make down   # stop and remove containers
```

### 3. Verify it works

```bash
curl http://localhost:8080/health
# → {"status":false,"message":"not implemented"}  (501 — expected before you implement it)
```

---

## What You Need to Do

### Required: Infrastructure

Two skeleton files are provided — `docker-compose.yml` and `Dockerfile`. Fill them in so the stack runs with `make`.

### Required: Application Code

Every handler and middleware currently returns `501 Not Implemented`. Implement the functions marked with `// TODO` in:

- `handler/auth.go`
- `handler/restaurant.go`
- `handler/order.go`
- `handler/wallet.go`
- `middleware/middleware.go`

You are free to add anything inside `internal/` (repositories, services, helpers, etc.).

### Do Not Modify

| File | Reason |
|------|--------|
| `main.go` | Server wiring is final |
| `routes/routes.go` | All routes are registered here, do not change |
| `db/migrations/001_init.sql` | Schema and seed data are final |
| `config/config.go` | Config loading is final |
| `response/response.go` | Response helpers are provided, use them |

---

## Seed Data

The migration seeds the following test accounts (password: `password123` for all):

| Email | Role |
|-------|------|
| `budi@ntx.com` | customer |
| `siti@ntx.com` | customer |
| `andi@ntx.com` | owner |
| `dewi@ntx.com` | owner |

Two restaurants, six menu items, two orders, and four wallets are also seeded.

---

## Endpoints

Each endpoint is scored independently. You do **not** have to complete every tier — pick the ones you can finish well.

### Tier Easy

Auth (register, login, logout), profile, and read-only restaurant & menu endpoints.

| Method | Endpoint |
|--------|----------|
| GET | `/health` |
| POST | `/auth/register` |
| POST | `/auth/login` |
| POST | `/auth/logout` |
| GET | `/profile` |
| PUT | `/profile` |
| GET | `/restaurants` |
| GET | `/restaurants/:id` |
| GET | `/restaurants/:id/menu` |

### Tier Medium

Owner-only CRUD for restaurants and menu items, including cache management and initial stock.

| Method | Endpoint |
|--------|----------|
| POST | `/restaurants` |
| PUT | `/restaurants/:id` |
| DELETE | `/restaurants/:id` |
| POST | `/restaurants/:id/menu` |
| PUT | `/menu/:id` |
| DELETE | `/menu/:id` |
| PUT | `/menu/:id/stock` |

### Tier Hard

End-to-end order flow: rate limiting, stock management, background worker, wallet, and payment with distributed lock.

| Method | Endpoint |
|--------|----------|
| POST | `/orders` |
| GET | `/orders` |
| GET | `/orders/:id` |
| GET | `/orders/:id/items` |
| DELETE | `/orders/:id` |
| — | `handler.StartWorker` |
| GET | `/wallet/balance` |
| POST | `/wallet/topup` |
| POST | `/payment/:order_id/pay` |

### Tier Extreme

Streaming (SSE, CSV export), file upload, and concurrent bulk updates.

| Method | Endpoint |
|--------|----------|
| GET | `/orders/:id/stream` |
| GET | `/orders/export` |
| POST | `/menu/:id/image` |
| PUT | `/restaurants/:id/menu/bulk-price` |

---

## Response Format

All endpoints must use the helpers in `response/response.go`. Do not write raw JSON manually.

```go
response.Success(w, http.StatusOK, data)          // single object
response.Paginated(w, http.StatusOK, data, meta)  // list with pagination
response.Error(w, http.StatusBadRequest, "msg")   // error
```

**Success — single object:**
```json
{"status": true, "data": {"id": "...", "name": "..."}}
```

**Success — paginated list:**
```json
{
  "status": true,
  "data": [...],
  "metadata": {"page": 1, "per_page": 10, "total": 42}
}
```

**Error:**
```json
{"status": false, "message": "insufficient balance"}
```

---


## Environment Variables

See `.env.example` for all required variables:

```
DATABASE_URL   postgres connection string
REDIS_URL      redis connection string
JWT_SECRET     secret key for signing JWTs
PORT           server port (default: 8080)
```
