"use client";
import { useState } from "react";
import { useConfig } from "./config-context";
import { downloadReport } from "./reportExport";
import { handleApiError } from "./apiErrors";
import type { ReportQuery } from "./reports";
export function useReportExport(filters: ReportQuery) {
  const { API_URL } = useConfig();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string>();
  async function download() {
    setPending(true);
    setError(undefined);
    try {
      await downloadReport(API_URL, filters);
    } catch (failure) {
      setError(handleApiError(failure).message);
    } finally {
      setPending(false);
    }
  }
  return { pending, error, download };
}
