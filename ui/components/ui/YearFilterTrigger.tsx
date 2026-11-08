import type { CSSProperties } from "react";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faFilter } from "@fortawesome/free-solid-svg-icons";
type Props = { id: string; anchor: string; value: string };
export default function YearFilterTrigger({ id, anchor, value }: Props) {
  return (
    <button
      type="button"
      popoverTarget={id}
      aria-label={"Filter rides by year: " + (value || "All time")}
      aria-haspopup="dialog"
      className={
        "btn btn-square btn-sm " + (value ? "btn-primary" : "btn-ghost")
      }
      style={{ anchorName: anchor } as CSSProperties}
    >
      <FontAwesomeIcon icon={faFilter} aria-hidden="true" />
    </button>
  );
}
