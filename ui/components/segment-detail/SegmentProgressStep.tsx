import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import {
  faChevronLeft,
  faChevronRight,
} from "@fortawesome/free-solid-svg-icons";
type Props = {
  direction: "previous" | "next";
  date: string;
  disabled: boolean;
  change: (date: string) => void;
};
export default function SegmentProgressStep({
  direction,
  date,
  disabled,
  change,
}: Props) {
  return (
    <button
      className="join-item btn btn-square btn-sm shadow-none"
      type="button"
      aria-label={direction === "previous" ? "Previous period" : "Next period"}
      disabled={disabled}
      onClick={() => change(date)}
    >
      <FontAwesomeIcon
        icon={direction === "previous" ? faChevronLeft : faChevronRight}
        aria-hidden="true"
      />
    </button>
  );
}
