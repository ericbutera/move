import Link from "next/link";
import type { components } from "@/lib/openapi";
import { workflowHref } from "@/lib/workflowRuns";
import ApiErrorMessage from "../ui/ApiErrorMessage";

export default function SegmentRegenerationStatus({
  data,
  error,
}: {
  data?: components["schemas"]["AdminSegmentRegenerateResult"];
  error: unknown;
}) {
  return (
    <>
      {error != null && <ApiErrorMessage error={error} />}
      {data && (
        <p role="status">
          Queued effort regeneration for {data.segment_count} segments.{" "}
          <Link href={workflowHref(data.task)} className="link">
            View task
          </Link>
        </p>
      )}
    </>
  );
}
