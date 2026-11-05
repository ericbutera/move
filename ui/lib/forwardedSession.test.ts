import { expect, test } from "vitest";
import { hasForwardedSession } from "./forwardedSession";

test.each([undefined, "", "   "])(
  "an absent forwarded session skips identity lookup: %s",
  (token) => {
    const headers = new Headers();
    if (token !== undefined) headers.set("x-forwarded-access-token", token);
    expect(hasForwardedSession(headers)).toBe(false);
  },
);

test("a forwarded token permits the authenticated API to verify identity", () => {
  const headers = new Headers({ "x-forwarded-access-token": "opaque-fixture" });
  expect(hasForwardedSession(headers)).toBe(true);
});
