import { expect, test } from "vitest";
import { isTransientApiError } from "./apiErrors";
test.each([408, 429, 500, 502, 503])(
  "HTTP %s can retain a previously loaded result",
  (status) => {
    expect(isTransientApiError({ response: { status } })).toBe(true);
  },
);
test.each([400, 401, 403, 404, 409, 422])(
  "HTTP %s cannot retain a stale or unauthorized result",
  (status) => {
    expect(isTransientApiError({ response: { status } })).toBe(false);
  },
);
test("a disconnected transport can retain a previously loaded result", () => {
  expect(isTransientApiError(new TypeError("Failed to fetch"))).toBe(true);
});
