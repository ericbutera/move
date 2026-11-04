import { afterEach, expect, test, vi } from "vitest";
import type { Map, Marker } from "maplibre-gl";
import { effortAttempt } from "@/tests/fixtures/effort";
import { liveRows } from "./segmentDetail";
import { createRaceMarkers, updateRaceMarkers } from "./raceMapMarkers";

vi.mock("maplibre-gl", () => ({
  Marker: class {
    element: HTMLElement;
    setLngLat = vi.fn().mockReturnThis();
    addTo = vi.fn().mockReturnThis();
    constructor({ element }: { element: HTMLElement }) {
      this.element = element;
    }
    getElement() {
      return this.element;
    }
  },
}));
afterEach(() => vi.unstubAllGlobals());

function markersFor(effort: ReturnType<typeof effortAttempt>): Marker[] {
  vi.stubGlobal("document", {
    createElement: () => ({ style: {}, setAttribute: vi.fn() }),
  });
  return createRaceMarkers({} as Map, [effort]);
}

test("hides an empty effort and a gap, then resumes at a saved endpoint", () => {
  const effort = effortAttempt("rider");
  effort.points[1].break_before = true;
  const markers = markersFor(effort);
  expect(markers[0].getElement().hidden).toBe(false);
  updateRaceMarkers(markers, liveRows([effort], 2.5));
  expect(markers[0].getElement().hidden).toBe(true);
  updateRaceMarkers(markers, liveRows([effort], 5));
  expect(markers[0].getElement().hidden).toBe(false);
  expect(markers[0].setLngLat).toHaveBeenLastCalledWith([-82.5, 40]);
  effort.points = [];
  expect(markersFor(effort)[0].getElement().hidden).toBe(true);
});
