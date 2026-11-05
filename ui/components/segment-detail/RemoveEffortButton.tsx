"use client";
import { faXmark } from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import type { Attempt } from "@/lib/segmentDetail";
export default function RemoveEffortButton({
  effort,
  remove,
}: {
  effort: Attempt;
  remove: (id: string) => void;
}) {
  return (
    <button
      type="button"
      className="btn btn-ghost btn-xs btn-circle ml-auto size-6 min-h-6 shrink-0 text-base-content/55 hover:text-error"
      aria-label={"Remove " + effort.title + " from comparison"}
      onClick={() => remove(effort.id)}
    >
      <FontAwesomeIcon icon={faXmark} className="h-3 w-3" />
    </button>
  );
}
