import {
  findMapRegion,
  type MapRegions,
  type MapRegion,
} from "./mapRegionGeometry";
const REGION_REQUEST_TIMEOUT_MS = 10_000;
let regions: MapRegions | undefined;
export async function locateMapRegion(
  position: [number, number],
  signal: AbortSignal,
): Promise<MapRegion> {
  if (!regions) {
    const response = await fetch("/map-regions.geojson.gz", {
      signal: AbortSignal.any([
        signal,
        AbortSignal.timeout(REGION_REQUEST_TIMEOUT_MS),
      ]),
    });
    if (!response.ok || !response.body)
      throw new Error("State boundaries could not load. Try again.");
    const decoded = response.body.pipeThrough(new DecompressionStream("gzip"));
    regions = (await new Response(decoded).json()) as MapRegions;
  }
  signal.throwIfAborted();
  const region = findMapRegion(regions, position);
  if (!region)
    throw new Error(
      "Could not determine your state from this location. Try again.",
    );
  return region;
}
