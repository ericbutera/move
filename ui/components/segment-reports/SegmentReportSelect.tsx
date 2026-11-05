"use client";
import type { useSegmentReport } from "@/lib/useSegmentReport";
import SegmentReportOptions from "./SegmentReportOptions";
export default function SegmentReportSelect({
  state,
}: {
  state: ReturnType<typeof useSegmentReport>;
}) {
  const { list, id, query, select } = state;
  const segments = list.query.data?.segments ?? [];
  return (
    <label className="form-control block max-w-3xl">
      <span className="label">Choose a segment</span>
      <select
        className="select w-full"
        value={id}
        onChange={(event) => select(event.target.value)}
        disabled={list.query.isPending}
      >
        <option value="" disabled>
          Choose a segment with timed efforts
        </option>
        {id &&
          !query.data &&
          !segments.some((segment) => segment.id === id) && (
            <option value={id}>
              {query.isError
                ? "Selected segment unavailable"
                : "Loading selected segment…"}
            </option>
          )}
        <SegmentReportOptions segments={segments} selected={query.data} />
      </select>
    </label>
  );
}
