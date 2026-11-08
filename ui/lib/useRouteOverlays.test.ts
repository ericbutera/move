import { afterEach, expect, test, vi } from "vitest";
import { useRouteOverlays } from "./useRouteOverlays";
import { overlayFeatures } from "./activityMapOverlays";
const mocks = vi.hoisted(() => ({
  on: vi.fn(),
  off: vi.fn(),
  update: vi.fn(),
  cleanups: [] as (() => void)[],
}));
vi.mock("react", () => ({
  useEffectEvent: (callback: unknown) => callback,
  useEffect: (effect: () => (() => void) | void) => {
    const cleanup = effect();
    if (cleanup) mocks.cleanups.push(cleanup);
  },
}));
vi.mock("./useRouteMapInstance", () => ({
  useRouteMapInstance: () => ({
    runtime: { on: mocks.on, off: mocks.off, getLayer: () => ({}) },
  }),
}));
vi.mock("./activityMapLayers", () => ({
  ACTIVITY_OVERLAY_LINE: "activity-overlay-line",
  updateActivityOverlays: mocks.update,
}));
afterEach(() => {
  mocks.cleanups.splice(0).forEach((cleanup) => cleanup());
  vi.clearAllMocks();
});
test("route sections and split circles share selection and hover handling", () => {
  const select = vi.fn(),
    hover = vi.fn();
  useRouteOverlays(
    { parts: [] },
    {
      features: overlayFeatures([]),
      basemap: "default",
      interactiveLayers: ["line", "circles"],
      select,
      hover,
    },
  );
  for (const layer of ["line", "circles"]) {
    const click = mocks.on.mock.calls.find(
      ([event, name]) => event === "click" && name === layer,
    )![2];
    const move = mocks.on.mock.calls.find(
      ([event, name]) => event === "mousemove" && name === layer,
    )![2];
    const leave = mocks.on.mock.calls.find(
      ([event, name]) => event === "mouseleave" && name === layer,
    )![2];
    click({ features: [{ properties: { kind: "segments", id: "2" } }] });
    move({ features: [{ properties: { id: "2" } }] });
    leave();
    expect(select).toHaveBeenLastCalledWith("segments", "2");
    expect(hover.mock.calls.slice(-2)).toEqual([["2"], [null]]);
  }
  expect(mocks.update).toHaveBeenCalledOnce();
  mocks.on.mock.calls.find(([event]) => event === "style.load")![1]();
  expect(mocks.update).toHaveBeenCalledTimes(2);
  mocks.cleanups.splice(0).forEach((cleanup) => cleanup());
  expect(mocks.off).toHaveBeenCalledTimes(7);
});
