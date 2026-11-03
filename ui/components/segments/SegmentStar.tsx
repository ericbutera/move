"use client";

import { useSegmentMutations } from "@/lib/useSegmentMutations";
import type { Segment } from "@/lib/segments";

type Props = { segment: Segment };

export default function SegmentStar({ segment }: Props) {
  const mutations = useSegmentMutations(segment.id);
  return (
    <div>
      <button
        type="button"
        className={`btn btn-ghost btn-sm ${segment.starred ? "text-warning" : ""}`}
        aria-label={`${segment.starred ? "Unstar" : "Star"} ${segment.title}`}
        aria-pressed={segment.starred}
        disabled={mutations.update.isPending}
        onClick={() =>
          void mutations
            .save({ starred: !segment.starred })
            .catch(() => undefined)
        }
      >
        <span aria-hidden="true">{segment.starred ? "★" : "☆"}</span>
      </button>
      {mutations.update.isError && (
        <p role="alert" className="text-error">
          Could not update this segment.
        </p>
      )}
    </div>
  );
}
