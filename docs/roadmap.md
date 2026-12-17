---
title: Wishlist Store Roadmap
tags:
  - project
  - roadmap
date: 2026-12-16
---

# Wishlist Store Roadmap

## Product direction

A self-hosted, single-owner wishlist storefront, distributed as a portable container. Each installation owns one catalog. Visitors can browse items, add them to a cart, propose prices, and send the owner an inquiry. The app does not collect payment.

The visual reference is the light-blue internet clubhouse: hand-drawn details, personal notes, guestbook and “now playing” accents, and retro desktop windows.

## Milestones

1. **Foundation and deployment** — establish the application stack, container build, persistent data, health endpoint, and cluster deployment example.
2. **Catalog and owner editing** — add product/category/banner editing, image support, search, category filters, desired prices, and the storefront design.
3. **Cart and offer checkout** — add per-item offer prices, cart review, visitor contact/message fields, and inquiry submission.
4. **Protection and notifications** — add optional visitor password protection, persistent secure sessions, admin access, email and Discord delivery, and basic abuse controls.
5. **Personality and polish** — refine responsive behavior, accessibility, friendly micro-interactions, and an extensible home for future easter eggs.
6. **Optional 3D exploration** — evaluate model-backed product viewing with a 2D fallback. A single product photo is not assumed to produce a faithful 3D model.

## MVP acceptance

- An owner can configure the store and maintain its catalog without editing application source.
- A visitor can find items by name or category, see desired prices, propose per-item prices, and submit a cart inquiry.
- The owner receives the submitted cart through at least one configured channel.
- Optional password protection is verified on the server; notification and session secrets remain server-side.
- Data survives application restarts on persistent storage.
- The application can be deployed as one container and documented for other self-hosters.

## Deployment and data assumptions

- One application replica per installation for the initial release.
- Persistent application data is stored under a mounted data directory.
- Store password, admin password, session signing key, and notification credentials are environment-provided secrets.
- Product image uploads are stored with application data and backed up with it.
- A future move to multiple replicas or managed database can be considered separately.

## Implementation notes

- Keep feature work in small, sequential commits on a feature branch and open a draft pull request for review.
- Keep the repository's .tool-versions as the source of truth for build tools.
- Document environment variables, backup/restore, and deployment behavior as user-facing features are added.
