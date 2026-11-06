import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { useDebouncedValue } from "./useDebouncedValue";
const mocks = vi.hoisted(() => ({
  set: vi.fn(),
  cleanup: undefined as (() => void) | undefined,
}));
vi.mock("react", () => ({
  useState: (value: number) => [value, mocks.set],
  useEffect: (effect: () => () => void) => {
    mocks.cleanup = effect();
  },
}));
beforeEach(() => {
  vi.useFakeTimers();
  vi.stubGlobal("window", globalThis);
  mocks.set.mockClear();
});
afterEach(() => {
  mocks.cleanup?.();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});
test("a dragged value settles before it requests new tiles", () => {
  expect(useDebouncedValue(50, 250)).toBe(50);
  vi.advanceTimersByTime(249);
  expect(mocks.set).not.toHaveBeenCalled();
  vi.advanceTimersByTime(1);
  expect(mocks.set).toHaveBeenCalledExactlyOnceWith(50);
});
test("a superseded value cancels its pending update", () => {
  useDebouncedValue(-50, 250);
  mocks.cleanup?.();
  vi.advanceTimersByTime(250);
  expect(mocks.set).not.toHaveBeenCalled();
});
