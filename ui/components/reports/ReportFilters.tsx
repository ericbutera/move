import type { ReportState } from "@/lib/useReport";
import GridFilters from "../ui/GridFilters";
import ReportRange from "./ReportRange";
import ReportSports from "./ReportSports";
import ReportOptions from "./ReportOptions";
export default function ReportFilters({ state }: { state: ReportState }) {
  return (
    <GridFilters onSearch={state.apply} onClear={state.clear} layout="columns">
      <ReportRange state={state} />
      <ReportSports state={state} />
      <ReportOptions state={state} />
    </GridFilters>
  );
}
