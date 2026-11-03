"use client";

import { useId, useState } from "react";
import AppCard from "../ui/AppCard";
import Tabs from "../ui/Tabs";
import ActivitySegmentsTable from "./ActivitySegmentsTable";
import ActivityClimbsTable from "./ActivityClimbsTable";
import type { ActivityAnalysis } from "@/lib/activityAnalysis";

export default function ActivityRouteDetails({
  data,
}: {
  data: ActivityAnalysis;
}) {
  const id = useId();
  const [selected, setSelected] = useState("segments");
  const choices = [
    { key: "segments", label: "Segments", count: data.segment_efforts.length },
    { key: "climbs", label: "Climbs", count: data.climbs.length },
  ];
  return (
    <AppCard
      as="section"
      aria-label="Segments and climbs"
      bodyClassName="gap-4"
    >
      <Tabs
        id={id}
        label="Activity route details"
        selected={selected}
        onChange={setSelected}
        choices={choices}
      />
      <div
        id={`${id}-${selected}-panel`}
        role="tabpanel"
        aria-labelledby={`${id}-${selected}-tab`}
        tabIndex={0}
      >
        {selected === "segments" ? (
          <ActivitySegmentsTable efforts={data.segment_efforts} />
        ) : (
          <ActivityClimbsTable climbs={data.climbs} />
        )}
      </div>
    </AppCard>
  );
}
