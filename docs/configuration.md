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
| `DATA_DIR` | Persistent catalog directory (default `./data`) |
| `STORE_NAME` | Initial store name |
| `STORE_TAGLINE` | Initial welcome line |
| `CURRENCY` | Three-letter currency code |
| `ADMIN_PASSWORD` | Password for the owner editing area |
| `SESSION_SECRET` | Long random value used to sign persistent sessions |
| `STORE_PASSWORD` | Optional password gate for visitors |

The owner editing area is available at `/admin`. Product and banner changes are saved to `catalog.json` inside `DATA_DIR`.

Set `STORE_PASSWORD` to require a visitor password. Leave it blank to keep the storefront publicly viewable. Store and admin sessions are separate.

## Offer notifications

Configure at least one delivery destination before enabling cart submissions:

- **Discord:** set `DISCORD_WEBHOOK_URL` to a private channel webhook.
- **Email:** set `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM`, and `OWNER_EMAIL`. Set `SMTP_USERNAME` and `SMTP_PASSWORD` if the relay requires authentication.

Keep the `.env` file and Kubernetes Secret out of source control.
