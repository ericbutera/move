"use client";
import { useState } from "react";
import {
  applyReportPreset,
  type ReportPreset,
  type ReportRange,
} from "./reportRange";
import type { ReportDefinition, ReportQuery } from "./reports";
export function defaultReportRange(definition: ReportDefinition): ReportPreset {
  return definition.id === "summary" ? "10y" : "1y";
}
export function initialReportFilters(
  definition: ReportDefinition,
): ReportQuery {
  return applyReportPreset(
    {
      report: definition.id,
      time_basis: "moving",
      timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
      sports: [],
    },
    defaultReportRange(definition),
  );
}
export function useReportSelection(definition: ReportDefinition) {
  const [filters, setFilters] = useState(() =>
    initialReportFilters(definition),
  );
  const [applied, setApplied] = useState(filters);
  const [range, setRange] = useState<ReportRange>(
    defaultReportRange(definition),
  );
  function selectRange(value: ReportRange) {
    if (value === "custom") return;
    setRange(value);
    setFilters((current) => applyReportPreset(current, value));
  }
  function reset() {
    const defaults = initialReportFilters(definition);
    setFilters(defaults);
    setApplied(defaults);
    setRange(defaultReportRange(definition));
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
