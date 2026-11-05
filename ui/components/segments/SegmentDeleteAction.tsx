"use client";
import type { Segment } from "@/lib/segments";
import type { useSegmentMutations } from "@/lib/useSegmentMutations";
type Props = {
  segment: Segment;
  mutations: ReturnType<typeof useSegmentMutations>;
  onDeleted: () => void;
};
export default function SegmentDeleteAction({
  segment,
  mutations,
  onDeleted,
}: Props) {
  return (
    <>
      {" "}
      <li>
        <button
          type="button"
          className="text-error"
          disabled={mutations.remove.isPending}
          onClick={() => removeSegment(segment, mutations, onDeleted)}
        >
          {mutations.remove.isPending ? "Deleting…" : "Delete segment"}
        </button>
      </li>
      {mutations.remove.isError && (
        <li>
          <p role="alert" className="text-error">
            Could not delete this segment. Try again.
          </p>
        </li>
      )}
    </>
  );
}

function removeSegment(
  segment: Segment,
  mutations: ReturnType<typeof useSegmentMutations>,
  onDeleted: () => void,
) {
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
