"use client";

import { useState } from "react";
import { useActivities } from "@/lib/activities/useActivities";
import type { ActivityType } from "@/lib/activities/types";
import ActivityRows from "./ActivityRows";
import ActivityListHeader from "./ActivityListHeader";

export default function ActivityList({ userID }: { userID: string }) {
  const [type, setType] = useState<ActivityType | "">("");
  const query = useActivities(userID, type);
  return (
    <section className="space-y-4" aria-label="Activities">
      <ActivityListHeader
        type={type}
        fetching={query.isFetching}
        onChange={setType}
      />
      <ActivityRows query={query} />
    </section>
  );
}
