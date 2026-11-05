"use client";
import type { components } from "@/lib/openapi";
import { useActivityMapWorkspace } from "@/lib/useActivityMapWorkspace";
import ActivityMapCanvas from "./ActivityMapCanvas";
import ActivityMapLegend from "./ActivityMapLegend";
import ActivityMapLayerStatus from "./ActivityMapLayerStatus";
type Props = {
  data: components["schemas"]["ActivityMap"];
  activity: { id: string; title: string };
};
export default function ActivitySelectedRouteMap({ data, activity }: Props) {
  const state = useActivityMapWorkspace(data, activity.id);
  const { selection, layers, hover } = state;
  return (
    <div id="activity-route-map">
      <ActivityMapCanvas
        route={data.route}
        title={activity.title}
        workspace={state}
      />
      {layers.map((layer) => (
        <ActivityMapLegend
          key={layer.kind}
          layer={layer}
          toggle={selection.toggle}
          hover={hover}
        />
      ))}
      {(selection.segments.length > 0 || selection.climbs.length > 0) && (
        <button className="btn btn-sm mt-3" onClick={selection.clear}>
          Clear selection
        </button>
      )}
      {state.effort.error && (
        <p role="alert">
          Selected run unavailable. The activity route remains visible.
        </p>
      )}
      <ActivityMapLayerStatus layer={data.segments} label="Segment overlays" />
      <ActivityMapLayerStatus layer={data.climbs} label="Climb overlays" />
    </div>
  );
}
