"use client";
import ActionMenu from "../ui/ActionMenu";
import SegmentRebuildAction from "./SegmentRebuildAction";
import { useSegmentMutations } from "@/lib/useSegmentMutations";
import type { Segment } from "@/lib/segments";
type Props = { segment: Segment; onEdit: () => void; onDeleted: () => void };

export default function SegmentRowActions({
  segment,
  onEdit,
  onDeleted,
}: Props) {
  const mutations = useSegmentMutations(segment.id);
  return (
    <ActionMenu label={`Open actions for ${segment.title}`}>
      <SegmentRebuildAction mutations={mutations} />
      <li>
        <button type="button" onClick={onEdit}>
          Edit segment
        </button>
      </li>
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
    </ActionMenu>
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
