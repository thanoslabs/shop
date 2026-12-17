---
title: Optional 3D viewing
tags:
  - catalog
  - 3d
date: 2026-12-16
---

# Optional 3D viewing

A product can use a normal image, an optional 3D model, or both. In the owner desk, add a secure HTTPS URL ending in `.glb` or `.gltf`. The image remains the poster and fallback. Visitors open the 3D view on demand and can rotate the model.

This viewer displays a model that already exists. It does not turn a single product photo into an accurate 3D object. Model creation from images is a separate workflow and should be treated as an approximation unless a reliable source model is available.

The viewer script is loaded only when a visitor opens a model. By default it uses Google's hosted `model-viewer` 4.4.0. To keep the viewer script within your own deployment, download the pinned `model-viewer.min.js` distribution to your static assets and set `MODEL_VIEWER_URL=/static/model-viewer.min.js`. Product photos still work if the viewer cannot load.
