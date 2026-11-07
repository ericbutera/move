import type { components } from "@/lib/openapi";

type Props = { progress?: components["schemas"]["WorkflowProgress"] };

export default function WorkflowRunProgress({ progress }: Props) {
  if (!progress) return null;
  return (
    <div className="mt-4 rounded-lg bg-base-200 p-3 text-sm" role="status">
      <h3 className="font-semibold">
        Progress{progress.phase && `: ${progress.phase}`}
      </h3>
      <p>
        {progress.processed} processed · {progress.failed} failed ·{" "}
        {progress.skipped} skipped
      </p>
    </div>
  );
}
