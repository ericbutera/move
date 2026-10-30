"use client";

import { useState } from "react";
import { useActivities } from "@/lib/activities/useActivities";
import type { ActivityType } from "@/lib/activities/types";
import AppCard from "../ui/AppCard";
import ActivityRows from "./ActivityRows";
import ActivityFilter from "./ActivityFilter";

export default function ActivityList({ owner }: { owner: string }) {
  const [type, setType] = useState<ActivityType | "">("");
  const query = useActivities(owner, type);
  return (
    <AppCard as="section" aria-label="Activities">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Activities</h1>
        <ActivityFilter value={type} onChange={setType} />
      </div>
      <ActivityRows query={query} />
    </AppCard>
  );
}
