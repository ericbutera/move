import { expect, test } from "vitest";
import { validateActivityFile, uploadActive } from "./uploadPresentation";

test("manual picker reports unsupported, empty and oversized files before upload", () => {
  expect(
    validateActivityFile({ name: "ride.FIT", size: 50 * 1024 * 1024 }),
  ).toBeNull();
  expect(validateActivityFile({ name: "ride.zip", size: 10 })).toMatch(/FIT/);
  expect(validateActivityFile({ name: "ride.gpx", size: 0 })).toMatch(/empty/);
  expect(
    validateActivityFile({ name: "ride.gpx", size: 50 * 1024 * 1024 + 1 }),
  ).toMatch(/50 MB/);
});

test("terminal uploads stop polling while queued uploads stay active", () => {
  const receipt = {
    id: "file",
    filename: "ride.fit",
    size_bytes: 1,
    created_at: "2026-11-02T12:00:00Z",
    activity_id: null,
    message: null,
  };
  expect(uploadActive({ ...receipt, status: "queued" })).toBe(true);
  expect(uploadActive({ ...receipt, status: "completed" })).toBe(false);
  expect(uploadActive({ ...receipt, status: "failed" })).toBe(false);
});

test("upload feedback includes API enqueue failures and continues after transport errors", async () => {
  const { queueUpload } = await import("./uploadPresentation");
  const file = new File(["original"], "ride.gpx");
  const receipt = {
    id: "upload",
    filename: file.name,
    size_bytes: 8,
    created_at: "2026-11-02T12:00:00Z",
    activity_id: null,
    message: "Could not start processing",
    status: "failed" as const,
  };
  expect(await queueUpload(file, async () => receipt)).toMatchObject({
    error: true,
    text: "Could not start processing",
  });
  expect(
    await queueUpload(file, async () => {
      throw new Error("Connection lost");
    }),
  ).toMatchObject({ error: true, text: "Connection lost" });
  expect(
    await queueUpload(file, async () => ({
      ...receipt,
      status: "queued",
      message: null,
    })),
  ).toMatchObject({ error: false });
});
