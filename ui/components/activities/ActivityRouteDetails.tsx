"use client";

import { useId, useState, type ReactNode } from "react";
import AppCard from "../ui/AppCard";
import Tabs from "../ui/Tabs";
import ActivitySegmentResults from "./ActivitySegmentResults";
import ActivityClimbResults from "./ActivityClimbResults";
import {
  defaultRouteDetail,
  routeDetailTabs,
  type ActivityAnalysis,
} from "@/lib/activityAnalysis";

export default function ActivityRouteDetails({
  data,
  id,
  climbPagination,
}: {
  id: string;
  climbPagination?: ReactNode;
  data: ActivityAnalysis;
}) {
  const tabsID = useId();
  const [choice, setSelected] = useState<string>();
  const selected = choice ?? defaultRouteDetail(data);
  return (
    <AppCard
      as="section"
      aria-label="Segments and climbs"
      bodyClassName="gap-4"
    >
      <Tabs
        id={tabsID}
        label="Activity route details"
        selected={selected}
        onChange={setSelected}
        choices={routeDetailTabs(data)}
      />
      <div
        id={`${tabsID}-${selected}-panel`}
        role="tabpanel"
        aria-labelledby={`${tabsID}-${selected}-tab`}
        tabIndex={0}
      >
        {selected === "segments" ? (
          <ActivitySegmentResults id={id} data={data} />
        ) : (
          <ActivityClimbResults data={data} pagination={climbPagination} />
        )}
      </div>
    </AppCard>
  );
}
