import { expect, it } from "vitest";
import { pollInterval } from "./api";
import { progressFactory } from "@/tests/fixtures/bulk/data";

it("waits for an accepted retry to replace the previous failed status", () => {
  const job = progressFactory.build({
    status: "failed",
    attempt_id: "previous-attempt",
  });
  expect(pollInterval(job, "accepted-attempt")).toBe(1500);
});
it("stops polling when the accepted attempt has completed", () => {
  const job = progressFactory.build();
  expect(pollInterval(job, "accepted-attempt")).toBe(false);
});
it("keeps polling the same processing attempt across workflow continuation", () => {
  const job = progressFactory.build({ status: "processing" });
  expect(pollInterval(job, "accepted-attempt")).toBe(1500);
});
