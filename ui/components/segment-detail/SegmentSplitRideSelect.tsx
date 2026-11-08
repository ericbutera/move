"use client";
import type { ReactNode } from "react";
import type { Attempt } from "@/lib/segmentDetail";
import SegmentSplitEffortOptions from "./SegmentSplitEffortOptions";
type Props = {
  value: string;
  efforts: Attempt[];
  selectedTitle?: string;
  change: (value: string) => void;
  filter: ReactNode;
};
export default function SegmentSplitRideSelect({
  value,
  efforts,
  selectedTitle,
  change,
  filter,
}: Props) {
  return (
    <div className="form-control block max-w-3xl">
      <div className="flex items-center justify-between">
        <label htmlFor="segment-split-ride" className="label">
          Selected ride
        </label>
        {filter}
      </div>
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
  );
}
