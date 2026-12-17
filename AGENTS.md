# Agent instructions

## Project

Wishlist Shop is a self-hosted, single-owner catalog and offer-inquiry app. It is not a payment processor or a multi-tenant hosted service.

## Stack and conventions

- Go is pinned in `.tool-versions`; use the pinned toolchain for all Go commands.
- Keep dependencies minimal and document any new dependency.
- The app is a single container and one replica per installation in the initial release.
- Persistent state and uploaded images live under `DATA_DIR`.
- Secrets are supplied through environment variables and must never be rendered into client assets.
- Follow Conventional Commits and the branch naming and PR requirements in `CONTRIBUTING.md`.
- Project docs live in `docs/` as Obsidian-flavoured Markdown. Do not commit generated documentation HTML.

## Application boundaries

- Each installation has one owner and one product catalog.
- Checkout submits an inquiry with item offers. It does not authorize or collect payment.
- Optional store access and admin access are separate concerns.
