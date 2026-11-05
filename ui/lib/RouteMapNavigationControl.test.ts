import { afterEach, expect, test, vi } from "vitest";
import type { Map } from "maplibre-gl";
import {
  ControlElement,
  installControlDocument,
} from "@/tests/fixtures/mapControl";
import RouteMapNavigationControl from "./RouteMapNavigationControl";

vi.mock("maplibre-gl", async () => {
  const { ControlElement: Element } =
    await import("@/tests/fixtures/mapControl");
  return {
    NavigationControl: class {
      onAdd() {
        return new Element();
      }
      onRemove() {}
    },
  };
});
afterEach(() => vi.unstubAllGlobals());

test("layers control reflects saved visibility, changes layers and dismisses outside", () => {
  const document = installControlDocument(),
    onChange = vi.fn();
  const control = new RouteMapNavigationControl({
    segments: true,
    climbs: false,
    onChange,
  });
  const container = control.onAdd({} as Map) as unknown as ControlElement;
  const [button, panel] = container.children;
  const segments = panel.children[0].children[1],
    climbs = panel.children[1].children[1];
  expect([segments.checked, climbs.checked]).toEqual([true, false]);
  button.dispatchEvent(new Event("click"));
  expect(panel.hidden).toBe(false);
  climbs.checked = true;
  climbs.dispatchEvent(new Event("change"));
  expect(onChange).toHaveBeenCalledWith("climbs", true);
  control.setLayers({ segments: false, climbs: true, onChange });
  expect([segments.checked, climbs.checked]).toEqual([false, true]);
  document.dispatchEvent(new Event("pointerdown"));
  expect(button.attributes.get("aria-expanded")).toBe("false");
  control.onRemove();
  expect(panel.remove).toHaveBeenCalledOnce();
});

test("Escape closes the picker and returns focus without removing map controls", () => {
  const document = installControlDocument();
  const control = new RouteMapNavigationControl({
    segments: true,
    climbs: false,
    onChange: vi.fn(),
  });
  const container = control.onAdd({} as Map) as unknown as ControlElement;
  const [button, panel] = container.children;
  button.dispatchEvent(new Event("click"));
  document.dispatchEvent(
    Object.assign(new Event("keydown"), { key: "Escape" }),
  );
  expect(panel.hidden).toBe(true);
  expect(button.focus).toHaveBeenCalledOnce();
  control.setLayers(undefined);
  expect(button.style.display).toBe("none");
  control.onRemove();
});
