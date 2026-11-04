"use client";
import dynamic from "next/dynamic";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useActivityEffort } from "@/lib/useActivityEffort";
import type { components } from "@/lib/openapi";
const InteractiveMap = dynamic(() => import("./ActivityInteractiveMap"), {
  ssr: false,
});
export default function ActivitySelectedEffortMap({
  route,
  activity,
}: {
  route: components["schemas"]["Route"];
  activity: { id: string; title: string };
}) {
  const selected = useActivityEffort(activity.id),
    path = usePathname();
  return (
    <div id="activity-route-map">
      <InteractiveMap
        route={route}
        title={activity.title}
        overlay={selected.overlay}
      />
      {selected.selected && (
        <Link className="link m-3 inline-block" href={path}>
          Clear selected effort
        </Link>
      )}
      {selected.error && (
        <p role="alert">
          Selected effort unavailable. The activity route remains visible.
        </p>
      )}
    </div>
  );
}
