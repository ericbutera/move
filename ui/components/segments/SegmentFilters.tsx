"use client";
import { useState } from "react";
import GridFilters from "../ui/GridFilters";
import type { useSegments } from "@/lib/useSegments";
type Props = Pick<ReturnType<typeof useSegments>, "search" | "mode" | "filter">;

export default function SegmentFilters({ search, mode, filter }: Props) {
  const [text, setText] = useState(search);
  const [type, setType] = useState(mode);
  function clear() {
    setText("");
    setType("");
    filter("", "");
  }
  return (
    <GridFilters onSearch={() => filter(text, type)} onClear={clear}>
      <input
        type="search"
        aria-label="Search segments"
        placeholder="Search segments"
        className="input input-sm input-bordered w-52 max-w-full"
        maxLength={100}
        value={text}
        onChange={(event) => setText(event.target.value)}
      />
      <select
        aria-label="Segment type"
        className="select select-sm select-bordered w-36"
        value={type}
        onChange={(event) => setType(event.target.value as Props["mode"])}
      >
        <option value="">All types</option>
        <option value="xc">XC</option>
        <option value="dh">DH</option>
      </select>
    </GridFilters>
  );
}
