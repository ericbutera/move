"use client";

import type { useSegments } from "@/lib/useSegments";

type Props = Pick<ReturnType<typeof useSegments>, "search" | "mode" | "filter">;

export default function SegmentFilters({ search, mode, filter }: Props) {
  return (
    <div className="my-4 flex flex-wrap gap-3">
      <label className="input flex-1">
        <span className="sr-only">Search segments</span>
        <input
          type="search"
          placeholder="Search segments"
          maxLength={100}
          value={search}
          onChange={(event) => filter(event.target.value, mode)}
        />
      </label>
      <label className="select">
        <span className="sr-only">Segment type</span>
        <select
          value={mode}
          onChange={(event) =>
            filter(search, event.target.value as Props["mode"])
          }
        >
          <option value="">All types</option>
          <option value="xc">XC</option>
          <option value="dh">DH</option>
        </select>
      </label>
    </div>
  );
}
