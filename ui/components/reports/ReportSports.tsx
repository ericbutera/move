import { ACTIVITY_SPORT_OPTIONS } from "@/lib/activitySports";
import { sportLabel } from "@/lib/activitySummary";
import type { ReportState } from "@/lib/useReport";
export default function ReportSports({ state }: { state: ReportState }) {
  const selected = state.filters.sports ?? [];
  function toggle(sport: string) {
    const sports = selected.includes(sport)
      ? selected.filter((value) => value !== sport)
      : [...selected, sport];
    state.setFilters({ ...state.filters, sports });
  }
  return (
    <div className="fieldset min-w-0 w-full gap-1 py-0">
      <span className="fieldset-legend py-0 text-xs">Activity types</span>
      <details className="dropdown w-full">
        <summary className="btn btn-outline btn-sm w-full font-normal">
          {selected.length
            ? `${selected.length} selected`
            : "All activity types"}
        </summary>
        <fieldset className="dropdown-content fieldset z-30 max-h-80 w-64 max-w-[calc(100vw-3rem)] overflow-y-auto rounded-box border border-base-300 bg-base-100 p-3 shadow-lg">
          <legend className="sr-only">Activity types</legend>
          {ACTIVITY_SPORT_OPTIONS.map((sport) => (
            <label
              key={sport}
              className="label cursor-pointer justify-start gap-2 text-base-content"
            >
              <input
                type="checkbox"
                className="checkbox checkbox-sm"
                checked={selected.includes(sport)}
                onChange={() => toggle(sport)}
              />
              {sportLabel(sport)}
            </label>
          ))}
        </fieldset>
      </details>
    </div>
  );
}
