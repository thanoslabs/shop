# Wishlist Shop

A self-hosted wishlist storefront for sharing the things you hope to own. Visitors can browse your catalog, add items to a cart, suggest what they would pay, and send you an inquiry. There is no payment processing.

## Run with Docker Compose

1. Copy `.env.example` to `.env` and set an `ADMIN_PASSWORD` and a long random `SESSION_SECRET`.
2. Configure at least one notification destination before accepting offers: Discord webhook or SMTP plus `OWNER_EMAIL`.
3. Start the app with `docker compose up --build`.
4. Open `http://localhost:8080`. Persistent data is stored in the `shop-data` volume.

## Kubernetes

Create a Kubernetes Secret named `shop-secrets` with the settings from `.env.example`, then apply `deploy/kubernetes.yaml`. The example uses one replica and a persistent volume claim. Configure an Ingress or Gateway in your cluster to expose the Service.

Back up the mounted `/data` directory, including product image uploads. Keep the Secret and backups private.

## Configuration

See [docs/configuration.md](docs/configuration.md) for environment variables and notification setup. See [docs/roadmap.md](docs/roadmap.md) for the product plan.

## Local development

Install the pinned tools in `.tool-versions`, then run:

```sh
go run ./cmd/shop
```

## License

MIT
