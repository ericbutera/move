"use client";
import type { useSegmentEfforts } from "@/lib/useSegmentEfforts";
import DateRangeFields from "../ui/DateRangeFields";
import SegmentEffortDatePresets from "./SegmentEffortDatePresets";
const views = [
  { key: "recent", label: "Recent" },
  { key: "overall", label: "Overall" },
  { key: "fastest", label: "Personal" },
  { key: "awards", label: "Achievements" },
];

export default function SegmentEffortFilters({
  sort,
  dateRange,
  navigate,
}: Pick<
  ReturnType<typeof useSegmentEfforts>,
  "sort" | "dateRange" | "navigate"
>) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <div className="join" aria-label="Effort view">
        {views.map((view) => (
          <button
            key={view.key}
            type="button"
            aria-pressed={sort === view.key}
            className={`join-item btn btn-sm ${sort === view.key ? "btn-neutral" : "btn-ghost"}`}
            onClick={() => navigate({ sort: view.key })}
          >
            {view.label}
          </button>
        ))}
      </div>
      {sort !== "overall" && (
        <div className="flex flex-wrap items-end gap-2 text-xs text-base-content/60">
          <SegmentEffortDatePresets {...dateRange} change={navigate} />
          <DateRangeFields
            {...dateRange}
            change={(key, value) => navigate({ [key]: value })}
          />
        </div>
      )}
    </div>
  );
}
