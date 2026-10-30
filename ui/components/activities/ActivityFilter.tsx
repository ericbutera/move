"use client";

import { useId } from "react";
import { activityTypeNames } from "@/lib/activities/activityTypes";
import type { ActivityType } from "@/lib/activities/types";
import ActivityFilterLabel from "./ActivityFilterLabel";
import ActivityFilterOptions from "./ActivityFilterOptions";

type Props = {
  value: ActivityType | "";
  onChange: (value: ActivityType | "") => void;
};

export default function ActivityFilter({ value, onChange }: Props) {
  const id = useId();
  const anchor = `--activity-type-${id}`;
  const select = (next: ActivityType | "") => {
    onChange(next);
    document.getElementById(id)?.hidePopover();
  };
  return (
    <div className="inline-flex">
      <button
        type="button"
        className="btn btn-sm gap-2 border-base-300 bg-base-100 font-normal"
        popoverTarget={id}
        style={{ anchorName: anchor }}
        aria-label={`Activity type: ${value ? activityTypeNames[value] : "All activity types"}`}
      >
        <ActivityFilterLabel value={value} />
      </button>
      <ActivityFilterOptions
        id={id}
        anchor={anchor}
        value={value}
        onChange={select}
      />
    </div>
  );
}
