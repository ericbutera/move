import { format } from "node:util";
import { expect, vi } from "vitest";

type Diagnostic = { level: "warn" | "error"; message: string };
let expected: Diagnostic[] = [];
let actual: Diagnostic[] = [];

export function expectConsoleErrors(...messages: string[]) {
  expected.push(
    ...messages.map((message): Diagnostic => ({ level: "error", message })),
  );
}

export function observeConsoleDiagnostics() {
  expected = [];
  actual = [];
  for (const level of ["warn", "error"] as const) {
    vi.spyOn(console, level).mockImplementation((...args: unknown[]) => {
      actual.push({ level, message: format(...args) });
    });
  }
}

export function assertConsoleDiagnostics() {
  expect(actual, "Unexpected or missing unit-test console diagnostics").toEqual(
    expected,
  );
}
