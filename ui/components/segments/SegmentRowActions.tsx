"use client";

import { useSegmentMutations } from "@/lib/useSegmentMutations";
import type { Segment } from "@/lib/segments";

type Props = { segment: Segment; onEdit: () => void; onDeleted: () => void };

export default function SegmentRowActions(props: Props) {
  const { segment, onEdit, onDeleted } = props;
  const mutations = useSegmentMutations(segment.id);
  function remove() {
    if (
      !globalThis.confirm(
        `Delete ${segment.title}? This removes the saved segment.`,
      )
    )
      return;
    void mutations
      .deleteSegment()
      .then(onDeleted)
      .catch(() => undefined);
  }
  return (
    <>
      <div className="flex gap-2">
        <button className="btn btn-sm btn-ghost" type="button" onClick={onEdit}>
          Edit<span className="sr-only"> {segment.title}</span>
        </button>
        <button
          className="btn btn-sm btn-ghost text-error"
          type="button"
          disabled={mutations.remove.isPending}
          onClick={remove}
        >
          {mutations.remove.isPending ? "Deleting…" : "Delete"}
          <span className="sr-only"> {segment.title}</span>
        </button>
      </div>
      {mutations.remove.isError && (
        <p role="alert" className="text-error">
          Could not delete this segment. Try again.
        </p>
      )}
    </>
  );
}
