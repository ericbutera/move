"use client";
import { useEffect, useEffectEvent, useRef, useState } from "react";
import { useTheme } from "next-themes";
import type { Map } from "maplibre-gl";
import { createHeatmapMap } from "./heatmapMap";
import { createHeatmapView, type HeatmapView } from "./heatmapView";
import { initializeHeatmapCamera } from "./heatmapCamera";
import type { components } from "./openapi";
export function useHeatmapInstance(
  metadata: components["schemas"]["HeatmapMetadata"],
) {
  const ref = useRef<HTMLDivElement>(null);
  const [readyMap, setReadyMap] = useState<{
      map: Map;
      view: HeatmapView;
    } | null>(null),
    [error, setError] = useState(false);
  const { resolvedTheme = "light" } = useTheme();
  const ready = useEffectEvent((instance: Map, view: HeatmapView) => {
    const detach = initializeHeatmapCamera(instance, metadata, view);
    instance.once("remove", detach);
    setReadyMap({ map: instance, view });
    setError(false);
  });
  useEffect(() => {
    if (!ref.current) return;
    try {
      const instance = createHeatmapMap(ref.current, resolvedTheme, {
        onError: () => setError(true),
        locate: () => view.request("location"),
      });
      const view = createHeatmapView(instance, setError);
      instance.once("load", () => ready(instance, view));
      instance.on("sourcedataloading", (event) => {
        if (event.sourceId === "heatmap") setError(false);
      });
      return () => instance.remove();
    } catch {
      queueMicrotask(() => setError(true));
    }
  }, [resolvedTheme]);
  return { ref, map: readyMap?.map ?? null, view: readyMap?.view, error };
}
