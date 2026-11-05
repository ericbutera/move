import { Marker, type Map } from "maplibre-gl";
import { liveRows, type Attempt } from "./segmentDetail";
export function createRaceMarkers(map: Map, efforts: Attempt[]) {
  return liveRows(efforts, 0).map((row, index) => {
    const element = document.createElement("span");
    element.textContent = String(index + 1);
    element.className =
      "grid size-8 place-items-center rounded-full border-2 border-white font-bold text-white shadow-lg";
    element.style.background = row.color;
    element.setAttribute("aria-label", row.effort.title);
    const point = row.point;
    element.hidden = point === null;
    return new Marker({ element })
      .setLngLat([point?.longitude ?? 0, point?.latitude ?? 0])
      .addTo(map);
  });
}
export function updateRaceMarkers(
  markers: Marker[],
  rows: ReturnType<typeof liveRows>,
) {
  rows.forEach((row, index) => {
    const marker = markers[index];
    if (!marker) return;
    marker.getElement().hidden = row.point === null;
    marker.getElement().style.zIndex = row.isLeader
      ? String(rows.length + 1)
      : row.markerLabel;
    if (row.point) marker.setLngLat([row.point.longitude, row.point.latitude]);
  });
}
