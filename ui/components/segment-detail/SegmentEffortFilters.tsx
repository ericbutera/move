"use client";
import { useSearchParams } from "next/navigation";
import type { EffortSort } from "@/lib/useSegmentEfforts";
import DateRangeFields from "../ui/DateRangeFields";
const views = [
  { key: "recent", label: "Recent" },
  { key: "overall", label: "Overall" },
  { key: "fastest", label: "Personal" },
  { key: "awards", label: "Achievements" },
];

export default function SegmentEffortFilters({
  sort,
  navigate,
}: {
  sort: EffortSort;
  navigate: (key: string, value: string) => void;
}) {
  const params = useSearchParams();
  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <div className="join" aria-label="Effort view">
        {views.map((view) => (
          <button
            key={view.key}
            type="button"
            aria-pressed={sort === view.key}
            className={`join-item btn btn-sm ${sort === view.key ? "btn-neutral" : "btn-ghost"}`}
            onClick={() => navigate("sort", view.key)}
          >
            {view.label}
          </button>
        ))}
      </div>
      <div className="flex flex-wrap items-end gap-2 text-xs text-base-content/60">
        {sort !== "overall" && (
          <DateRangeFields
            from={params.get("from") ?? ""}
            to={params.get("to") ?? ""}
            change={navigate}
          />
        )}
      </div>
    </div>
  );
}
