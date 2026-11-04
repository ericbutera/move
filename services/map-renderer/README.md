# Move snapshot worker

The worker in `workers/maps` reuses Bike's Go/Chromium snapshot design. It renders both light/dark basemaps and keeps disconnected route parts separate. The pinned Bike image supplies Chromium, MapLibre assets, fonts and styles; `Dockerfile.maps` replaces the executable and page with Move's multipart-capable implementation.

`mise run maps:prepare` inside the development tools container starts the existing bounded Move BuildKit builder and loads `move-map-renderer:local`. Compose's app profile runs it automatically, and the import worker waits for its health check. `MAP_RENDERER_IMAGE` selects another compatible immutable release image. The local build pulls Bike's pinned runtime through the shared registry's LAN NodePort.

Release publication writes a fourth image/metadata file (`maps.json`) to `${API_IMAGE_REPOSITORY}-maps`; the deployment runner receives its exact digest as `MOVE_RELEASE_MAP_IMAGE`. No provider credentials or public renderer ingress are introduced. API requests continue to read saved images. Use the Heatmap page's rebuild to produce previews for existing activities after upgrading.
