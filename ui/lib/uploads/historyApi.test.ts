import { expect, it } from "vitest";
import { retryAvailable } from "./historyApi";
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
