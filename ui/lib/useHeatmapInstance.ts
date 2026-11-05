"use client";
import { useEffect, useEffectEvent, useRef, useState } from "react";
import { useTheme } from "next-themes";
import type { Map } from "maplibre-gl";
import { createHeatmapMap } from "./heatmapMap";
import { initializeHeatmapCamera } from "./heatmapCamera";
import type { components } from "./openapi";
export function useHeatmapInstance(
  metadata: components["schemas"]["HeatmapMetadata"],
) {
  const ref = useRef<HTMLDivElement>(null);
  const [map, setMap] = useState<Map | null>(null),
    [error, setError] = useState(false);
  const { resolvedTheme = "light" } = useTheme();
  const ready = useEffectEvent((instance: Map) => {
    const detach = initializeHeatmapCamera(instance, metadata);
    instance.once("remove", detach);
    setMap(instance);
    setError(false);
  });
  useEffect(() => {
    if (!ref.current) return;
    try {
      const instance = createHeatmapMap(ref.current, resolvedTheme, () =>
        setError(true),
      );
      instance.once("load", () => ready(instance));
      instance.on("sourcedataloading", (event) => {
        if (event.sourceId === "heatmap") setError(false);
      });
      return () => instance.remove();
    } catch {
      queueMicrotask(() => setError(true));
    }
  }, [resolvedTheme]);
  return { ref, map, error, setError };
}
