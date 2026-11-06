"use client";
import { useState } from "react";
import type { ActivityLap } from "@/lib/activityAnalysis";
import ActivityLapDetailsModal from "./ActivityLapDetailsModal";
export default function ActivityLapDetailsButton({
  lap,
}: {
  lap: ActivityLap;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button
        type="button"
        className="btn btn-ghost btn-xs"
        aria-label={`Details for lap ${lap.lap_index + 1}: ${lap.title}`}
        aria-haspopup="dialog"
        onClick={() => setOpen(true)}
      >
        Details
      </button>
      {open && (
        <ActivityLapDetailsModal lap={lap} onClose={() => setOpen(false)} />
      )}
    </>
  );
}
