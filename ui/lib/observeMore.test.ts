import { afterEach, expect, test, vi } from "vitest";
import { observeMore } from "./observeMore";

afterEach(() => vi.unstubAllGlobals());

test("the scroll sentinel loads only on intersection and disconnects on cleanup", () => {
  const fixture = {
    callback: (_entries: IntersectionObserverEntry[]) => undefined as void,
    observe: vi.fn(),
    disconnect: vi.fn(),
  };
  vi.stubGlobal(
    "IntersectionObserver",
    class {
      constructor(callback: (entries: IntersectionObserverEntry[]) => void) {
        fixture.callback = callback;
      }
      observe = fixture.observe;
      disconnect = fixture.disconnect;
    },
  );
  const load = vi.fn();
  const element = {} as Element;
  const stop = observeMore(element, load);
  expect(fixture.observe).toHaveBeenCalledWith(element);
  fixture.callback([{ isIntersecting: false } as IntersectionObserverEntry]);
  expect(load).not.toHaveBeenCalled();
  fixture.callback([{ isIntersecting: true } as IntersectionObserverEntry]);
  expect(load).toHaveBeenCalledOnce();
  stop?.();
  expect(fixture.disconnect).toHaveBeenCalledOnce();
});

test("missing observer support leaves manual loading available", () => {
  vi.stubGlobal("IntersectionObserver", undefined);
  expect(observeMore({} as Element, vi.fn())).toBeUndefined();
});
