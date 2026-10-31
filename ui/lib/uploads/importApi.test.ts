import { expect, it } from "vitest";
import { retryAvailable } from "./importApi";
import { uploadHistoryFactory } from "@/tests/fixtures/uploadHistory";

it.each([
  ["failed", true],
  ["imported", false],
  ["ignored", false],
  ["processing", false],
] as const)("offers retry for %s uploads: %s", (status, available) => {
  expect(retryAvailable(uploadHistoryFactory.build({ status }))).toBe(
    available,
  );
});

it("requires a retained file before offering a legacy retry", () => {
  expect(
    retryAvailable(
      uploadHistoryFactory.build({ status: "failed", file_id: undefined }),
    ),
  ).toBe(false);
});
