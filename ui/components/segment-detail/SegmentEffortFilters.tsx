"use client";
import { useSearchParams } from "next/navigation";
import type { EffortSort } from "@/lib/useSegmentEfforts";
import DateRangeFields from "../ui/DateRangeFields";
export default function SegmentEffortFilters({
  sort,
  navigate,
}: {
  sort: EffortSort;
  navigate: (key: string, value: string) => void;
}) {
  const params = useSearchParams();
  return (
    <div className="mb-4 flex flex-wrap items-end gap-3">
      <label className="form-control">
        Show
        <select
          className="select select-bordered"
          value={sort}
          onChange={(e) => navigate("sort", e.target.value)}
        >
          <option value="recent">Attempts</option>
          <option value="fastest">Leaderboard</option>
          <option value="awards">Achievements</option>
        </select>
      </label>
      <DateRangeFields
        from={params.get("from") ?? ""}
        to={params.get("to") ?? ""}
        change={navigate}
      />
      <span className="text-xs text-base-content/60">
        Select up to eight attempts to compare.
      </span>
    </div>
  );
}
