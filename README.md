# Vartique World – Full-Stack E-Commerce Platform

Online store and back office for **Vartique World**, Springfield Town Center (upper level), Springfield, VA:
original Dubai perfumes, value perfumes (3 for $24) and Virginia / Washington D.C. souvenirs.

The original single-page storefront design is preserved exactly (see `legacy/index.html` and `docs/AUDIT.md`);
it now runs as a React app backed by a Go API and PostgreSQL, with separate Admin, Manager and Customer experiences.

| Layer | Technology |
|---|---|
| Frontend | React 18, Vite, React Router, Zustand, Axios, the original CSS (`frontend/src/styles/storefront.css`) |
| Backend | Go, Gin, GORM, JWT (access + rotating refresh tokens), bcrypt, permission-based RBAC |
| Database | PostgreSQL 16, versioned SQL migrations, seed data |
| Payments | Stripe PaymentIntents + signed webhooks (test-mode simulator when no keys are set) |
| Ops | Docker, Docker Compose, GitHub Actions CI, OpenAPI/Swagger docs |

## Features

**Customers (storefront):** the original shop (deals carousel, quad cards, filters, sort, product pages, multilingual chat in EN/ES/BN/AR),
accounts, wish list, saved addresses, cart with the store's promotions (20% off Dubai perfumes, magnets Buy 5 Get 1 Free,
value perfumes 1/$9.99 · 2/$18 · 3/$24), 6% Virginia sales tax, checkout (store pickup or free local delivery over $50),
online card payment or pay at pickup, order confirmation, tracking (also for guests), order history and support messages.

**Managers:** dashboard (today's sales vs target, best sellers, low stock), product operations, receive/adjust/damage stock,
stock history, order processing (preparing → ready / out for delivery → completed), in-store payments, point-of-sale
sales recording, daily sales, customer profiles and history, support inbox, operational reports.
Admins decide which of these a manager may use.

**Admins:** everything above plus revenue/profit/inventory valuation, user management (create, edit, roles, activate,
reset passwords), manager permissions, product prices and costs, refunds, financial reports (P&L, product profitability,
sales by category, sales tax, expenses) with CSV/Excel export, store/tax/shipping/payment settings and an audit log.

## Project structure

```
frontend/            React + Vite app (storefront, /account, /checkout, /admin, /manager)
  src/components/store   original storefront sections as components
  src/pages/customer     login, account, checkout, order tracking
  src/pages/manager      dashboard modules shared by managers and admins (permission gated)
  src/pages/admin        admin-only modules: users, permissions, settings, audit log
  public/img/            studio product photos
backend/             Go API
  cmd/api/               entry point (serve | migrate | rollback | seed | seed-demo)
  internal/              auth, users, roles, products, inventory, orders, customers, payments, sales, reports, settings, middleware, database, pricing
  migrations/            SQL migrations (embedded into the binary)
  docs/openapi.yaml      API reference (Swagger UI at /swagger)
database/
  schema.sql             consolidated schema (for reference)
  seeds/                 catalogue seed generated from the storefront data
legacy/index.html    the original website, kept unchanged as the design reference
docs/                AUDIT.md (phase 1), DEPLOYMENT.md
```

## Quick start with Docker

```bash
cp .env.example .env          # set POSTGRES_PASSWORD, JWT_SECRET, ADMIN_EMAIL, ADMIN_PASSWORD
docker compose up -d --build
docker compose run --rm api seed -seeds /app/seeds     # loads the 163-product catalogue once
open http://localhost:8000                               # storefront; sign in at /login with ADMIN_EMAIL
```

Optional demo accounts for testing (refused when `APP_ENV=production`):

```bash
docker compose run --rm -e APP_ENV=development -e DEMO_PASSWORD='choose-a-password' api seed-demo -seeds /app/seeds
# admin@vartiqueworld.test, manager@vartiqueworld.test, customer@vartiqueworld.test
```

## Local development (without Docker)

Requirements: Go 1.23+, Node 22+, PostgreSQL 16.

```bash
createdb vartique
cd backend
export DATABASE_URL="postgres://localhost:5432/vartique?sslmode=disable"
go mod tidy                        # first run: downloads modules and writes go.sum
go run ./cmd/api seed -seeds ../database/seeds
DEMO_PASSWORD='DemoPass#2026' go run ./cmd/api seed-demo -seeds ../database/seeds
go run ./cmd/api                   # API on :8080 (applies migrations on start)

cd ../frontend
npm install
npm run dev                        # http://localhost:5173, proxies /api to :8080
```

The storefront also works without the API: it falls back to the bundled catalogue and the original "copy your order" checkout.

## Tests

```bash
cd backend && TEST_DATABASE_URL="postgres://localhost:5432/vartique_test?sslmode=disable" go test ./...
cd frontend && npm test
```

Covered: pricing rules, JWT/bcrypt, Stripe signature verification, RBAC (anonymous, customer, manager, admin and
live permission changes), refresh-token rotation and reuse detection, checkout totals, idempotent order submission,
concurrent checkouts that cannot oversell, cancellation restock, partial/full refunds with audit logging, delivery minimum.
CI runs everything on each push (`.github/workflows/ci.yml`).

## API

Base path `/api/v1`. Swagger UI: `http://localhost:8080/swagger` (or `/swagger` behind the web container).
Responses: `{"data": …, "meta": {"page","per_page","total"}}`; errors: `{"error": {"code","message","details"}}`.

## Security notes

- Every permission is enforced in Go middleware; the React route guards are only for navigation.
- Passwords use bcrypt (cost 12). Access tokens last 15 minutes; refresh tokens are stored hashed, rotate on use and
  a replayed token revokes all of that user's sessions.
- Card data never reaches the server (Stripe Payment Element); only PaymentIntent ids are stored.
- Secrets come from environment variables only; the settings API refuses to store payment keys.
- Sensitive actions (sign-ins, price changes, refunds, stock adjustments, user/role/settings changes, exports) are written to `audit_logs`.

See [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) for production deployment.

Contact: info@vartiqueworld.com · (240) 992-9502
