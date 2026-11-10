import { afterEach, expect, test, vi } from "vitest";
import {
  ACCOUNT_MENU_ID,
  NAV_MENU_ID,
  TRAINING_MENU_ID,
  REPORTS_MENU_ID,
  closeNavPopovers,
  observeNavigationWidth,
} from "./navigation";

function mockPopovers(opened: string[]) {
  const elements = new Map(
    [NAV_MENU_ID, TRAINING_MENU_ID, REPORTS_MENU_ID, ACCOUNT_MENU_ID].map(
      (id) => [
        id,
        { matches: () => opened.includes(id), hidePopover: vi.fn() },
      ],
    ),
  );
  vi.stubGlobal("document", {
    getElementById: (id: string) => elements.get(id),
  });
  return elements;
}

afterEach(() => vi.unstubAllGlobals());

test("navigation closes only open popovers, without throwing on closed panels", () => {
  const elements = mockPopovers([TRAINING_MENU_ID]);
  closeNavPopovers();
  expect(elements.get(TRAINING_MENU_ID)?.hidePopover).toHaveBeenCalledOnce();
  expect(elements.get(ACCOUNT_MENU_ID)?.hidePopover).not.toHaveBeenCalled();
  expect(elements.get(NAV_MENU_ID)?.hidePopover).not.toHaveBeenCalled();
});

test("switching to desktop dismisses the mobile top-layer menu and cleans up its listener", () => {
  const elements = mockPopovers([NAV_MENU_ID]);
  const desktop = {
    matches: false,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
  };
  vi.stubGlobal("window", { matchMedia: () => desktop });
  const stop = observeNavigationWidth();
  const listener = desktop.addEventListener.mock.calls[0][1] as () => void;
  listener();
  expect(elements.get(NAV_MENU_ID)?.hidePopover).not.toHaveBeenCalled();
  desktop.matches = true;
  listener();
  expect(elements.get(NAV_MENU_ID)?.hidePopover).toHaveBeenCalledOnce();
  stop();
  expect(desktop.removeEventListener).toHaveBeenCalledWith("change", listener);
});
