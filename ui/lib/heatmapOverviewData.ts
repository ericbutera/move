import type { components } from "./openapi";
type Metadata = components["schemas"]["HeatmapMetadata"];
export type HeatmapLocations = NonNullable<Metadata["locations"]>;
const LOCAL_AREA_DIVISIONS = 4;
export function overviewPoints(locations: HeatmapLocations) {
  return {
    type: "FeatureCollection" as const,
    features: locations.map(({ longitude, latitude }) => ({
      type: "Feature" as const,
      properties: {},
      geometry: { type: "Point" as const, coordinates: [longitude, latitude] },
    })),
  };
}
// Bike starts in the quarter-degree area containing the most rides.
export function localRidingCenter(
  locations: HeatmapLocations,
): [number, number] | undefined {
  const areas = new Map<
    string,
    { count: number; longitude: number; latitude: number }
  >();
  for (const { longitude, latitude } of locations) {
    const key = [
      Math.floor(longitude * LOCAL_AREA_DIVISIONS),
      Math.floor(latitude * LOCAL_AREA_DIVISIONS),
    ].join(",");
    const area = areas.get(key) ?? { count: 0, longitude: 0, latitude: 0 };
    area.count++;
    area.longitude += longitude;
    area.latitude += latitude;
    areas.set(key, area);
  }
  let busiest:
    { count: number; longitude: number; latitude: number } | undefined;
  for (const area of areas.values())
    if (!busiest || area.count > busiest.count) busiest = area;
  return busiest
    ? [busiest.longitude / busiest.count, busiest.latitude / busiest.count]
    : undefined;
}
