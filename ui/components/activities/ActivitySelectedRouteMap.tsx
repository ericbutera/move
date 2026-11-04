"use client";
import dynamic from "next/dynamic";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useActivityClimb } from "@/lib/useActivityClimb";
import { useActivityEffort } from "@/lib/useActivityEffort";
import type { components } from "@/lib/openapi";
const InteractiveMap = dynamic(() => import("./ActivityInteractiveMap"), {
  ssr: false,
});
export default function ActivitySelectedRouteMap({
  route,
  activity,
}: {
  route: components["schemas"]["Route"];
  activity: { id: string; title: string };
}) {
  const effort = useActivityEffort(activity.id),
    climb = useActivityClimb(activity.id),
    path = usePathname();
  const selected = climb.selected ? climb : effort;
  return (
    <div id="activity-route-map">
      <InteractiveMap
        route={route}
        title={activity.title}
        overlay={selected.overlay}
      />
      {selected.selected && (
        <Link className="link m-3 inline-block" href={path}>
          Clear selection
        </Link>
      )}
      {climb.selected && climb.overlay?.status !== "ready" && !climb.error && (
        <p role="status">
          {climb.pending
            ? "Loading climb route…"
            : "This climb has no available route overlay."}
        </p>
      )}
      {selected.error && (
        <p role="alert">
          Selected route unavailable. The activity route remains visible.
        </p>
      )}
    </div>
  );
}
