import { shiftReportBounds } from "@/lib/reportRange";
import type { ReportState } from "@/lib/useReport";
export default function ReportPeriodNavigation({
  state,
}: {
  state: ReportState;
}) {
  function shift(direction: number) {
    state.setRange("custom");
    state.setFilters({
      ...state.filters,
      ...shiftReportBounds(
        state.filters.start_date ?? "",
        state.filters.end_date ?? "",
        direction,
      ),
    });
  }
  return (
    <div className="join shrink-0" aria-label="Move date range">
      {[-1, 1].map((direction) => (
        <button
          key={direction}
          type="button"
          aria-label={direction < 0 ? "Previous date range" : "Next date range"}
          className="btn btn-sm join-item"
          disabled={!state.filters.start_date || !state.filters.end_date}
          onClick={() => shift(direction)}
        >
          {direction < 0 ? "‹" : "›"}
        </button>
      ))}
    </div>
  );
}
