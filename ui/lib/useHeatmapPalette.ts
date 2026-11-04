"use client";
import { useSyncExternalStore } from "react";
import {
  HEATMAP_COLOR_STORAGE_KEY,
  heatmapPalette,
  type HeatmapPaletteId,
} from "./heatmapColors";
const event = "move-heatmap-palette";
function subscribe(notify: () => void) {
  window.addEventListener("storage", notify);
  window.addEventListener(event, notify);
  return () => {
    window.removeEventListener("storage", notify);
    window.removeEventListener(event, notify);
  };
}
function snapshot() {
  try {
    return heatmapPalette(localStorage.getItem(HEATMAP_COLOR_STORAGE_KEY)).id;
  } catch {
    return "blue" as const;
  }
}
export function useHeatmapPalette() {
  const color = useSyncExternalStore(
    subscribe,
    snapshot,
    () => "blue" as const,
  );
  function setColor(value: HeatmapPaletteId) {
    try {
      localStorage.setItem(HEATMAP_COLOR_STORAGE_KEY, value);
      window.dispatchEvent(new Event(event));
    } catch {
      /* Storage can be disabled by the browser. */
    }
  }
  return { color, setColor };
}
