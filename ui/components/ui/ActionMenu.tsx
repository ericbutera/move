"use client";
import { useId, type CSSProperties, type ReactNode } from "react";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faGear } from "@fortawesome/free-solid-svg-icons";

export default function ActionMenu({
  label,
  children,
}: {
  label: string;
  children: ReactNode;
}) {
  const id = useId();
  const anchor = `--actions-${id.replaceAll(/[^a-z0-9]/gi, "")}`;
  return (
    <>
      <button
        type="button"
        popoverTarget={id}
        aria-label={label}
        style={{ anchorName: anchor } as CSSProperties}
        className="btn btn-ghost btn-square btn-sm"
      >
        <FontAwesomeIcon icon={faGear} className="h-4 w-4" aria-hidden="true" />
      </button>
      <ul
        id={id}
        popover="auto"
        onClick={(event) => {
          if (!(event.target instanceof Element)) return;
          const action = event.target.closest("button, a[href]");
          if (action && !action.hasAttribute("disabled"))
            event.currentTarget.hidePopover();
        }}
        aria-label={label}
        style={{ positionAnchor: anchor } as CSSProperties}
        className="anchored-menu menu z-50 w-56 max-w-[calc(100vw-1rem)] rounded-box border border-base-300 bg-base-100 p-2 text-base-content shadow-lg"
      >
        {children}
      </ul>
    </>
  );
}
