# Snapshot worker contract

Copied unchanged from Bike's `proto/bike/maps/v1/maps.proto` and generated Go
bindings at reference commit `7b871c02d2058e25508ab4e9204e7cc24cb26e84`.
Move runs its own renderer deployment, credentials and saved image cache. The
wire namespace intentionally remains `bike.maps.v1` for artifact compatibility.
The worker accepts a continuous route; disconnected recordings retain Move's
existing separate-part route sketch until the worker supports multipart images.
