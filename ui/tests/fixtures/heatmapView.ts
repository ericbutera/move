import { vi } from "vitest";
import type { Map } from "maplibre-gl";
import { createHeatmapView } from "@/lib/heatmapView";
export function heatmapViewFixture() {
  vi.stubGlobal("window", new EventTarget());
  const map = {
    on: vi.fn(),
    once: vi.fn(),
    off: vi.fn(),
    fitBounds: vi.fn(),
    jumpTo: vi.fn(),
  };
  const error = vi.fn();
  return { map, error, view: createHeatmapView(map as unknown as Map, error) };
}
