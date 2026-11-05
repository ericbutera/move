import { Suspense } from "react";
import type { useActivityMapData } from "@/lib/useActivityMapData";
import { routeDisplayMessage } from "@/lib/routeDisplay";
import { routeMapBounds } from "@/lib/routeMapGeometry";
import type { ActivitySummary } from "@/lib/activitySummary";
import ActivitySelectedRouteMap from "./ActivitySelectedRouteMap";
export default function ActivityMapContent({
  activity,
  query,
}: {
  activity: ActivitySummary;
  query: ReturnType<typeof useActivityMapData>;
}) {
  const data = query.data,
    route = data?.route;
  if (data && route?.status === "ready" && routeMapBounds(route))
    return (
      <>
        {route.simplified && (
          <p role="status" className="mb-3 text-sm">
            {routeDisplayMessage(route)}
          </p>
        )}
        <Suspense fallback={<p>Loading route map…</p>}>
          <ActivitySelectedRouteMap
            key={data.recording_id}
            data={data}
            activity={activity}
          />
        </Suspense>
      </>
    );
  let message = route ? routeDisplayMessage(route) : "Loading route…";
  if (query.isError) message = "The activity route could not be loaded.";
  return (
    <div className="alert mt-5">
      <p role={query.isError ? "alert" : "status"}>{message}</p>
    </div>
  );
}
