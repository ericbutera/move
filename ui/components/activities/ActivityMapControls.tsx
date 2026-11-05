import type { Dispatch, SetStateAction } from "react";
import type { MapBasemap } from "@/lib/mapBasemap";
import MapBasemapControls from "../ui/MapBasemapControls";
import ActivityMapLayerToggle from "./ActivityMapLayerToggle";
type Visibility = { segments: boolean; climbs: boolean };
export default function ActivityMapControls({
  basemap,
  setBasemap,
  visible,
  setVisible,
}: {
  basemap: MapBasemap;
  setBasemap: (value: MapBasemap) => void;
  visible: Visibility;
  setVisible: Dispatch<SetStateAction<Visibility>>;
}) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-3 p-2">
      <MapBasemapControls value={basemap} change={setBasemap} />
      <div className="flex gap-3">
        {(["segments", "climbs"] as const).map((kind) => (
          <ActivityMapLayerToggle
            key={kind}
            kind={kind}
            checked={visible[kind]}
            change={(checked) =>
              setVisible((current) => ({ ...current, [kind]: checked }))
            }
          />
        ))}
      </div>
    </div>
  );
}
