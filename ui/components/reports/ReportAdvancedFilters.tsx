import type { ReportState } from "@/lib/useReport";
import ReportDateFields from "./ReportDateFields";
import ReportOptions from "./ReportOptions";
export default function ReportAdvancedFilters({
  state,
  id,
}: {
  state: ReportState;
  id: string;
}) {
  return (
    <fieldset
      id={id}
      aria-label="Advanced report filters"
      className="col-span-full grid min-w-0 grid-cols-1 gap-x-4 gap-y-3 border-t border-base-300 pt-3 sm:grid-cols-2"
    >
      <legend className="sr-only">Advanced report filters</legend>
      <ReportDateFields state={state} />
      <ReportOptions state={state} />
    </fieldset>
  );
}
