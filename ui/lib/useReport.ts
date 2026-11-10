"use client";
import { useApi } from "./useApi";
import { useListFilters } from "./useListFilters";
import { useReportSelection } from "./useReportSelection";
import type { ReportDefinition } from "./reports";
export function useReport(definition: ReportDefinition) {
  const api = useApi();
  const selection = useReportSelection(definition);
  const paging = useListFilters([]);
  const query = api.useQuery("get", "/reports", {
    params: { query: { ...selection.applied, page: paging.page } },
  });
  function apply() {
    selection.setApplied(selection.filters);
    paging.navigate(1);
  }
  function clear() {
    selection.reset();
    paging.navigate(1);
  }
  return {
    ...selection,
    apply,
    clear,
    page: paging.page,
    setPage: paging.navigate,
    query,
  };
}
export type ReportState = ReturnType<typeof useReport>;
