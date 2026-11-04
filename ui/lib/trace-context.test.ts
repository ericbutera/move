import { afterEach, describe, expect, test, vi } from "vitest";
import {
  headersWithBrowserRequestContext,
  requestContextFromHeaders,
} from "./trace-context";

afterEach(() => vi.unstubAllGlobals());
function context(value: string) {
  vi.stubGlobal("document", {
    documentElement: { dataset: { requestContext: value } },
  });
}
describe("request context", () => {
  test("carries only supported server headers to browser requests", () => {
    const value = requestContextFromHeaders(
      new Headers({
        "x-request-id": "saved",
        baggage: "region=test",
        authorization: "private",
      }),
    );
    context(JSON.stringify(value));
    const result = headersWithBrowserRequestContext({ baggage: "explicit" });
    expect(result.get("x-request-id")).toBe("saved");
    expect(result.get("baggage")).toBe("explicit");
    expect(result.has("authorization")).toBe(false);
  });
  test("ignores malformed browser metadata", () => {
    context("invalid JSON");
    expect(Array.from(headersWithBrowserRequestContext())).toEqual([]);
    context(JSON.stringify({ "x-request-id": 7 }));
    expect(Array.from(headersWithBrowserRequestContext())).toEqual([]);
  });
});
