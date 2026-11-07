"use client";

import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faStar } from "@fortawesome/free-solid-svg-icons";
import { useSegmentStar } from "@/lib/useSegmentStar";

type Props = { segment: { id: string; title: string; starred: boolean } };

export default function SegmentStar({ segment }: Props) {
  const mutation = useSegmentStar(segment.id);
  return (
    <button
      type="button"
      className={`btn btn-ghost btn-xs btn-square shrink-0 ${segment.starred ? "text-warning" : "text-base-content/45"}`}
      aria-label={`${segment.starred ? "Unstar" : "Star"} ${segment.title}`}
      aria-pressed={segment.starred}
      disabled={mutation.pending}
      onClick={(event) => {
        event.preventDefault();
        event.stopPropagation();
        void mutation.save(!segment.starred).catch(() => undefined);
      }}
    >
      <FontAwesomeIcon
        icon={faStar}
        className="h-3.5 w-3.5"
        aria-hidden="true"
      />
    </button>
  );
}
