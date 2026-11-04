"use client";

import { useActivityRebuild } from "@/lib/useActivityRebuild";

type Props = { id: string };

export default function ActivityRebuildActions({ id }: Props) {
  const { rebuild, reprocess, queue, choices } = useActivityRebuild(id);
  return (
    <div className="text-sm">
      <div className="flex flex-wrap gap-2">
        {choices.map((choice) => (
          <button
            key={choice.label}
            type="button"
            className="btn btn-ghost btn-xs"
            disabled={rebuild.isPending || reprocess.isPending}
            onClick={() => {
              void queue(choice.original).catch(() => undefined);
            }}
          >
            {choice.label}
          </button>
        ))}
      </div>
      {(rebuild.isError || reprocess.isError) && (
        <p role="alert">Unable to queue processing. Please try again.</p>
      )}
      {(rebuild.isSuccess || reprocess.isSuccess) && (
        <p role="status">
          Processing queued. Refresh the activity after processing finishes.
        </p>
      )}
    </div>
  );
}
