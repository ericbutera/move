import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import {
  faCircleInfo,
  faCircleQuestion,
} from "@fortawesome/free-solid-svg-icons";
type Props = { label: string; tip: string; icon?: "info" | "help" };
export default function InfoTooltip({ label, tip, icon = "info" }: Props) {
  return (
    <span
      className="tooltip tooltip-bottom tooltip-end normal-case tracking-normal before:max-w-56"
      data-tip={tip}
    >
      <button
        type="button"
        className="btn btn-ghost btn-xs btn-circle"
        aria-label={label}
      >
        <FontAwesomeIcon
          icon={icon === "help" ? faCircleQuestion : faCircleInfo}
          className="size-4"
          aria-hidden="true"
        />
      </button>
    </span>
  );
}
