---
title: Configuration
tags:
  - self-hosting
  - configuration
date: 2026-12-16
---

# Configuration

Wishlist Shop reads settings from environment variables. Docker Compose loads them from `.env`; Kubernetes loads them from the `shop-secrets` Secret.

| Variable | Purpose |
| --- | --- |
| `PORT` | HTTP listen port (default `8080`) |
| `DATA_DIR` | Persistent catalog and image directory (default `./data`) |
| `STORE_NAME` | Initial store name |
| `STORE_TAGLINE` | Initial welcome line |
| `CURRENCY` | Three-letter currency code |
| `ADMIN_PASSWORD` | Password for the owner editing area |
| `STORE_PASSWORD` | Optional password gate for visitors |
| `SESSION_SECRET` | Long random value used to sign persistent sessions |
| `MODEL_VIEWER_URL` | Optional local path or URL for the pinned model viewer script |

The owner editing area is available at `/admin`. Product, category, banner, and store-copy changes are saved to `catalog.json` inside `DATA_DIR`. Product images may be uploaded (JPEG, PNG, WebP, or GIF; up to 5 MB each) or referenced by URL. Uploads are stored under `DATA_DIR/uploads`.

Set `STORE_PASSWORD` to require a visitor password. Leave it blank to keep the storefront publicly viewable. Store and admin sessions are separate. Use a long random `SESSION_SECRET` so sessions remain valid after restarts.

## Offer notifications

Configure at least one delivery destination before accepting offers:

- **Discord:** set `DISCORD_WEBHOOK_URL` to a private channel webhook.
- **Email:** set `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM`, and `OWNER_EMAIL`. Set `SMTP_USERNAME` and `SMTP_PASSWORD` if the relay requires authentication.

Offer submissions include the visitor’s name and contact, note, cart items, desired prices, and proposed prices. Configure a notification destination before sharing the store.

Keep the `.env` file and Kubernetes Secret out of source control. Back up `DATA_DIR`.
