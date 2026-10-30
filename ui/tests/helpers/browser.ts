import { vi } from "vitest";

export function mockMatchMedia(matches = false) {
  vi.stubGlobal(
    "matchMedia",
    vi.fn(
      (media: string) =>
        ({
          matches,
          media,
          onchange: null,
          addListener: vi.fn(),
          removeListener: vi.fn(),
          addEventListener: vi.fn(),
          removeEventListener: vi.fn(),
          dispatchEvent: vi.fn().mockReturnValue(true),
        }) satisfies MediaQueryList,
    ),
  );
}

// Happy DOM does not implement the browser's native popover dismissal.
export function mockPopoverDismissal(element: HTMLElement) {
  Object.defineProperty(element, "hidePopover", { value: vi.fn() });
}
