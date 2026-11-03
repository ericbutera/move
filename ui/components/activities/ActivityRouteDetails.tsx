"use client";

import { useId, useState, type ReactNode } from "react";
import AppCard from "../ui/AppCard";
import Tabs from "../ui/Tabs";
import ActivitySegmentsTable from "./ActivitySegmentsTable";
import ActivityClimbsTable from "./ActivityClimbsTable";
import { routeDetailTabs, type ActivityAnalysis } from "@/lib/activityAnalysis";

export default function ActivityRouteDetails({
  data,
  pagination,
}: {
  pagination?: ReactNode;
  data: ActivityAnalysis;
}) {
  const id = useId();
  const [selected, setSelected] = useState("segments");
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
        choices={routeDetailTabs(data)}
      />
      <div
        id={`${id}-${selected}-panel`}
        role="tabpanel"
        aria-labelledby={`${id}-${selected}-tab`}
        tabIndex={0}
      >
        {selected === "segments" ? (
          <>
            <ActivitySegmentsTable efforts={data.segment_efforts} />
            {pagination}
          </>
        ) : (
          <ActivityClimbsTable climbs={data.climbs} />
        )}
      </div>
    </AppCard>
  );
}
