"use client";

import { useActivityMap } from "@/lib/useActivityMap";
import { routePreviewPath } from "@/lib/routePreview";
import RouteGeometryImage from "./RouteGeometryImage";
import type { components } from "@/lib/openapi";

type Props = {
  route: components["schemas"]["Route"];
  title: string;
  overlay?: components["schemas"]["Route"];
};

export default function ActivityInteractiveMap(props: Props) {
  const { ref, error, retry } = useActivityMap(props.route, props.overlay);
  return (
    <div>
      <div
        ref={ref}
        role="img"
        aria-label="Activity route map"
        className={error ? "hidden" : "h-96 w-full"}
      />
      {error && (
        <>
          <div className="grid h-96 place-items-center">
            <RouteGeometryImage
              path={routePreviewPath(props.route)}
              title={props.title}
            />
          </div>
          <div className="flex items-center justify-between gap-3 p-3 text-sm">
            <span role="status">
              Map tiles are unavailable. Showing the saved route.
            </span>
            <button type="button" className="btn btn-sm" onClick={retry}>
              Retry map
            </button>
          </div>
        </>
      )}
    </div>
  );
}
