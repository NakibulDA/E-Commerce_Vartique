# Production deployment

## 1. Server
Any Linux host with Docker Engine and the Compose plugin (2 GB RAM is enough to start). Point a domain
(e.g. `shop.vartiqueworld.com`) at it and put HTTPS in front of the `web` container, for example with Caddy:

```
shop.vartiqueworld.com {
  reverse_proxy localhost:8000
}
```

## 2. Configuration
```bash
git clone https://github.com/NakibulDA/E-Commerce_Vartique.git && cd E-Commerce_Vartique
cp .env.example .env
```
Set at least:
- `APP_ENV=production`
- `POSTGRES_PASSWORD` – long random value
- `JWT_SECRET` – `openssl rand -hex 32` (the API refuses to start in production without 32+ characters)
- `ADMIN_EMAIL` / `ADMIN_PASSWORD` – first admin, created on first start; remove the password from `.env` afterwards
- Stripe: `STRIPE_SECRET_KEY`, `STRIPE_PUBLISHABLE_KEY`, `STRIPE_WEBHOOK_SECRET`. Without them online card payment is
  disabled in production and customers can choose pay at pickup.

## 3. Start
```bash
docker compose up -d --build
docker compose run --rm api seed -seeds /app/seeds   # first time only: product catalogue
docker compose ps && curl -fsS https://shop.vartiqueworld.com/healthz
```
Migrations run automatically on API start (`AUTO_MIGRATE=true`). To run them manually:
`docker compose run --rm api migrate` (and `rollback` to revert the latest one).

## 4. Stripe webhook
In the Stripe dashboard add an endpoint `https://shop.vartiqueworld.com/api/v1/payments/webhook/stripe` for the events
`payment_intent.succeeded` and `payment_intent.payment_failed`, then copy its signing secret into `STRIPE_WEBHOOK_SECRET`.
Unpaid card orders release their reserved stock after 30 minutes.

## 5. After the first sign-in
1. Admin → Products: replace the demo purchase prices (seeded at 50% of list) with real costs so profit reports are accurate.
2. Admin → Inventory: receive real stock counts (the seed sets demo quantities).
3. Admin → Settings: check store details, delivery minimum, tax rate (Virginia 6%), daily sales target.
4. Admin → Users: create manager accounts. Admin → Permissions: choose what managers can do.

## 6. Backups and updates
```bash
# nightly backup (cron)
docker compose exec -T db pg_dump -U vartique vartique | gzip > /backups/vartique-$(date +%F).sql.gz
# restore
gunzip -c backup.sql.gz | docker compose exec -T db psql -U vartique vartique
# update
git pull && docker compose up -d --build
```
Product images uploaded from the dashboard live in the `uploads` volume; include it in backups.

## Notes
- Rate limiting and the permission cache are per API instance. Run one API container, or add a shared limiter before scaling out.
- `go.sum` is generated during the Docker build if missing; commit it after the first successful build for fully reproducible builds.
