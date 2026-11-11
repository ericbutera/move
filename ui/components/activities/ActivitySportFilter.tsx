"use client";

import { useId, type CSSProperties } from "react";
import { navigateMenu, focusMenuSelection } from "@/lib/menuNavigation";
import type { ActivitySportSelection } from "@/lib/activitySportSelection";
import ActivitySportMenu from "./ActivitySportMenu";
import ActivitySportTrigger from "./ActivitySportTrigger";

type Props = ActivitySportSelection & {
  allowAll?: boolean;
  iconOnly?: boolean;
  disabled?: boolean;
  className?: string;
};

export default function ActivitySportFilter(props: Props) {
  const id = useId();
  const anchor = `--activity-${id.replaceAll(/[^a-z0-9]/gi, "")}`;
  return (
    <>
      <ActivitySportTrigger {...props} id={id} anchor={anchor} />
      <div
        id={id}
        popover="auto"
        role="menu"
        aria-label={props.multiple ? "Activity types" : "Activity type"}
        onKeyDown={navigateMenu}
        onToggle={focusMenuSelection}
        style={{ positionAnchor: anchor } as CSSProperties}
        className="activity-type-menu z-50 max-h-96 w-72 max-w-[calc(100vw-1rem)] overflow-y-auto rounded-box border border-base-300 bg-base-100 p-2 text-base-content shadow-xl"
      >
        <ActivitySportMenu {...props} />
      </div>
    </>
  );
}
