"use client";
import { useId, useState, type CSSProperties } from "react";
import YearFilterTrigger from "./YearFilterTrigger";
import YearFilterForm from "./YearFilterForm";
export default function YearFilter({
  value,
  change,
}: {
  value: string;
  change: (year: string) => void;
}) {
  const id = useId();
  const anchor = "--year-" + id.replaceAll(/[^a-z0-9]/gi, "");
  const [draft, setDraft] = useState(value);
  return (
    <>
      <YearFilterTrigger id={id} anchor={anchor} value={value} />
      <div
        id={id}
        popover="auto"
        role="dialog"
        aria-label="Filter rides by year"
        onToggle={(event) => {
          if (event.newState === "open") setDraft(value);
        }}
        style={{ positionAnchor: anchor } as CSSProperties}
        className="anchored-menu z-50 w-56 max-w-[calc(100vw-1rem)] rounded-box border border-base-300 bg-base-100 p-3 text-base-content shadow-lg"
      >
        <YearFilterForm value={draft} select={setDraft} apply={change} />
      </div>
    </>
  );
}
