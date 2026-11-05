"use client";
import type { Attempt } from "@/lib/segmentDetail";
import SegmentSplitEffortOptions from "./SegmentSplitEffortOptions";
export default function SegmentSplitRideSelect({
  value,
  efforts,
  selectedTitle,
  change,
}: {
  value: string;
  efforts: Attempt[];
  selectedTitle?: string;
  change: (value: string) => void;
}) {
  return (
    <label className="form-control block max-w-3xl">
      <span className="label">Selected ride</span>
      <select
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
    </label>
  );
}
