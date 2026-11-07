const tones: Record<string, string> = {
  running: "badge-info",
  completed: "badge-success",
  failed: "badge-error",
  timed_out: "badge-error",
  canceled: "badge-warning",
  terminated: "badge-warning",
  continued_as_new: "badge-neutral",
};

export default function WorkflowStatusBadge({ status }: { status: string }) {
  return (
    <span
      className={`badge badge-sm whitespace-nowrap ${tones[status] ?? "badge-ghost"}`}
    >
      {status.replaceAll("_", " ") || "unknown"}
    </span>
  );
}
