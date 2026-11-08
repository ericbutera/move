"use client";
import ActivitySportFilter from "../activities/ActivitySportFilter";
import HeatmapDatePresets from "./HeatmapDatePresets";
import DateRangeFields from "../ui/DateRangeFields";
import type { useHeatmapFilters } from "@/lib/useHeatmapFilters";
export default function HeatmapFilters({
  state,
}: {
  state: ReturnType<typeof useHeatmapFilters>;
}) {
  return (
    <details name="heatmap-menu" className="dropdown dropdown-end">
      <summary className="btn btn-sm btn-ghost">Filters</summary>
      <div className="dropdown-content z-30 mt-2 max-h-[65dvh] w-[min(90vw,42rem)] overflow-y-auto rounded-box border border-base-300 bg-base-100 p-4 shadow-xl">
        <div className="flex flex-wrap items-end gap-3">
          <ActivitySportFilter
            value={state.filters.sport}
            onChange={(value) => state.set("sport", value)}
            allowAll
          />
          <DateRangeFields
            from={state.filters.from}
            to={state.filters.to}
            change={state.set}
          />
        </div>
        <HeatmapDatePresets change={state.update} />
      </div>
    </details>
  );
}
