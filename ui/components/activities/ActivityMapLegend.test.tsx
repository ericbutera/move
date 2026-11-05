import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { activityMapFixture } from "@/tests/fixtures/activityMap";
import ActivityMapLegend from "./ActivityMapLegend";
import ActivityMapLayerStatus from "./ActivityMapLayerStatus";
test("Bike legend carries saved counts and accessible multiple selection", () => {
  const html = renderToStaticMarkup(
    <ActivityMapLegend
      layer={{
        kind: "segments",
        layer: activityMapFixture.segments,
        visible: true,
        selected: ["hill"],
        hovered: null,
      }}
      toggle={vi.fn()}
      hover={vi.fn()}
    />,
  );
  expect(html).toContain('aria-label="Map segments"');
  expect(html).toContain('aria-pressed="true"');
  expect(html).toContain("Test hill");
  expect(html).toContain('badge-sm">2');
});
test("unavailable layers explain the map limit without hiding the base route", () => {
  const html = renderToStaticMarkup(
    <ActivityMapLayerStatus
      label="Segment overlays"
      layer={{
        status: "unavailable",
        unavailable_reason: "point_limit",
        overlays: [],
      }}
    />,
  );
  expect(html).toContain("too detailed to display together");
});
