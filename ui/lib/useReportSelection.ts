"use client";
import { useState } from "react";
import { reportBounds, type ReportRange } from "./reportRange";
import type { ReportDefinition, ReportQuery } from "./reports";
export function initialReportFilters(
  definition: ReportDefinition,
): ReportQuery {
  return {
    report: definition.id,
    interval: definition.id === "summary" ? "year" : "month",
    time_basis: "moving",
    timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    sports: [],
    ...reportBounds(definition.id === "summary" ? "all" : "1y"),
  };
}
export function useReportSelection(definition: ReportDefinition) {
  const [filters, setFilters] = useState(() =>
    initialReportFilters(definition),
  );
  const [applied, setApplied] = useState(filters);
  const [range, setRange] = useState<ReportRange>(
    definition.id === "summary" ? "all" : "1y",
  );
  function selectRange(value: ReportRange) {
    setRange(value);
    setFilters({
      ...filters,
      ...reportBounds(value),
      interval: value === "7" || value === "28" ? "day" : filters.interval,
    });
  }
  function reset() {
    const defaults = initialReportFilters(definition);
    setFilters(defaults);
    setApplied(defaults);
    setRange(definition.id === "summary" ? "all" : "1y");
  }
  return {
    filters,
    setFilters,
    applied,
    setApplied,
    range,
    setRange,
    selectRange,
    reset,
  };
}
