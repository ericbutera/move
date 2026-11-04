# Snapshot worker contract

The canonical contract is `contracts/bike/maps/v1/maps.proto`; generated Move
bindings live in `sdk/bike/maps/v1`. The `bike.maps.v1.MapService/Render` method,
existing field numbers and continuous `points` requests retain Bike wire
compatibility. Move adds explicit `parts` for disconnected routes. Requests
provide either one continuous line or separate parts, with at most 100,000
points across the request. Part boundaries are preserved in a MultiLineString.

Move owns the Go worker, credentials, image and saved cache. Its image extends
Bike's pinned Chromium/style runtime, preserving light/dark basemaps, attribution,
route styling, framing and dimensions. The runtime source was copied from Bike
at `7b871c02d2058e25508ab4e9204e7cc24cb26e84`, adapted to Move's shared tracing and
strict checks. Run `mise run maps:generate` after contract edits.
