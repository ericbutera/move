"use client";

import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faStar } from "@fortawesome/free-solid-svg-icons";
import { useSegmentMutations } from "@/lib/useSegmentMutations";
import type { Segment } from "@/lib/segments";

type Props = { segment: Pick<Segment, "id" | "title" | "starred"> };

export default function SegmentStar({ segment }: Props) {
  const mutations = useSegmentMutations(segment.id);
  return (
    <div>
      <button
        type="button"
        className={`btn btn-ghost btn-xs btn-square ${segment.starred ? "text-warning" : "text-base-content/45"}`}
        aria-label={`${segment.starred ? "Unstar" : "Star"} ${segment.title}`}
        aria-pressed={segment.starred}
        disabled={mutations.update.isPending}
        onClick={() =>
          void mutations
            .save({ starred: !segment.starred })
            .catch(() => undefined)
        }
      >
        <FontAwesomeIcon
          icon={faStar}
          className="h-3.5 w-3.5"
          aria-hidden="true"
        />
      </button>
      {mutations.update.isError && (
        <p role="alert" className="text-error">
          Could not update this segment.
        </p>
      )}
    </div>
  );
}
