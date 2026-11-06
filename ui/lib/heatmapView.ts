import type { Map, MapMovementEvent } from "maplibre-gl";
import type { components } from "./openapi";
import { fitHeatmap } from "./heatmapMapActions";
import { currentMapLocation } from "./mapLocation";
import { locateMapRegion } from "./mapRegions";
type Metadata = components["schemas"]["HeatmapMetadata"];
export type HeatmapViewAction = "full" | "region" | "location";
export type HeatmapView = ReturnType<typeof createHeatmapView>;
const LOCATION_ZOOM = 13;
const REGION_FIT_OPTIONS = { padding: 50, maxZoom: 14, duration: 0 };
async function applyView(
  map: Map,
  request: { action: HeatmapViewAction; metadata?: Metadata },
  signal: AbortSignal,
) {
  if (request.action === "full") {
    if (request.metadata) fitHeatmap(map, request.metadata);
    return;
  }
  const center = await currentMapLocation(signal);
  signal.throwIfAborted();
  if (request.action === "location") {
    map.jumpTo({ center, zoom: LOCATION_ZOOM });
    return;
  }
  const region = await locateMapRegion(center, signal);
  signal.throwIfAborted();
  const [west, south, east, north] = region.bounds;
  map.fitBounds(
    [
      [west, south],
      [east, north],
    ],
    REGION_FIT_OPTIONS,
  );
}
async function focusView(
  map: Map,
  target: { center: [number, number]; zoom: Promise<number> },
  signal: AbortSignal,
) {
  const zoom = await target.zoom;
  signal.throwIfAborted();
  map.jumpTo({ center: target.center, zoom });
}
function attachViewCancellation(
  map: Map,
  cancel: () => void,
  removed: () => void,
) {
  const moved = (event: MapMovementEvent) => {
    if (event.originalEvent) cancel();
  };
  map.on("movestart", moved);
  window.addEventListener("popstate", cancel);
  map.once("remove", () => {
    removed();
    cancel();
    map.off("movestart", moved);
    window.removeEventListener("popstate", cancel);
  });
}
// One outstanding camera request; newer actions and gestures supersede it.
export function createHeatmapView(
  map: Map,
  onError: (failed: boolean) => void,
) {
  let pending: AbortController | undefined;
  let removed = false;
  const cancel = () => pending?.abort();
  attachViewCancellation(map, cancel, () => {
    removed = true;
  });
  function run(
    operation: (signal: AbortSignal) => Promise<void>,
    silent = false,
  ) {
    if (removed) return;
    cancel();
    const controller = new AbortController();
    pending = controller;
    onError(false);
    void operation(controller.signal).catch(() => {
      if (!controller.signal.aborted && !silent) onError(true);
    });
  }
  return {
    locateInitially: () =>
      run((signal) => applyView(map, { action: "location" }, signal), true),
    request: (action: HeatmapViewAction, metadata?: Metadata) =>
      run((signal) => applyView(map, { action, metadata }, signal)),
    focus: (center: [number, number], zoom: Promise<number>) =>
      run((signal) => focusView(map, { center, zoom }, signal)),
  };
}
