import "@testing-library/jest-dom";
import { beforeEach, afterEach, vi } from "vitest";
import { cleanup } from "@testing-library/react";
import { clearQueryClients } from "./tests/helpers/render";
import {
  observeConsoleDiagnostics,
  assertConsoleDiagnostics,
} from "./tests/helpers/console";

import { resetFixtureSequences } from "./tests/fixtures";

import { mockMatchMedia } from "./tests/helpers/browser";

beforeEach(() => {
  mockMatchMedia();
  resetFixtureSequences();
  observeConsoleDiagnostics();
});
afterEach(() => {
  cleanup();
  clearQueryClients();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  if (typeof window !== "undefined") {
    window.localStorage.clear();
    window.sessionStorage.clear();
    document.documentElement.removeAttribute("data-theme");
    document.documentElement.style.colorScheme = "";
  }
  assertConsoleDiagnostics();
});

global.IntersectionObserver = class IntersectionObserver {
  constructor(
    _cb: IntersectionObserverCallback,
    _opts?: IntersectionObserverInit,
  ) {}
  observe() {
    return null;
  }
  unobserve() {
    return null;
  }
  disconnect() {
    return null;
  }
  takeRecords(): IntersectionObserverEntry[] {
    return [];
  }
  readonly root: Element | null = null;
  readonly rootMargin = "";
  readonly thresholds: ReadonlyArray<number> = [];
};
