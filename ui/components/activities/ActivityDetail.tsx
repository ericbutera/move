"use client";

import ActivityDetailHeader from "./ActivityDetailHeader";
import ActivityMetricsSummary from "./ActivityMetricsSummary";
import ActivityDataCard from "./ActivityDataCard";
import ActivityRouteMap from "./ActivityRouteMap";
import ActivityAnalysisSections from "./ActivityAnalysisSections";
import QueryFeedback from "../ui/QueryFeedback";
import { isTransientApiError } from "@/lib/apiErrors";
import { useApi } from "@/lib/useApi";

export default function ActivityDetail({ id }: { id: string }) {
  const query = useApi().useQuery("get", "/activities/{id}", {
    params: { path: { id } },
  });
  if (query.isPending) return <p role="status">Loading activity…</p>;
  if (!query.data || (query.isError && !isTransientApiError(query.error)))
    return (
      <QueryFeedback
        query={query}
        pendingLabel="Loading activity…"
        errorLabel="Activity unavailable."
      />
    );
  const activity = query.data;
  return (
    <section className="space-y-4">
      <QueryFeedback
        query={query}
        pendingLabel="Loading activity…"
        errorLabel="Could not refresh this activity. Showing last loaded results."
      />
      <ActivityDetailHeader activity={activity} />
      <ActivityMetricsSummary activity={activity} />
      <ActivityDataCard activity={activity} />
      <ActivityRouteMap activity={activity} />
      <ActivityAnalysisSections key={id} id={id} />
    </section>
  );
}
