"use client";
import dynamic from "next/dynamic";
import MapBasemapControls from "../ui/MapBasemapControls";
import type { RouteGeometry } from "@/lib/routeMapGeometry";
import type { useActivityMapWorkspace } from "@/lib/useActivityMapWorkspace";
const InteractiveMap = dynamic(() => import("./ActivityInteractiveMap"), {
  ssr: false,
});
type Props = {
  route: RouteGeometry;
  title: string;
  workspace: ReturnType<typeof useActivityMapWorkspace>;
};

export default function ActivityMapCanvas({ route, title, workspace }: Props) {
  return (
    <div className="relative overflow-hidden rounded-box border border-base-300">
      <div className="absolute left-3 top-3 z-10 max-w-[calc(100%-4rem)]">
        <MapBasemapControls
          value={workspace.basemap}
          change={workspace.setBasemap}
        />
      </div>
      <InteractiveMap
        route={route}
        title={title}
        controls={{
          layers: workspace.layers,
          basemap: workspace.basemap,
          visibility: {
            ...workspace.visible,
            onChange: (kind, checked) =>
              workspace.setVisible((current) => ({
                ...current,
                [kind]: checked,
              })),
          },
          toggle: workspace.selection.toggle,
          hover: workspace.hover,
        }}
      />
    </div>
  );
}
