"use client";
import { selectedEffortLayer } from "./selectedEffortLayer";
import { useActivityMapVisibility } from "./useActivityMapVisibility";
import { useState } from "react";
import { useSearchParams } from "next/navigation";
import { useActivityEffort } from "./useActivityEffort";
import { useActivityMapSelection } from "./useActivityMapSelection";
import type { MapBasemap } from "./mapBasemap";
import type { components } from "./openapi";
import type { OverlayState } from "./activityMapOverlays";
export function useActivityMapWorkspace(
  data: components["schemas"]["ActivityMap"],
  activityID: string,
) {
  const effort = useActivityEffort(activityID);
  const selection = useActivityMapSelection(),
    params = useSearchParams();
  const [basemap, setBasemap] = useState<MapBasemap>("default");
  const { visible, setVisible } = useActivityMapVisibility(selection.climbs);
  const [hovered, hover] = useState<string | null>(null);
  const layers: OverlayState[] = (["segments", "climbs"] as const).map(
    (kind) => ({
      kind,
      layer:
        kind === "segments"
          ? selectedEffortLayer(data.segments, effort, params.get("segment"))
          : data[kind],
      selected: selection[kind],
      visible: visible[kind],
      hovered,
    }),
  );
  return {
    effort,
    selection,
    visible,
    setVisible,
    basemap,
    setBasemap,
    layers,
    hover,
  };
}
