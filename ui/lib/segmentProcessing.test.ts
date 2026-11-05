import { expect, test } from "vitest";
import { segmentFixture } from "@/tests/fixtures/segment";
import { segmentResultsChanged } from "./segmentProcessing";

test("only changed completed results invalidate dependent reads", () => {
  const pending = { ...segmentFixture, processing_status: "pending" as const };
  expect(segmentResultsChanged(undefined, segmentFixture)).toBe(false);
  expect(segmentResultsChanged(segmentFixture, pending)).toBe(false);
  expect(segmentResultsChanged(pending, segmentFixture)).toBe(true);
  expect(segmentResultsChanged(segmentFixture, segmentFixture)).toBe(false);
  expect(
    segmentResultsChanged(segmentFixture, {
      ...segmentFixture,
      statistics: {
        ...segmentFixture.statistics!,
        calculated_at: "2026-11-05T12:00:00Z",
      },
    }),
  ).toBe(true);
});
