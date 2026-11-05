import { expect, test } from "vitest";
import { activityMapFixture } from "@/tests/fixtures/activityMap";
import {
  overlayFeatures,
  overlayColor,
  type OverlayState,
} from "./activityMapOverlays";
const layer: OverlayState = {
  kind: "segments",
  layer: activityMapFixture.segments,
  visible: true,
  selected: [],
  hovered: null,
};
test("saved run parts remain separate and selected segments retain their color", () => {
  const data = overlayFeatures([{ ...layer, selected: ["hill"] }]);
  expect(data.features).toHaveLength(2);
  expect(data.features[0].geometry.coordinates).toEqual([
    [-83, 40],
    [-82, 41],
  ]);
  expect(data.features[1].geometry.coordinates).toEqual([
    [-81, 42],
    [-80, 43],
  ]);
  expect(data.features[0].properties).toMatchObject({
    focused: true,
    color: overlayColor(0),
  });
});
test("hidden layers have no features and unfocused segments dim", () => {
  expect(overlayFeatures([{ ...layer, visible: false }]).features).toEqual([]);
  expect(
    overlayFeatures([{ ...layer, selected: ["other"] }]).features[0].properties,
  ).toMatchObject({ color: "#0060df", focused: false });
});
