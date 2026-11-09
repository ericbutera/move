import type { components, paths } from "./openapi";
import type { FilterField, FilterValues } from "./listFilters";

export type WorkflowRun = components["schemas"]["WorkflowRun"];
export type WorkflowReference = components["schemas"]["WorkflowReference"];
export type WorkflowDetails = components["schemas"]["WorkflowDetails"];
export type WorkflowQuery = NonNullable<
  paths["/admin/workflows"]["get"]["parameters"]["query"]
>;

function options(values: string[]) {
  return values.map((value) => ({ value, label: value.replaceAll("_", " ") }));
}

export const workflowFilters: readonly FilterField[] = [
  {
    key: "workflow_id",
    label: "Workflow ID",
    placeholder: "Exact workflow ID",
  },
  {
    key: "category",
    label: "Category",
    options: [
      { value: "", label: "All categories" },
      { value: "bulk", label: "Bulk imports" },
      { value: "strava", label: "Strava" },
      { value: "reprocess", label: "Account reprocessing" },
      { value: "segments", label: "Segment regeneration" },
    ],
  },
  {
    key: "status",
    label: "Status",
    options: [
      { value: "", label: "All statuses" },
      ...options([
        "running",
        "completed",
        "failed",
        "canceled",
        "terminated",
        "continued_as_new",
        "timed_out",
      ]),
    ],
  },
  { key: "user_id", label: "User ID", placeholder: "User public ID" },
  {
    key: "provider",
    label: "Provider",
    options: [
      { value: "", label: "All providers" },
      ...options(["strava", "garmin"]),
    ],
  },
  { key: "started_after", label: "Started after", type: "datetime-local" },
  { key: "started_before", label: "Started before", type: "datetime-local" },
  {
    key: "include_children",
    label: "Run scope",
    options: [
      { value: "", label: "Parent imports" },
      { value: "true", label: "Include child runs" },
    ],
  },
];

function instant(value: string) {
  const date = new Date(value);
  return value && Number.isFinite(date.valueOf())
    ? date.toISOString()
    : undefined;
}

export function workflowQuery(values: FilterValues): WorkflowQuery {
  return {
    workflow_id: values.workflow_id || undefined,
    category: values.category as WorkflowQuery["category"],
    status: values.status as WorkflowQuery["status"],
    user_id: values.user_id || undefined,
    provider: values.provider as WorkflowQuery["provider"],
    started_after: instant(values.started_after),
    started_before: instant(values.started_before),
    include_children: values.include_children === "true",
  };
}

export function workflowHref(run: WorkflowReference) {
  return `/admin/workflows?${new URLSearchParams({ workflow_id: run.workflow_id, run_id: run.run_id })}`;
}

export function workflowDuration(seconds: number) {
  if (seconds < 60) return `${seconds}s`;
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m ${seconds % 60}s`;
  return `${Math.floor(seconds / 3600)}h ${Math.floor((seconds % 3600) / 60)}m`;
}
