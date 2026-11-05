"use client";
import type { useSegmentComparison } from "@/lib/useSegmentComparison";
import { useRaceViewer } from "@/lib/useRaceViewer";
import RaceViewerMap from "./RaceViewerMap";
import RaceHeader from "./RaceHeader";
import RacePlaybackPanel from "./RacePlaybackPanel";
type Props = { id: string; workspace: ReturnType<typeof useSegmentComparison> };
export default function RacePlaybackWorkspace({ id, workspace }: Props) {
  const { efforts, points, selection, title } = workspace;
  const viewer = useRaceViewer(efforts);
  const href = "/segments/" + id + "?efforts=" + selection.selected.join(",");
  return (
    <section className="relative h-dvh overflow-hidden bg-base-200 text-base-content">
      <RaceViewerMap
        points={points}
        efforts={efforts}
        rows={viewer.rows}
        follow={viewer.follow}
        basemap={viewer.basemap}
        className="race-viewer-map h-full"
      />
      <div className="pointer-events-none absolute inset-0">
        <RaceHeader
          href={href}
          title={title}
          basemap={viewer.basemap}
          change={viewer.setBasemap}
        />
        <RacePlaybackPanel viewer={viewer} remove={selection.toggle} />
      </div>
    </section>
  );
}
