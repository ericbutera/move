import type { ReactNode } from "react";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faCheck } from "@fortawesome/free-solid-svg-icons";

type Props = {
  label: string;
  icon: ReactNode;
  selected: boolean;
  multiple?: boolean;
  onSelect: () => void;
};

export default function ActivitySportOption(props: Props) {
  return (
    <button
      role={props.multiple ? "menuitemcheckbox" : "menuitemradio"}
      aria-checked={props.selected}
      type="button"
      className={`flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left text-sm hover:bg-base-200 focus:bg-base-200 ${props.selected ? "bg-base-200" : ""}`}
      onClick={(event) => {
        if (!props.multiple)
          event.currentTarget.closest<HTMLElement>("[popover]")?.hidePopover();
        props.onSelect();
      }}
    >
      <span
        aria-hidden="true"
        className="inline-flex w-6 shrink-0 items-center justify-center"
      >
        {props.icon}
      </span>
      <span className="min-w-0 flex-1">{props.label}</span>
      {props.selected && <FontAwesomeIcon icon={faCheck} aria-hidden="true" />}
    </button>
  );
}
