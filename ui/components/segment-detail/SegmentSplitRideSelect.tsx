"use client";
import type { ReactNode } from "react";
import type { Attempt } from "@/lib/segmentDetail";
import SegmentSplitEffortOptions from "./SegmentSplitEffortOptions";
import SegmentSplitRideLink from "./SegmentSplitRideLink";
type Props = {
  value: string;
  efforts: Attempt[];
  selectedTitle?: string;
  activityId?: string;
  change: (value: string) => void;
  filter: ReactNode;
};
export default function SegmentSplitRideSelect({
  value,
  efforts,
  selectedTitle,
  activityId,
  change,
  filter,
}: Props) {
  return (
    <div className="flex flex-wrap items-end gap-2">
      <div className="form-control min-w-0 flex-1 basis-48">
        <label htmlFor="segment-split-ride" className="label">
          Selected ride
        </label>
        <select
          id="segment-split-ride"
          className="select w-full"
          value={value}
          onChange={(event) => change(event.target.value)}
        >
          <option value="">Fastest complete effort</option>
          {value && !efforts.some((effort) => effort.id === value) && (
            <option value={value}>{selectedTitle ?? "Selected effort"}</option>
          )}
          <SegmentSplitEffortOptions efforts={efforts} />
        </select>
      </div>
      {filter}
      <SegmentSplitRideLink activityId={activityId} />
    </div>
  );
}
