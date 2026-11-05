"use client";
import type { useSegmentSplits } from "@/lib/useSegmentSplits";
type Props = Pick<ReturnType<typeof useSegmentSplits>, "query" | "route">;
export default function SegmentSplitErrors({ query, route }: Props) {
  return (
    <>
      {" "}
      {query.isError && (
        <p role="alert">
          Split analysis could not be loaded.{" "}
          <button className="btn btn-sm" onClick={() => void query.refetch()}>
            Retry
          </button>
        </p>
      )}
      {route.isError && (
        <p role="alert">
          Segment route could not be loaded.{" "}
          <button className="btn btn-sm" onClick={() => void route.refetch()}>
            Retry map
          </button>
        </p>
      )}
    </>
  );
}
