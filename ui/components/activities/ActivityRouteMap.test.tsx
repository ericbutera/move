import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { useActivityRoute } from "@/lib/useActivityRoute";
import { activityDetailsFixture } from "@/tests/fixtures/activity";
import type { components } from "@/lib/openapi";
import { useActivityMapData } from "@/lib/useActivityMapData";
import { activityMapFixture } from "@/tests/fixtures/activityMap";
import ActivityRouteMap from "./ActivityRouteMap";
import ActivityRoutePreview from "./ActivityRoutePreview";

vi.mock("@/lib/useActivityMapData", () => ({ useActivityMapData: vi.fn() }));
vi.mock("@/lib/useActivityRoute", () => ({ useActivityRoute: vi.fn() }));
vi.mock("./ActivitySelectedRouteMap", () => ({
  default: () => <div>Saved map</div>,
}));

function renderRoute(route: components["schemas"]["Route"]) {
  vi.mocked(useActivityRoute).mockReturnValue({
    data: route,
    isPending: false,
    isError: false,
  } as ReturnType<typeof useActivityRoute>);
  vi.mocked(useActivityMapData).mockReturnValue({
    data: { ...activityMapFixture, route },
    isPending: false,
    isError: false,
  } as ReturnType<typeof useActivityMapData>);
  const activity = { ...activityDetailsFixture, has_route: true };
  return renderToStaticMarkup(
    <>
      <ActivityRouteMap activity={activity} />
      <ActivityRoutePreview activity={activity} />
    </>,
  );
}

test.each([
  ["point_limit", "too detailed"],
  ["part_limit", "too many separate sections"],
] as const)("explains %s in both route surfaces", (reason, text) => {
  const html = renderRoute({
    status: "unavailable",
    unavailable_reason: reason,
    simplified: false,
    parts: [],
  });
  expect(html.split(text)).toHaveLength(3);
  expect(html).toContain("original recording is retained");
  expect(html).not.toContain("Saved map");
});

test("distinguishes no GPS from a simplified saved route", () => {
  expect(
    renderRoute({ status: "empty", simplified: false, parts: [] }),
  ).toContain("No route was recorded");
  const html = renderRoute({
    status: "ready",
    simplified: true,
    parts: [
      {
        points: [
          { latitude: 35, longitude: -82 },
          { latitude: 35.1, longitude: -81.9 },
        ],
      },
    ],
  });
  expect(html).toContain("Showing a simplified route");
  expect(html).toContain("Saved map");
});
