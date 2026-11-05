"use client";
import { useActivityRebuild } from "@/lib/useActivityRebuild";

export default function ActivityRebuildActions({ id }: { id: string }) {
  const { rebuild, reprocess, queue, choices } = useActivityRebuild(id);
  return (
    <>
      {choices.map((choice) => (
        <li key={choice.label}>
          <button
            type="button"
            disabled={rebuild.isPending || reprocess.isPending}
            onClick={() => {
              void queue(choice.original).catch(() => undefined);
            }}
          >
            {choice.label}
          </button>
        </li>
      ))}
      {(rebuild.isError || reprocess.isError) && (
        <li>
          <p role="alert">Unable to queue processing. Please try again.</p>
        </li>
      )}
      {(rebuild.isSuccess || reprocess.isSuccess) && (
        <li>
          <p role="status">
            Processing queued. Refresh the activity after processing finishes.
          </p>
        </li>
      )}
    </>
  );
}
