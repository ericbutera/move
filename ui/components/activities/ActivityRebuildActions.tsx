"use client";
import type { ActivityRebuildControls } from "@/lib/useActivityRebuild";
export default function ActivityRebuildActions({
  processing,
}: {
  processing: ActivityRebuildControls;
}) {
  return processing.choices.map((choice) => (
    <li key={choice.label}>
      <button
        type="button"
        disabled={processing.busy}
        onClick={() => {
          void processing.queue(choice.original).catch(() => undefined);
        }}
      >
        {choice.label}
      </button>
    </li>
  ));
}
