"use client";
import { runRows, type SegmentRuns } from "@/lib/activitySegments";
import ActivityRunPlot from "./ActivityRunPlot";
import ActivityRunLinks from "./ActivityRunLinks";
export default function ActivityRunChart({
  data,
  color,
  bestEffortID,
}: {
  data: SegmentRuns;
  color: string;
  bestEffortID: string | null;
}) {
  const rows = runRows(data, bestEffortID);
  return (
    <>
      <ActivityRunPlot rows={rows} color={color} />
      {data.total > data.per_page && (
        <p className="text-xs text-base-content/60">
          Showing runs {rows[0]?.run ?? 0}–{rows.at(-1)?.run ?? 0} of{" "}
          {data.total}.
        </p>
      )}
      <ActivityRunLinks rows={rows} />
    </>
  );
}
