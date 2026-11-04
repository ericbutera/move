import type { components } from "@/lib/openapi";

type Status = components["schemas"]["ArchiveStatus"]["status"];

type Props = { status: Status };

export default function ArchiveRecoveryGuidance({ status }: Props) {
  if (status === "running") return null;
  const interrupted = status === "failed" || status === "cancelled";
  return (
    <div className="flex flex-col gap-2 text-sm">
      {interrupted && (
        <p>
          Fitness and achievements may be incomplete until the import finishes.
        </p>
      )}
      {status === "cancelled" && (
        <p>
          A stopped import has no complete file count. Already saved activities
          remain available.
        </p>
      )}
      {status === "retained" && (
        <p>
          Previous run details are no longer available; your original ZIP is
          still retained.
        </p>
      )}
      <p>
        Rerun the retained ZIP to retry its entries. Already saved activities
        are reused. Fitness and achievements update once after the batch
        settles.
      </p>
      <p>
        To recalculate a saved activity from its original file, use its activity
        detail page.
      </p>
    </div>
  );
}
