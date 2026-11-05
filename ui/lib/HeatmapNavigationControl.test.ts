import { afterEach, expect, test, vi } from "vitest";
import type { Map } from "maplibre-gl";
import {
  ControlElement,
  installControlDocument,
} from "@/tests/fixtures/mapControl";
import HeatmapNavigationControl from "./HeatmapNavigationControl";
vi.mock("maplibre-gl", async () => {
  const { ControlElement: Element } =
    await import("@/tests/fixtures/mapControl");
  return {
    NavigationControl: class {
      onAdd() {
        return new Element();
      }
    },
  };
});
afterEach(() => vi.unstubAllGlobals());
test("heatmap navigation includes an accessible location action", () => {
  installControlDocument();
  const locate = vi.fn();
  const control = new HeatmapNavigationControl(locate);
  const container = control.onAdd({} as Map) as unknown as ControlElement;
  const button = container.children[0];
  expect(button.attributes.get("aria-label")).toBe("Use my location");
  button.dispatchEvent(new Event("click"));
  expect(locate).toHaveBeenCalledOnce();
});
