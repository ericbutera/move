"use client";
import { useUnitSystem } from "@/lib/unitPreferences";
import { useReport } from "@/lib/useReport";
import type { ReportDefinition } from "@/lib/reports";
import ApiErrorMessage from "../ui/ApiErrorMessage";
import AppCard from "../ui/AppCard";
import ReportsNav from "./ReportsNav";
import ReportFilters from "./ReportFilters";
import ReportHeader from "./ReportHeader";
import ReportResults from "./ReportResults";
export default function ReportPage({
  definition,
}: {
  definition: ReportDefinition;
}) {
  const state = useReport(definition);
  const units = useUnitSystem();
  const query = state.query;
  return (
    <div className="flex flex-col gap-6 lg:flex-row">
      <ReportsNav selected={definition.id} />
      <AppCard className="min-w-0 flex-1" bodyClassName="gap-6">
        <ReportHeader
          definition={definition}
          filters={state.applied}
          disabled={!query.data || query.isFetching || query.isError}
        />
        <ReportFilters state={state} />
        {query.isFetching && <p role="status">Updating report…</p>}
        {query.isError && (
          <div role="alert">
            <ApiErrorMessage error={query.error} />
          </div>
        )}
        {!query.isError && query.data && (
          <ReportResults
            data={query.data}
            definition={definition}
            units={units}
            onPageChange={state.setPage}
          />
        )}
      </AppCard>
    </div>
  );
}
