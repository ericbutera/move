import type { Progress } from "@/lib/bulk/api";
import type { useJob } from "@/lib/bulk/useJob";

export type Props = {
  job: Progress;
  waiting: boolean;
  action: ReturnType<typeof useJob>["action"];
};
export default function Actions({ job, action, waiting }: Props) {
  return (
    <div className="space-y-3">
      {(["failed", "uploading"].includes(job.status) || job.failed > 0) && (
        <button
          className="btn"
          disabled={action.isPending || waiting}
          onClick={() => action.mutate()}
        >
          {job.status === "uploading"
            ? "Start completed archive"
            : "Retry remaining activities"}
        </button>
      )}
      {job.status === "uploading" && (
        <p>
          If the transfer was interrupted, select the same archive on the
          bulk-import screen to resume.
        </p>
      )}
      {action.error && <p role="alert">{action.error.message}</p>}
    </div>
  );
}
