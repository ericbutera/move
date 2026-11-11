import type { ReportState } from "@/lib/useReport";
import ActivitySportFilter from "../activities/ActivitySportFilter";

export default function ReportSports({ state }: { state: ReportState }) {
  return (
    <div className="fieldset min-w-0 w-full gap-1 py-0">
      <span className="fieldset-legend py-0 text-xs">Activity types</span>
      <ActivitySportFilter
        multiple
        value={state.filters.sports ?? []}
        onChange={(sports) => state.setFilters({ ...state.filters, sports })}
        className="w-full"
      />
    </div>
  );
}
