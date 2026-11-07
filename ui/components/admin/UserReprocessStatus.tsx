import type { components } from "@/lib/openapi";
import UserReprocessSummary from "./UserReprocessSummary";
type Status = components["schemas"]["UserReprocessStatus"];
const labels: Record<Status["status"], string> = {
  not_found: "No retained reprocessing run was found.",
  running: "Reprocessing is running.",
  completed: "Reprocessing completed.",
  partial: "Reprocessing completed with failures.",
  failed: "Reprocessing failed.",
  cancelled: "Reprocessing was stopped.",
};
export default function UserReprocessStatus({ status }: { status: Status }) {
  return (
    <section className="flex flex-col gap-3" aria-label="Reprocessing status">
      <p role="status">{labels[status.status]}</p>
      {status.message && <p>{status.message}</p>}
      {status.status !== "not_found" && (
        <p className="break-all text-xs">Workflow: {status.workflow_id}</p>
      )}
      {status.summary && <UserReprocessSummary summary={status.summary} />}
    </section>
  );
}
