# Wishlist Shop

A self-hosted, single-owner wishlist storefront with a light-blue internet-clubhouse feel. Visitors can browse your catalog, add items to a cart, suggest what they would pay, and send you an inquiry. There is no payment processing.

## Features

- Product search and category filters, desired prices, and optional banners
- Owner editing area for products, images, store copy, and categories
- Cart with a proposed price for each item
- Offer delivery through Discord, email, or both
- Optional visitor password gate and separate owner password
- Persistent JSON catalog and uploaded images
- Retro desktop windows, hand-drawn details, and small interactions
- Optional GLB/glTF viewer with a 2D image fallback

## Run with Docker Compose

1. Copy `.env.example` to `.env`.
2. Set `ADMIN_PASSWORD` and a long random `SESSION_SECRET`.
3. Configure at least one notification destination before accepting offers: Discord webhook or SMTP plus `OWNER_EMAIL`.
4. Start the app with `docker compose up --build`.
5. Open `http://localhost:8080` and visit `/admin` to add products.

Persistent catalog data and uploaded images live in the `shop-data` volume.

## Kubernetes

Create a Kubernetes Secret named `shop-secrets` with your environment settings, then apply `deploy/kubernetes.yaml`. The example uses one replica and a persistent volume claim. Configure an Ingress or Gateway in your cluster to expose the Service.

Back up the mounted `/data` directory and keep secrets and backups private.

## Configuration and 3D models

See [configuration](docs/configuration.md) for environment variables and notification setup. See [optional 3D viewing](docs/3d-viewing.md) for accepted model formats and the 2D fallback. See [the roadmap](docs/roadmap.md) for product scope.

## Local development

Install the pinned tools in `.tool-versions`, then run:

```sh
go run ./cmd/shop
```

## License

MIT
