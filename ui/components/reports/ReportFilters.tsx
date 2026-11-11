import { useId, useState } from "react";
import type { ReportState } from "@/lib/useReport";
import GridFilters from "../ui/GridFilters";
import ReportRange from "./ReportRange";
import ReportSports from "./ReportSports";
import ReportAdvancedFilters from "./ReportAdvancedFilters";
import ReportFilterToggle from "./ReportFilterToggle";
export default function ReportFilters({ state }: { state: ReportState }) {
  const [expanded, setExpanded] = useState(false);
  const id = useId();
  return (
    <GridFilters onSearch={state.apply} onClear={state.clear} layout="compact">
      <ReportRange state={state} />
      <ReportSports state={state} />
      <ReportFilterToggle
        expanded={expanded}
        id={id}
        toggle={() => setExpanded((current) => !current)}
      />
      {expanded && <ReportAdvancedFilters state={state} id={id} />}
    </GridFilters>
  );
}
