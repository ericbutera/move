import type { ReactNode } from "react";
import { analysisCompleted, type AnalysisStatus } from "@/lib/activityAnalysis";
import ActivityEmptyState from "./ActivityEmptyState";

export default function ActivityOutputStatus({
  status,
  label,
  error,
  children,
}: {
  status: AnalysisStatus;
  label: string;
  error?: string;
  children?: ReactNode;
}) {
  if (analysisCompleted(status)) return children;
  const message = outputMessage(status, label, error);
  return (
    <ActivityEmptyState>
      <span role={status === "failed" ? "alert" : "status"}>{message}</span>
    </ActivityEmptyState>
  );
}

function outputMessage(status: AnalysisStatus, label: string, error?: string) {
  if (status === "pending") return `Preparing ${label.toLowerCase()}…`;
  if (status === "failed")
    return (
      error ?? `${label} could not be completed. Rebuild analysis to try again.`
    );
  return `${label} is unavailable.`;
}
